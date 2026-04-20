package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/integration"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DeviceService 负责设备相关业务逻辑。
type DeviceService struct {
	db            *gorm.DB
	redis         *redis.Client
	deviceGateway *DeviceGatewayService
}

// NewDeviceService 负责创建设备服务。
func NewDeviceService(
	db *gorm.DB,
	redisClient *redis.Client,
	deviceGateway *DeviceGatewayService,
) *DeviceService {
	return &DeviceService{
		db:            db,
		redis:         redisClient,
		deviceGateway: deviceGateway,
	}
}

// DeviceInput 描述创建与更新设备时的输入参数。
type DeviceInput struct {
	Name        string `json:"name"`
	ProductKey  string `json:"product_key"`
	Category    string `json:"category"`
	TenantCode  string `json:"tenant_code"`
	GroupName   string `json:"group_name"`
	Tags        string `json:"tags"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

// DeviceControlInput 描述远程控制设备时的输入参数。
type DeviceControlInput struct {
	Command string `json:"command"`
}

// DeviceControlResult 描述远程控制返回结果，供前端设备详情页回显。
type DeviceControlResult struct {
	Device        *model.Device `json:"device"`
	Command       string        `json:"command"`
	CommandLabel  string        `json:"command_label"`
	ResultMessage string        `json:"result_message"`
}

// DeviceListQuery 描述设备列表的分页与筛选参数。
type DeviceListQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	Status     string
	Category   string
	TenantCode string
}

// DeviceListResult 描述设备列表分页返回结构。
type DeviceListResult struct {
	Items    []model.Device `json:"items"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// ListDevices 负责按条件返回设备分页结果。
func (s *DeviceService) ListDevices(
	ctx context.Context,
	query DeviceListQuery,
) (*DeviceListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery := s.db.WithContext(ctx).Model(&model.Device{})
	tenantCode, err := s.resolveTenantCode(ctx, query.TenantCode)
	if err != nil {
		return nil, err
	}

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"name LIKE ? OR product_key LIKE ? OR group_name LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	status := strings.ToLower(strings.TrimSpace(query.Status))
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	category := strings.TrimSpace(query.Category)
	if category != "" {
		dbQuery = dbQuery.Where("category = ?", category)
	}

	// 设备列表始终按当前会话工作空间收口，避免不同页面拿到不同租户数据。
	dbQuery = dbQuery.Where("tenant_code = ?", tenantCode)

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计设备总数失败: %w", err)
	}

	var devices []model.Device
	if err := dbQuery.
		Order("id asc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("查询设备列表失败: %w", err)
	}

	return &DeviceListResult{
		Items:    devices,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetDevice 负责查询单个设备详情。
func (s *DeviceService) GetDevice(ctx context.Context, deviceID uint) (*model.Device, error) {
	// 单设备详情同样要求落在当前会话工作空间内，避免跨租户通过 ID 直接读取。
	device, err := s.getScopedDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	return device, nil
}

// CreateDevice 负责创建设备。
func (s *DeviceService) CreateDevice(
	ctx context.Context,
	input DeviceInput,
) (*model.Device, error) {
	tenantCode, err := s.resolveTenantCode(ctx, input.TenantCode)
	if err != nil {
		return nil, err
	}

	// 新建设备默认归属当前会话工作空间，便于后续设备监控和权限链路统一演示。
	device := &model.Device{
		Name:        strings.TrimSpace(input.Name),
		ProductKey:  strings.TrimSpace(input.ProductKey),
		Category:    strings.TrimSpace(input.Category),
		TenantCode:  tenantCode,
		GroupName:   strings.TrimSpace(input.GroupName),
		Tags:        strings.TrimSpace(input.Tags),
		Status:      normalizeDeviceStatus(input.Status),
		SourceType:  "manual_console",
		Description: strings.TrimSpace(input.Description),
	}

	if err := s.db.WithContext(ctx).Create(device).Error; err != nil {
		return nil, fmt.Errorf("创建设备失败: %w", err)
	}

	return device, nil
}

// UpdateDevice 负责更新设备信息。
func (s *DeviceService) UpdateDevice(
	ctx context.Context,
	deviceID uint,
	input DeviceInput,
) (*model.Device, error) {
	// 更新前先校验设备是否属于当前工作空间，避免跨租户编辑。
	device, err := s.getScopedDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	device.Name = strings.TrimSpace(input.Name)
	device.ProductKey = strings.TrimSpace(input.ProductKey)
	device.Category = strings.TrimSpace(input.Category)
	device.GroupName = strings.TrimSpace(input.GroupName)
	device.Tags = strings.TrimSpace(input.Tags)
	device.Status = normalizeDeviceStatus(input.Status)
	device.Description = strings.TrimSpace(input.Description)

	if err := s.db.WithContext(ctx).Save(device).Error; err != nil {
		return nil, fmt.Errorf("更新设备失败: %w", err)
	}

	return device, nil
}

// DeleteDevice 负责删除指定设备。
func (s *DeviceService) DeleteDevice(ctx context.Context, deviceID uint) error {
	device, err := s.getScopedDevice(ctx, deviceID)
	if err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).
		Delete(&model.Device{}, device.ID).Error; err != nil {
		return fmt.Errorf("删除设备失败: %w", err)
	}

	return nil
}

// ControlDevice 负责执行设备远程控制，并回写设备状态供列表与详情页联动。
func (s *DeviceService) ControlDevice(
	ctx context.Context,
	deviceID uint,
	input DeviceControlInput,
) (*DeviceControlResult, error) {
	device, err := s.getScopedDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	command := normalizeDeviceControlCommand(input.Command)
	commandLabel, nextStatus, resultMessage, err := buildDeviceControlResult(device.Status, command)
	if err != nil {
		return nil, err
	}

	// 若设备已经挂载到统一接入边界，则优先走协议驱动抽象执行控制请求。
	if s.deviceGateway != nil && (strings.TrimSpace(device.ProtocolType) != "" || strings.TrimSpace(device.GatewayCode) != "") {
		commandResult, err := s.deviceGateway.ExecuteDeviceCommand(ctx, device, integration.CommandRequest{
			DeviceID:         device.ID,
			ExternalDeviceID: device.ExternalDeviceID,
			Command:          command,
			RequestedAt:      timeNow(),
		})
		if err != nil {
			return nil, fmt.Errorf("执行设备远程控制失败: %w", err)
		}

		commandLabel = commandLabelByCommand(command)
		nextStatus = normalizeDeviceStatus(commandResult.NextStatus)
		resultMessage = commandResult.Message
	}

	// 远程控制只更新本次需要改变的状态字段，避免影响设备基础信息。
	device.Status = nextStatus
	lastSyncAt := timeNow()
	device.LastSyncAt = &lastSyncAt
	if err := s.db.WithContext(ctx).Save(device).Error; err != nil {
		return nil, fmt.Errorf("执行设备远程控制失败: %w", err)
	}

	return &DeviceControlResult{
		Device:        device,
		Command:       command,
		CommandLabel:  commandLabel,
		ResultMessage: resultMessage,
	}, nil
}

// getScopedDevice 负责按当前会话工作空间读取设备，统一拦截跨租户访问。
func (s *DeviceService) getScopedDevice(ctx context.Context, deviceID uint) (*model.Device, error) {
	var device model.Device
	if err := s.db.WithContext(ctx).
		Where("id = ?", deviceID).
		First(&device).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("设备不存在")
		}

		return nil, fmt.Errorf("查询设备失败: %w", err)
	}

	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return nil, err
	}

	if normalizeTenantCode(device.TenantCode) != tenantCode {
		return nil, newAccessError("当前工作空间不可访问该设备")
	}

	return &device, nil
}

