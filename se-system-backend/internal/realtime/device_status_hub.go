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

const (
	clientMessageTypePing        = "client_ping"
	clientMessageTypeSnapshot    = "request_snapshot"
	clientMessageTypeSubscribe   = "subscribe_device_status"
	serverMessageTypePong        = "server_pong"
	serverMessageTypeAck         = "subscription_ack"
	serverMessageTypeClientError = "client_message_error"
)

// DeviceStatusHub 负责维护设备状态 WebSocket 订阅连接并定时广播状态快照。
type DeviceStatusHub struct {
	db        *gorm.DB
	logger    *zap.Logger
	interval  time.Duration
	refresher DeviceStatusRefresher
	scope     DeviceStatusScopeResolver

	mu      sync.RWMutex
	writeMu sync.Mutex
	clients map[*websocket.Conn]deviceStatusClient
}

type deviceStatusClient struct {
	conn       *websocket.Conn
	tenantCode string
	userID     uint
}

// DeviceStatusMessage 描述推送给前端的设备状态消息结构。
type DeviceStatusMessage struct {
	Type          string                 `json:"type"`
	RequestID     string                 `json:"request_id,omitempty"`
	Timestamp     string                 `json:"timestamp"`
	SourceStatus  string                 `json:"source_status"`
	SourceMessage string                 `json:"source_message"`
	RefreshedAt   string                 `json:"refreshed_at,omitempty"`
	Data          []DeviceStatusSnapshot `json:"data"`
	Summary       DeviceStatusSummary    `json:"summary"`
}

// DeviceStatusSnapshot 描述单个设备的实时状态快照。
type DeviceStatusSnapshot struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	ProductKey   string `json:"product_key"`
	Category     string `json:"category"`
	GroupName    string `json:"group_name"`
	Status       string `json:"status"`
	AlarmInfo    string `json:"alarm_info"`
	ReportedAt   string `json:"reported_at"`
	SignalLevel  *int   `json:"signal_level"`
	StatusSource string `json:"status_source"`
	SourceType   string `json:"source_type"`
	SourceKind   string `json:"source_kind"`
	IsSample     bool   `json:"is_sample"`
}

// DeviceStatusRefreshState 描述外部网关本轮只读回读到的设备状态。
type DeviceStatusRefreshState struct {
	Status       string
	StatusSource string
	ReportedAt   time.Time
}

// DeviceStatusRefreshResult 描述实时状态来源及单设备覆盖结果。
type DeviceStatusRefreshResult struct {
	SourceStatus  string
	SourceMessage string
	RefreshedAt   time.Time
	States        map[uint]DeviceStatusRefreshState
}

// DeviceStatusRefresher 定义广播前按工作空间刷新真实状态的只读回调。
type DeviceStatusRefresher func(context.Context, string) (*DeviceStatusRefreshResult, error)

// DeviceStatusScope 描述实时状态订阅允许读取的设备范围。
type DeviceStatusScope struct {
	Restricted bool
	DeviceIDs  []uint
}

// DeviceStatusScopeResolver 定义每轮广播前重新读取用户最新设备访问范围的回调。
type DeviceStatusScopeResolver func(context.Context, string, uint) (*DeviceStatusScope, error)

// DeviceStatusSummary 描述当前连接下的设备状态汇总。
type DeviceStatusSummary struct {
	OnlineCount      int `json:"online_count"`
	OfflineCount     int `json:"offline_count"`
	DisabledCount    int `json:"disabled_count"`
	AlarmCount       int `json:"alarm_count"`
	AlarmRecordCount int `json:"alarm_record_count"`
	LiveCount        int `json:"live_count"`
	SnapshotCount    int `json:"snapshot_count"`
	RealEntityCount  int `json:"real_entity_count"`
	SampleCount      int `json:"sample_count"`
}

// SetScopeResolver 负责注入设备访问范围解析器，使策略变更在下一轮广播时生效。
func (h *DeviceStatusHub) SetScopeResolver(resolver DeviceStatusScopeResolver) {
	h.scope = resolver
}

