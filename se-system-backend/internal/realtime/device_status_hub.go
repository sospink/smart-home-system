package realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	defaultWriteWait = 5 * time.Second
	defaultPongWait  = 60 * time.Second
	defaultPingWait  = 30 * time.Second
)

// DeviceStatusHub 负责维护设备状态 WebSocket 订阅连接并定时广播状态快照。
type DeviceStatusHub struct {
	db       *gorm.DB
	logger   *zap.Logger
	interval time.Duration

	mu      sync.RWMutex
	clients map[*websocket.Conn]deviceStatusClient
}

type deviceStatusClient struct {
	conn       *websocket.Conn
	tenantCode string
}

// DeviceStatusMessage 描述推送给前端的设备状态消息结构。
type DeviceStatusMessage struct {
	Type      string                 `json:"type"`
	Timestamp string                 `json:"timestamp"`
	Data      []DeviceStatusSnapshot `json:"data"`
	Summary   DeviceStatusSummary    `json:"summary"`
}

// DeviceStatusSnapshot 描述单个设备的实时状态快照。
type DeviceStatusSnapshot struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	ProductKey  string `json:"product_key"`
	Category    string `json:"category"`
	GroupName   string `json:"group_name"`
	Status      string `json:"status"`
	ReportedAt  string `json:"reported_at"`
	SignalLevel int    `json:"signal_level"`
}

// DeviceStatusSummary 描述当前连接下的设备状态汇总。
type DeviceStatusSummary struct {
	OnlineCount   int `json:"online_count"`
	OfflineCount  int `json:"offline_count"`
	DisabledCount int `json:"disabled_count"`
}

// NewDeviceStatusHub 负责创建设备状态广播中心。
func NewDeviceStatusHub(
	db *gorm.DB,
	log *zap.Logger,
	interval time.Duration,
) *DeviceStatusHub {
	return &DeviceStatusHub{
		db:       db,
		logger:   log,
		interval: interval,
		clients:  make(map[*websocket.Conn]deviceStatusClient),
	}
}

// Start 负责启动定时广播循环。
func (h *DeviceStatusHub) Start(ctx context.Context) {
	ticker := time.NewTicker(h.interval)

	go func() {
		defer ticker.Stop()

		// 启动后先发一轮全量快照，避免新连接等待首个周期。
		h.broadcastSnapshot(ctx)

		for {
			select {
			case <-ctx.Done():
				h.closeAllClients()
				return
			case <-ticker.C:
				h.broadcastSnapshot(ctx)
			}
		}
	}()
}

// AddClient 负责注册一个新的实时状态订阅连接，并记录其所属工作空间。
func (h *DeviceStatusHub) AddClient(conn *websocket.Conn, tenantCode string) {
	h.mu.Lock()
	h.clients[conn] = deviceStatusClient{
		conn:       conn,
		tenantCode: tenantCode,
	}
	h.mu.Unlock()
}

// SendSnapshotNow 负责在连接建立后立即推送一轮最新快照，避免等待下一个广播周期。
func (h *DeviceStatusHub) SendSnapshotNow(
	ctx context.Context,
	conn *websocket.Conn,
	tenantCode string,
) error {
	message, err := h.buildMessage(ctx, tenantCode)
	if err != nil {
		return err
	}

	return h.writeSnapshot(conn, message)
}

// RemoveClient 负责移除并关闭指定连接。
func (h *DeviceStatusHub) RemoveClient(conn *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, conn)
	h.mu.Unlock()
	_ = conn.Close()
}

// PrepareConnection 负责给新连接配置基本的心跳和超时策略。
func (h *DeviceStatusHub) PrepareConnection(conn *websocket.Conn) {
	conn.SetReadLimit(1024)
	_ = conn.SetReadDeadline(time.Now().Add(defaultPongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(defaultPongWait))
	})
}

