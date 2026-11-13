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
	ModelCode   string `json:"model_code"`
	TenantCode  string `json:"tenant_code"`
	GroupName   string `json:"group_name"`
	Tags        string `json:"tags"`
	Status      string `json:"status"`
	AlarmInfo   string `json:"alarm_info"`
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
	Page        int
	PageSize    int
	Keyword     string
	Status      string
	Category    string
	TenantCode  string
	SourceScope string
	GatewayCode string
}

// DeviceListResult 描述设备列表分页返回结构。
type DeviceListResult struct {
	Items            []model.Device `json:"items"`
	Total            int64          `json:"total"`
	Page             int            `json:"page"`
	PageSize         int            `json:"page_size"`
	AccessRestricted bool           `json:"access_restricted"`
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

	// 来源性质与接入协议分开筛选，真实 MQTT、Zigbee 等设备不再被误归为平台样例。
	switch strings.ToLower(strings.TrimSpace(query.SourceScope)) {
	case "real":
		dbQuery = dbQuery.Where("source_kind = ?", model.DeviceSourceKindReal)
	case "sample":
		dbQuery = dbQuery.Where("source_kind = ?", model.DeviceSourceKindSample)
	}

	if gatewayCode := strings.TrimSpace(query.GatewayCode); gatewayCode != "" {
		dbQuery = dbQuery.Where("gateway_code = ?", gatewayCode)
	}

	// 设备列表始终按当前会话工作空间收口，避免不同页面拿到不同租户数据。
	dbQuery = dbQuery.Where("tenant_code = ?", tenantCode)
	accessScope, err := s.resolveDeviceAccessScope(ctx, tenantCode, deviceAccessLevelView)
	if err != nil {
		return nil, err
	}
	if accessScope.Restricted {
		if len(accessScope.DeviceIDs) == 0 {
			return &DeviceListResult{
				Items:            []model.Device{},
				Page:             page,
				PageSize:         pageSize,
				AccessRestricted: true,
			}, nil
		}
		dbQuery = dbQuery.Where("id IN ?", accessScope.DeviceIDs)
	}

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
	controlScope, err := s.resolveDeviceAccessScope(ctx, tenantCode, deviceAccessLevelControl)
	if err != nil {
		return nil, err
	}
	for index := range devices {
		s.fillControlAvailabilityForScope(ctx, &devices[index], controlScope)
	}

	return &DeviceListResult{
		Items:            devices,
		Total:            total,
		Page:             page,
		PageSize:         pageSize,
		AccessRestricted: accessScope.Restricted,
	}, nil
}

// GetDevice 负责查询单个设备详情。
func (s *DeviceService) GetDevice(ctx context.Context, deviceID uint) (*model.Device, error) {
	// 单设备详情同样要求落在当前会话工作空间内，避免跨租户通过 ID 直接读取。
	device, err := s.getScopedDevice(ctx, deviceID, deviceAccessLevelView)
	if err != nil {
		return nil, err
	}
	s.fillControlAvailability(ctx, device)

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
		ModelCode:   strings.TrimSpace(input.ModelCode),
		TenantCode:  tenantCode,
		GroupName:   strings.TrimSpace(input.GroupName),
		Tags:        strings.TrimSpace(input.Tags),
		Status:      normalizeDeviceStatus(input.Status),
		AlarmInfo:   strings.TrimSpace(input.AlarmInfo),
		SourceType:  "manual_console",
		SourceKind:  model.DeviceSourceKindSample,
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
	device, err := s.getScopedDevice(ctx, deviceID, deviceAccessLevelManage)
	if err != nil {
		return nil, err
	}
	if isGatewayDiscoveredDevice(*device) {
		return nil, fmt.Errorf("网关自动发现设备请通过接入网关管理，不能在设备列表中直接编辑")
	}

	// 平台手工注册设备允许维护基础资料；网关发现记录由对应适配器负责同步。
	device.Name = strings.TrimSpace(input.Name)
	device.ProductKey = strings.TrimSpace(input.ProductKey)
	device.Category = strings.TrimSpace(input.Category)
	device.ModelCode = strings.TrimSpace(input.ModelCode)
	device.GroupName = strings.TrimSpace(input.GroupName)
	device.Tags = strings.TrimSpace(input.Tags)
	device.Status = normalizeDeviceStatus(input.Status)
	device.AlarmInfo = strings.TrimSpace(input.AlarmInfo)
	device.Description = strings.TrimSpace(input.Description)

	if err := s.db.WithContext(ctx).Save(device).Error; err != nil {
		return nil, fmt.Errorf("更新设备失败: %w", err)
	}

	return device, nil
}

// DeleteDevice 负责删除指定设备。
func (s *DeviceService) DeleteDevice(ctx context.Context, deviceID uint) error {
	device, err := s.getScopedDevice(ctx, deviceID, deviceAccessLevelManage)
	if err != nil {
		return err
	}
	if isGatewayDiscoveredDevice(*device) {
		return fmt.Errorf("网关自动发现设备请通过接入网关管理，不能直接删除")
	}

	// 仅删除当前工作空间内的平台手工注册或协议验证记录。
	if err := s.db.WithContext(ctx).
		Delete(&model.Device{}, device.ID).Error; err != nil {
		return fmt.Errorf("删除设备失败: %w", err)
	}

	return nil
}