// DeviceStatusClientMessage 描述浏览器发送到设备状态通道的双向消息。
type DeviceStatusClientMessage struct {
	Type      string         `json:"type"`
	RequestID string         `json:"request_id"`
	Payload   map[string]any `json:"payload"`
}

// NewDeviceStatusHub 负责创建设备状态广播中心。
func NewDeviceStatusHub(
	db *gorm.DB,
	log *zap.Logger,
	interval time.Duration,
	refreshers ...DeviceStatusRefresher,
) *DeviceStatusHub {
	var refresher DeviceStatusRefresher
	if len(refreshers) > 0 {
		refresher = refreshers[0]
	}
	return &DeviceStatusHub{
		db:        db,
		logger:    log,
		interval:  interval,
		refresher: refresher,
		clients:   make(map[*websocket.Conn]deviceStatusClient),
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
func (h *DeviceStatusHub) AddClient(conn *websocket.Conn, tenantCode string, userID uint) {
	h.mu.Lock()
	h.clients[conn] = deviceStatusClient{
		conn:       conn,
		tenantCode: tenantCode,
		userID:     userID,
	}
	h.mu.Unlock()
}

// SendSnapshotNow 负责在连接建立后立即推送一轮最新快照，避免等待下一个广播周期。
func (h *DeviceStatusHub) SendSnapshotNow(
	ctx context.Context,
	conn *websocket.Conn,
	tenantCode string,
	userID uint,
) error {
	message, err := h.buildMessageForUser(ctx, tenantCode, userID)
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

// RunReadLoop 负责阻塞读取客户端消息，并处理第18条要求的双向通信消息。
func (h *DeviceStatusHub) RunReadLoop(ctx context.Context, conn *websocket.Conn, tenantCode string, userID uint) {
	defer h.RemoveClient(conn)

	for {
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if messageType != websocket.TextMessage {
			if err := h.writeJSONMessage(conn, buildClientMessageError("", "仅支持 JSON 文本消息")); err != nil {
				return
			}
			continue
		}

		response, err := h.buildClientMessageResponse(ctx, tenantCode, userID, payload)
		if err != nil {
			h.logger.Warn("处理 WebSocket 双向消息失败", zap.Error(err))
			if err := h.writeJSONMessage(conn, buildClientMessageError("", err.Error())); err != nil {
				return
			}
			continue
		}
		if err := h.writeJSONMessage(conn, response); err != nil {
			return
		}
	}
}

// buildClientMessageResponse 负责把客户端上行消息转换为可返回的服务端事件。
func (h *DeviceStatusHub) buildClientMessageResponse(
	ctx context.Context,
	tenantCode string,
	userID uint,
	payload []byte,
) (any, error) {
	var message DeviceStatusClientMessage
	if err := json.Unmarshal(payload, &message); err != nil {
		return buildClientMessageError("", "客户端消息必须是合法 JSON"), nil
	}

	message.Type = strings.TrimSpace(message.Type)
	message.RequestID = strings.TrimSpace(message.RequestID)
	switch message.Type {
	case clientMessageTypePing:
		return map[string]any{
			"type":       serverMessageTypePong,
			"request_id": message.RequestID,
			"timestamp":  time.Now().Format(time.RFC3339),
			"message":    "服务端已收到客户端 Ping，双向通信链路正常。",
		}, nil
	case clientMessageTypeSubscribe:
		return map[string]any{
			"type":         serverMessageTypeAck,
			"request_id":   message.RequestID,
			"timestamp":    time.Now().Format(time.RFC3339),
			"subscription": "device_status",
			"message":      "设备状态订阅已确认，后续将继续接收实时快照。",
		}, nil
	case clientMessageTypeSnapshot:
		snapshot, err := h.buildMessageForUser(ctx, tenantCode, userID)
		if err != nil {
			return nil, err
		}
		snapshot.RequestID = message.RequestID
		return snapshot, nil
	default:
		return buildClientMessageError(message.RequestID, "未知的客户端消息类型"), nil
	}
}

// broadcastSnapshot 负责查询数据库并向所有连接广播设备状态快照。
func (h *DeviceStatusHub) broadcastSnapshot(ctx context.Context) {
	clients := h.snapshotClients()
	if len(clients) == 0 {
		return
	}

	clientsByTenant := make(map[string][]deviceStatusClient)
	for _, client := range clients {
		tenantCode := normalizeTenantCode(client.tenantCode)
		clientsByTenant[tenantCode] = append(clientsByTenant[tenantCode], client)
	}

	for tenantCode, tenantClients := range clientsByTenant {
		// 同一工作空间的一轮广播只回读一次真实网关，再按每个用户的最新策略过滤结果。
		refreshResult := h.refreshDeviceStates(ctx, tenantCode)
		for _, client := range tenantClients {
			deviceIDs, err := h.resolveUserDeviceIDs(ctx, tenantCode, client.userID)
			if err != nil {
				h.logger.Warn(
					"解析设备状态订阅范围失败",
					zap.String("tenant_code", tenantCode),
					zap.Uint("user_id", client.userID),
					zap.Error(err),
				)
				continue
			}
			message, err := h.buildMessageWithScopeAndRefresh(ctx, tenantCode, deviceIDs, refreshResult)
			if err != nil {
				h.logger.Warn(
					"构建设备状态快照失败",
					zap.String("tenant_code", tenantCode),
					zap.Uint("user_id", client.userID),
					zap.Error(err),
				)
				continue
			}

			if err := h.writeSnapshot(client.conn, message); err != nil {
				h.logger.Debug("广播设备状态快照失败，连接将被移除", zap.Error(err))
				h.RemoveClient(client.conn)
			}
		}
	}
}

// buildMessage 负责生成一轮设备状态推送消息。
func (h *DeviceStatusHub) buildMessage(
	ctx context.Context,
	tenantCode string,
) (*DeviceStatusMessage, error) {
	return h.buildMessageWithScope(ctx, tenantCode, nil)
}

// buildMessageForUser 负责按用户最新访问策略生成实时状态快照。
func (h *DeviceStatusHub) buildMessageForUser(
	ctx context.Context,
	tenantCode string,
	userID uint,
) (*DeviceStatusMessage, error) {
	deviceIDs, err := h.resolveUserDeviceIDs(ctx, tenantCode, userID)
	if err != nil {
		return nil, err
	}
	return h.buildMessageWithScope(ctx, tenantCode, deviceIDs)
}

// resolveUserDeviceIDs 负责把用户设备访问范围转换为快照过滤条件；nil 表示不限制。
func (h *DeviceStatusHub) resolveUserDeviceIDs(
	ctx context.Context,
	tenantCode string,
	userID uint,
) ([]uint, error) {
	if h.scope == nil {
		return nil, nil
	}
	scope, err := h.scope(ctx, tenantCode, userID)
	if err != nil {
		return nil, err
	}
	if scope == nil || !scope.Restricted {
		return nil, nil
	}
	return scope.DeviceIDs, nil
}

// buildMessageWithScope 负责在工作空间过滤基础上继续应用设备编号范围。
func (h *DeviceStatusHub) buildMessageWithScope(
	ctx context.Context,
	tenantCode string,
	deviceIDs []uint,
) (*DeviceStatusMessage, error) {
	return h.buildMessageWithScopeAndRefresh(ctx, tenantCode, deviceIDs, h.refreshDeviceStates(ctx, tenantCode))
}

// refreshDeviceStates 负责执行一次真实网关只读回读，并在失败时返回可展示的持久化快照来源说明。
func (h *DeviceStatusHub) refreshDeviceStates(ctx context.Context, tenantCode string) *DeviceStatusRefreshResult {
	result := &DeviceStatusRefreshResult{
		SourceStatus:  "snapshot",
		SourceMessage: "当前展示最近一次持久化状态快照",
		States:        make(map[uint]DeviceStatusRefreshState),
	}
	if h.refresher == nil {
		return result
	}

	refreshed, err := h.refresher(ctx, tenantCode)
	if err != nil {
		h.logger.Warn("读取真实设备实时状态失败，已降级为最近快照", zap.String("tenant_code", tenantCode), zap.Error(err))
		result.SourceMessage = "实时状态读取失败，当前展示最近一次持久化快照"
		return result
	}
	if refreshed == nil {
		return result
	}
	if refreshed.States == nil {
		refreshed.States = make(map[uint]DeviceStatusRefreshState)
	}
	return refreshed
}

// buildMessageWithScopeAndRefresh 负责使用已共享的实时回读结果构造指定设备范围的状态快照。
func (h *DeviceStatusHub) buildMessageWithScopeAndRefresh(
	ctx context.Context,
	tenantCode string,
	deviceIDs []uint,
	refreshResult *DeviceStatusRefreshResult,
) (*DeviceStatusMessage, error) {
	dbQuery := h.db.WithContext(ctx).Model(&model.Device{})
	if tenantCode = normalizeTenantCode(tenantCode); tenantCode != "" {
		// WebSocket 快照按工作空间过滤，确保同一会话在列表、监控和大屏中看到同一批设备。
		dbQuery = dbQuery.Where("tenant_code = ?", tenantCode)
	}
	if deviceIDs != nil {
		if len(deviceIDs) == 0 {
			dbQuery = dbQuery.Where("1 = 0")
		} else {
			dbQuery = dbQuery.Where("id IN ?", deviceIDs)
		}
	}

	var devices []model.Device
	if err := dbQuery.
		Order("id asc").
		Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("查询设备状态快照失败: %w", err)
	}

	now := time.Now()
	if refreshResult == nil {
		refreshResult = &DeviceStatusRefreshResult{
			SourceStatus:  "snapshot",
			SourceMessage: "当前展示最近一次持久化状态快照",
			States:        make(map[uint]DeviceStatusRefreshState),
		}
	}
	if refreshResult.States == nil {
		refreshResult.States = make(map[uint]DeviceStatusRefreshState)
	}
	snapshots := make([]DeviceStatusSnapshot, 0, len(devices))
	summary := DeviceStatusSummary{}
	liveRealEntityCount := 0

	for _, device := range devices {
		isSample := !device.IsRealSource()
		if isSample {
			summary.SampleCount++
		} else {
			summary.RealEntityCount++
		}
		status := device.Status
		reportedAt := resolveDeviceReportedAt(device)
		statusSource := "database-snapshot"
		if refreshed, ok := refreshResult.States[device.ID]; ok {
			status = refreshed.Status
			statusSource = strings.TrimSpace(refreshed.StatusSource)
			if statusSource == "" {
				statusSource = "field-live"
			}
			if !isSample {
				liveRealEntityCount++
			}
			if !refreshed.ReportedAt.IsZero() {
				reportedAt = refreshed.ReportedAt.Local().Format(time.RFC3339)
			}
		}
		alarmInfo := strings.TrimSpace(device.AlarmInfo)
		if hasDeviceAlarm(alarmInfo) {
			summary.AlarmRecordCount++
		}
		isLiveStatus := strings.HasSuffix(statusSource, "-live")
		if isLiveStatus {
			summary.LiveCount++
			switch status {
			case "online":
				summary.OnlineCount++
			case "disabled":
				summary.DisabledCount++
			default:
				summary.OfflineCount++
			}
		} else {
			// 持久化状态只作为历史快照返回，不能计入当前在线、离线或告警统计。
			summary.SnapshotCount++
		}
		snapshots = append(snapshots, DeviceStatusSnapshot{
			ID:           device.ID,
			Name:         device.Name,
			ProductKey:   device.ProductKey,
			Category:     device.Category,
			GroupName:    device.GroupName,
			Status:       status,
			AlarmInfo:    alarmInfo,
			ReportedAt:   reportedAt,
			SignalLevel:  nil,
			StatusSource: statusSource,
			SourceType:   device.SourceType,
			SourceKind:   device.SourceKind,
			IsSample:     isSample,
		})
	}
	sourceStatus := refreshResult.SourceStatus
	sourceMessage := refreshResult.SourceMessage
	refreshedAt := refreshResult.RefreshedAt
	if deviceIDs != nil {
		// 受限账号只能获得自身设备范围内的来源统计，禁止沿用租户级 HA 回读数量。
		sourceStatus, sourceMessage, refreshedAt = resolveScopedRefreshSource(
			summary.RealEntityCount,
			liveRealEntityCount,
			refreshResult,
		)
	}
	sourceMessage = appendDeviceSourceSummary(sourceMessage, summary)

	return &DeviceStatusMessage{
		Type:          "device_status_snapshot",
		Timestamp:     now.Format(time.RFC3339),
		SourceStatus:  sourceStatus,
		SourceMessage: sourceMessage,
		RefreshedAt:   formatRefreshTime(refreshedAt),
		Data:          snapshots,
		Summary:       summary,
	}, nil
}

// resolveScopedRefreshSource 负责按当前账号可见的 HA 实体重算实时来源，避免泄露工作空间级实体数量。
func resolveScopedRefreshSource(
	realEntityCount int,
	liveRealEntityCount int,
	refreshResult *DeviceStatusRefreshResult,
) (string, string, time.Time) {
	if realEntityCount == 0 {
		return "snapshot", "当前账号设备访问范围内暂无 Home Assistant 实体", time.Time{}
	}
	if liveRealEntityCount >= realEntityCount {
		return "live", fmt.Sprintf("已实时回读 %d 条当前账号可见 Home Assistant 实体", realEntityCount), refreshResult.RefreshedAt
	}
	if liveRealEntityCount > 0 {
		return "partial", fmt.Sprintf(
			"已实时回读 %d/%d 条当前账号可见 Home Assistant 实体，其余展示最近一次持久化状态快照",
			liveRealEntityCount,
			realEntityCount,
		), refreshResult.RefreshedAt
	}
	return "snapshot", "当前账号可见 Home Assistant 实体暂未取得实时状态，当前展示最近一次持久化状态快照", time.Time{}
}

// appendDeviceSourceSummary 负责在实时来源说明中补充真实实体与平台样例数量，避免全量快照被误读为全部来自现场硬件。
func appendDeviceSourceSummary(message string, summary DeviceStatusSummary) string {
	message = strings.TrimSpace(message)
	sourceSummary := fmt.Sprintf("当前快照含 %d 条真实接入实体、%d 条平台样例记录", summary.RealEntityCount, summary.SampleCount)
	if message == "" {
		return sourceSummary
	}
	return message + "；" + sourceSummary
}

// formatRefreshTime 只在外部状态实际回读成功时返回刷新时间。
func formatRefreshTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Local().Format(time.RFC3339)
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
	if err := h.writeJSONMessage(conn, message); err != nil {
		return fmt.Errorf("写入设备状态快照失败: %w", err)
	}

	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	if err := conn.WriteControl(
		websocket.PingMessage,
		[]byte("ping"),
		time.Now().Add(defaultPingWait),
	); err != nil {
		return fmt.Errorf("发送设备状态心跳失败: %w", err)
	}

	return nil
}

// writeJSONMessage 负责串行写入 JSON 文本消息，避免广播和双向响应同时写连接。
func (h *DeviceStatusHub) writeJSONMessage(conn *websocket.Conn, value any) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("序列化 WebSocket 消息失败: %w", err)
	}

	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	if err := conn.SetWriteDeadline(time.Now().Add(defaultWriteWait)); err != nil {
		return fmt.Errorf("设置 WebSocket 写超时失败: %w", err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
		return fmt.Errorf("写入 WebSocket 消息失败: %w", err)
	}

	return nil
}

func buildClientMessageError(requestID string, message string) map[string]any {
	return map[string]any{
		"type":       serverMessageTypeClientError,
		"request_id": strings.TrimSpace(requestID),
		"timestamp":  time.Now().Format(time.RFC3339),
		"message":    message,
	}
}

// resolveDeviceReportedAt 只返回外部设备真实同步时间，未同步时不使用数据库更新时间冒充上报时间。
func resolveDeviceReportedAt(device model.Device) string {
	if device.LastSyncAt != nil && !device.LastSyncAt.IsZero() {
		return device.LastSyncAt.Local().Format(time.RFC3339)
	}

	return ""
}

func hasDeviceAlarm(alarmInfo string) bool {
	normalized := strings.TrimSpace(alarmInfo)
	return normalized != "" && normalized != "无告警"
}

func normalizeTenantCode(value string) string {
	return strings.TrimSpace(value)
}