// resolveTenantCode 负责解析当前设备请求应使用的工作空间，统一复用会话级上下文规则。
func (s *DeviceService) resolveTenantCode(ctx context.Context, requestedTenantCode string) (string, error) {
	return resolveScopedTenantCode(ctx, s.db, s.redis, requestedTenantCode)
}

func commandLabelByCommand(command string) string {
	switch command {
	case "turn_on":
		return "远程开机"
	case "turn_off":
		return "远程关机"
	case "disable":
		return "停用设备"
	case "enable":
		return "恢复设备"
	case "reboot":
		return "远程重启"
	default:
		return "远程控制"
	}
}

func timeNow() time.Time {
	return time.Now()
}

// normalizeDeviceStatus 负责统一设备状态值，避免前端传值不规范。
func normalizeDeviceStatus(status string) string {
	normalized := strings.ToLower(strings.TrimSpace(status))
	switch normalized {
	case "online", "offline", "disabled":
		return normalized
	default:
		return "offline"
	}
}

// normalizeDeviceControlCommand 负责统一远程控制指令值，避免前端传值不规范。
func normalizeDeviceControlCommand(command string) string {
	switch strings.ToLower(strings.TrimSpace(command)) {
	case "turn_on", "turn_off", "disable", "enable", "reboot":
		return strings.ToLower(strings.TrimSpace(command))
	default:
		return ""
	}
}

// buildDeviceControlResult 负责根据控制指令生成目标状态与中文反馈。
func buildDeviceControlResult(
	currentStatus string,
	command string,
) (string, string, string, error) {
	switch command {
	case "turn_on":
		return "远程开机", "online", "设备已收到远程开机指令，状态已切换为在线。", nil
	case "turn_off":
		return "远程关机", "offline", "设备已收到远程关机指令，状态已切换为离线。", nil
	case "disable":
		return "停用设备", "disabled", "设备已停用，控制与数据上报已暂停。", nil
	case "enable":
		nextStatus := "offline"
		if currentStatus == "online" {
			nextStatus = "online"
		}
		return "恢复设备", nextStatus, "设备已恢复，可继续接收远程控制指令。", nil
	case "reboot":
		return "远程重启", "online", "设备已执行远程重启，当前状态恢复为在线。", nil
	default:
		return "", "", "", fmt.Errorf("不支持的设备控制指令")
	}
}