// ControlDevice 负责通过真实协议驱动执行设备远程控制，并在收到回执后更新状态。
func (s *DeviceService) ControlDevice(
	ctx context.Context,
	deviceID uint,
	input DeviceControlInput,
) (*DeviceControlResult, error) {
	device, err := s.getScopedDevice(ctx, deviceID, deviceAccessLevelControl)
	if err != nil {
		return nil, err
	}

	command := normalizeDeviceControlCommand(input.Command)
	if command == "" {
		return nil, fmt.Errorf("不支持的设备控制指令")
	}
	if err := s.ensureDeviceControlAvailable(ctx, *device); err != nil {
		return nil, fmt.Errorf("当前设备不能执行远程控制: %w", err)
	}

	// 只有协议驱动返回真实回执后才更新状态，避免平台样例记录伪造控制成功。
	commandResult, err := s.deviceGateway.ExecuteDeviceCommand(ctx, device, integration.CommandRequest{
		DeviceID:         device.ID,
		ExternalDeviceID: device.ExternalDeviceID,
		Command:          command,
		RequestedAt:      timeNow(),
	})
	if err != nil {
		return nil, fmt.Errorf("执行设备远程控制失败: %w", err)
	}

	device.Status = normalizeDeviceStatus(commandResult.NextStatus)
	device.ControlSupported = true
	device.ControlAvailable = true
	lastSyncAt := timeNow()
	device.LastSyncAt = &lastSyncAt
	if err := s.db.WithContext(ctx).Save(device).Error; err != nil {
		return nil, fmt.Errorf("执行设备远程控制失败: %w", err)
	}

	return &DeviceControlResult{
		Device:        device,
		Command:       command,
		CommandLabel:  commandLabelByCommand(command),
		ResultMessage: commandResult.Message,
	}, nil
}

// getScopedDevice 负责按当前会话工作空间读取设备，统一拦截跨租户访问。
func (s *DeviceService) getScopedDevice(
	ctx context.Context,
	deviceID uint,
	requiredAccessLevel string,
) (*model.Device, error) {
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
	if err := s.ensureDeviceAccess(ctx, tenantCode, device.ID, requiredAccessLevel); err != nil {
		return nil, err
	}

	return &device, nil
}

// resolveTenantCode 负责解析当前设备请求应使用的工作空间，统一复用会话级上下文规则。
func (s *DeviceService) resolveTenantCode(ctx context.Context, requestedTenantCode string) (string, error) {
	return resolveScopedTenantCode(ctx, s.db, s.redis, requestedTenantCode)
}

// isHomeAssistantDiscoveredDevice 判断设备是否由 Home Assistant 网关自动发现。
func isHomeAssistantDiscoveredDevice(device model.Device) bool {
	return strings.EqualFold(strings.TrimSpace(device.SourceType), "home-assistant")
}

// isGatewayDiscoveredDevice 判断设备是否由具备现场接入能力的网关自动发现。
func isGatewayDiscoveredDevice(device model.Device) bool {
	return device.IsRealSource() &&
		strings.TrimSpace(device.GatewayCode) != "" &&
		strings.TrimSpace(device.ExternalDeviceID) != ""
}

// deviceSupportsBasicControl 判断设备是否支持当前平台提供的基础开关控制。
func deviceSupportsBasicControl(device model.Device) bool {
	if !isHomeAssistantDiscoveredDevice(device) {
		// 非 HA 设备继续交由其网关驱动判断，便于后续接入真实 MQTT、Zigbee 等执行器。
		return true
	}
	domain, _, found := strings.Cut(strings.ToLower(strings.TrimSpace(device.ExternalDeviceID)), ".")
	if !found {
		return false
	}
	switch domain {
	case "light", "switch", "fan":
		return true
	default:
		return false
	}
}

// ensureDeviceControlAvailable 统一校验基础动作类型和协议驱动的真实执行能力。
func (s *DeviceService) ensureDeviceControlAvailable(ctx context.Context, device model.Device) error {
	if !deviceSupportsBasicControl(device) {
		return fmt.Errorf("当前设备为只读实体，不支持开关控制")
	}
	if strings.TrimSpace(device.GatewayCode) == "" || strings.TrimSpace(device.ProtocolType) == "" || strings.TrimSpace(device.ExternalDeviceID) == "" {
		return fmt.Errorf("当前设备未完整绑定网关、协议和外部设备标识")
	}
	if s.deviceGateway == nil {
		return fmt.Errorf("设备控制执行器未初始化")
	}
	return s.deviceGateway.EnsureDeviceControlAvailable(ctx, device)
}

// fillControlAvailability 负责为设备 API 结果补充可执行性计算字段，不把判定持久化到数据库。
func (s *DeviceService) fillControlAvailability(ctx context.Context, device *model.Device) {
	if device == nil {
		return
	}
	if err := s.ensureDeviceControlAvailable(ctx, *device); err != nil {
		device.ControlSupported = false
		device.ControlAvailable = false
		return
	}
	device.ControlSupported = true
	device.ControlAvailable = s.ensureDeviceAccess(
		ctx,
		normalizeTenantCode(device.TenantCode),
		device.ID,
		deviceAccessLevelControl,
	) == nil
}

// fillControlAvailabilityForScope 复用列表级控制授权范围，避免逐设备重复查询用户和角色。
func (s *DeviceService) fillControlAvailabilityForScope(
	ctx context.Context,
	device *model.Device,
	controlScope *DeviceAccessScope,
) {
	if device == nil || controlScope == nil {
		return
	}
	if s.ensureDeviceControlAvailable(ctx, *device) != nil {
		device.ControlSupported = false
		return
	}
	device.ControlSupported = true
	if !controlScope.Restricted {
		device.ControlAvailable = true
		return
	}
	for _, deviceID := range controlScope.DeviceIDs {
		if deviceID == device.ID {
			device.ControlAvailable = true
			return
		}
	}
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