// RunReadLoop 负责阻塞读取客户端消息，借此感知连接是否关闭。
func (h *DeviceStatusHub) RunReadLoop(conn *websocket.Conn) {
	defer h.RemoveClient(conn)

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

// broadcastSnapshot 负责查询数据库并向所有连接广播设备状态快照。
func (h *DeviceStatusHub) broadcastSnapshot(ctx context.Context) {
	clients := h.snapshotClients()
	if len(clients) == 0 {
		return
	}

	messageCache := make(map[string]*DeviceStatusMessage, len(clients))

	for _, client := range clients {
		message, ok := messageCache[client.tenantCode]
		if !ok {
			builtMessage, err := h.buildMessage(ctx, client.tenantCode)
			if err != nil {
				h.logger.Warn(
					"构建设备状态快照失败",
					zap.String("tenant_code", client.tenantCode),
					zap.Error(err),
				)
				continue
			}
			messageCache[client.tenantCode] = builtMessage
			message = builtMessage
		}

		if err := h.writeSnapshot(client.conn, message); err != nil {
			h.logger.Debug("广播设备状态快照失败，连接将被移除", zap.Error(err))
			h.RemoveClient(client.conn)
		}
	}
}

// buildMessage 负责生成一轮设备状态推送消息。
func (h *DeviceStatusHub) buildMessage(
	ctx context.Context,
	tenantCode string,
) (*DeviceStatusMessage, error) {
	dbQuery := h.db.WithContext(ctx).Model(&model.Device{})
	if tenantCode = normalizeTenantCode(tenantCode); tenantCode != "" {
		// WebSocket 快照按工作空间过滤，确保同一会话在列表、监控和大屏中看到同一批设备。
		dbQuery = dbQuery.Where("tenant_code = ?", tenantCode)
	}

	var devices []model.Device
	if err := dbQuery.
		Order("id asc").
		Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("查询设备状态快照失败: %w", err)
	}

	now := time.Now()
	snapshots := make([]DeviceStatusSnapshot, 0, len(devices))
	summary := DeviceStatusSummary{}

	for _, device := range devices {
		switch device.Status {
		case "online":
			summary.OnlineCount++
		case "disabled":
			summary.DisabledCount++
		default:
			summary.OfflineCount++
		}

		reportedAt := resolveDeviceReportedAt(device)
		snapshots = append(snapshots, DeviceStatusSnapshot{
			ID:          device.ID,
			Name:        device.Name,
			ProductKey:  device.ProductKey,
			Category:    device.Category,
			GroupName:   device.GroupName,
			Status:      device.Status,
			ReportedAt:  reportedAt.Format(time.RFC3339),
			SignalLevel: deriveDeviceSignalLevel(device, now, reportedAt),
		})
	}

	return &DeviceStatusMessage{
		Type:      "device_status_snapshot",
		Timestamp: now.Format(time.RFC3339),
		Data:      snapshots,
		Summary:   summary,
	}, nil
}

// snapshotClients 负责复制当前连接快照，避免长时间持有锁。
func (h *DeviceStatusHub) snapshotClients() []deviceStatusClient {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make([]deviceStatusClient, 0, len(h.clients))
	for _, client := range h.clients {
		result = append(result, client)
	}

	return result
}

// closeAllClients 负责在服务退出时统一关闭全部连接。
func (h *DeviceStatusHub) closeAllClients() {
	clients := h.snapshotClients()
	for _, client := range clients {
		h.RemoveClient(client.conn)
	}
}

// writeSnapshot 负责向单个连接写入一轮设备状态快照并补发 ping。
func (h *DeviceStatusHub) writeSnapshot(conn *websocket.Conn, message *DeviceStatusMessage) error {
	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("序列化设备状态快照失败: %w", err)
	}

	if err := conn.SetWriteDeadline(time.Now().Add(defaultWriteWait)); err != nil {
		return fmt.Errorf("设置设备状态写超时失败: %w", err)
	}

	if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
		return fmt.Errorf("写入设备状态快照失败: %w", err)
	}

	if err := conn.WriteControl(
		websocket.PingMessage,
		[]byte("ping"),
		time.Now().Add(defaultPingWait),
	); err != nil {
		return fmt.Errorf("发送设备状态心跳失败: %w", err)
	}

	return nil
}

// resolveDeviceReportedAt 负责优先使用设备真实最近同步时间，避免每轮广播都伪造“刚刚上报”。
func resolveDeviceReportedAt(device model.Device) time.Time {
	if device.LastSyncAt != nil && !device.LastSyncAt.IsZero() {
		return device.LastSyncAt.Local()
	}

	if !device.UpdatedAt.IsZero() {
		return device.UpdatedAt.Local()
	}

	return device.CreatedAt.Local()
}

// deriveDeviceSignalLevel 负责基于设备状态与最近同步时间生成更贴近业务语义的信号强度。
func deriveDeviceSignalLevel(device model.Device, now time.Time, reportedAt time.Time) int {
	switch device.Status {
	case "disabled":
		return 0
	case "offline":
		if device.LastSyncAt == nil {
			return 0
		}
		if now.Sub(reportedAt) <= 10*time.Minute {
			return 28
		}
		return 0
	case "online":
		if device.LastSyncAt == nil {
			return 72
		}

		age := now.Sub(reportedAt)
		switch {
		case age <= 2*time.Minute:
			return 96
		case age <= 10*time.Minute:
			return 88
		case age <= 30*time.Minute:
			return 79
		case age <= 2*time.Hour:
			return 68
		default:
			return 56
		}
	default:
		return 0
	}
}

func normalizeTenantCode(value string) string {
	return strings.TrimSpace(value)
}
