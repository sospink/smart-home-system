package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/integration"
	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/timeseries"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DeviceGatewayService 负责设备接入网关、协议驱动与接入事件的查询和配置保存。
type DeviceGatewayService struct {
	db       *gorm.DB
	redis    *redis.Client
	registry *integration.Registry
	devices  *DeviceService
	influx   *timeseries.InfluxStore
}

// SetInfluxStore 接入真实 InfluxDB 遥测归档，供网关同步链路执行双写。
func (s *DeviceGatewayService) SetInfluxStore(store *timeseries.InfluxStore) {
	s.influx = store
}

// SetDeviceService 负责在服务初始化后接入统一设备访问范围解析器，避免网关只读接口绕过设备策略。
func (s *DeviceGatewayService) SetDeviceService(devices *DeviceService) {
	s.devices = devices
}

// NewDeviceGatewayService 负责创建设备接入网关服务。
func NewDeviceGatewayService(
	db *gorm.DB,
	redisClient *redis.Client,
	registry *integration.Registry,
) *DeviceGatewayService {
	return &DeviceGatewayService{
		db:       db,
		redis:    redisClient,
		registry: registry,
	}
}

// DeviceGatewayInput 描述保存网关配置时的输入参数。
type DeviceGatewayInput struct {
	GatewayCode string `json:"gateway_code"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	DriverType  string `json:"driver_type"`
	Description string `json:"description"`
	ConfigJSON  string `json:"config_json"`
}

// CreateGateway 负责在当前工作空间新增一个设备统一接入网关。
func (s *DeviceGatewayService) CreateGateway(
	ctx context.Context,
	input DeviceGatewayInput,
) (*DeviceGatewayOverview, error) {
	tenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	gatewayCode := normalizeGatewayCode(input.GatewayCode)
	if gatewayCode == "" {
		return nil, fmt.Errorf("网关编码只能包含小写字母、数字和连字符")
	}
	if err := validateDeviceGatewayInput(input); err != nil {
		return nil, err
	}
	var duplicateCount int64
	if err := s.db.WithContext(ctx).Model(&model.DeviceGateway{}).
		Where("tenant_code = ? AND gateway_code = ?", tenantCode, gatewayCode).
		Count(&duplicateCount).Error; err != nil {
		return nil, fmt.Errorf("检查网关编码是否重复失败: %w", err)
	}
	if duplicateCount > 0 {
		return nil, fmt.Errorf("当前工作空间已存在编码为 %s 的设备接入网关", gatewayCode)
	}
	configJSON, err := normalizeGatewayConfigJSON(input.ConfigJSON)
	if err != nil {
		return nil, err
	}

	gateway := &model.DeviceGateway{
		TenantCode:      tenantCode,
		Name:            strings.TrimSpace(input.Name),
		GatewayCode:     gatewayCode,
		Status:          normalizeGatewayStatus(input.Status),
		Host:            strings.TrimSpace(input.Host),
		Port:            normalizeGatewayPort(input.Port),
		DriverType:      normalizeGatewayDriverType(input.DriverType),
		ConfigJSON:      configJSON,
		Description:     strings.TrimSpace(input.Description),
		LastHeartbeatAt: time.Now(),
	}
	if adapter, ok := s.registry.GetByCode(gateway.DriverType); ok {
		gateway.DriverVersion = adapter.Meta().Version
		gateway.Capabilities = marshalCapabilities(adapter.Meta().Capabilities)
		gateway.ProtocolSummary = gatewayProtocolSummary(adapter.Meta())
	}
	if err := s.db.WithContext(ctx).Create(gateway).Error; err != nil {
		return nil, fmt.Errorf("创建设备接入网关失败: %w", err)
	}

	if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
		GatewayCode:  gateway.GatewayCode,
		DriverCode:   gateway.DriverType,
		ProtocolType: s.gatewayProtocolType(gateway.DriverType),
		EventType:    "config_update",
		Status:       "success",
		Message:      "创建设备接入网关",
		Detail:       fmt.Sprintf("网关状态=%s 地址=%s:%d", gateway.Status, gateway.Host, gateway.Port),
	}); err != nil {
		return nil, err
	}

	return s.GetOverviewByCode(ctx, gateway.GatewayCode)
}

// DeviceGatewayItem 描述网关详情回显结构。
type DeviceGatewayItem struct {
	ID                uint     `json:"id"`
	TenantCode        string   `json:"tenant_code"`
	Name              string   `json:"name"`
	GatewayCode       string   `json:"gateway_code"`
	Status            string   `json:"status"`
	Host              string   `json:"host"`
	Port              int      `json:"port"`
	ProtocolSummary   string   `json:"protocol_summary"`
	DriverType        string   `json:"driver_type"`
	DriverVersion     string   `json:"driver_version"`
	Capabilities      []string `json:"capabilities"`
	FieldAccessReady  bool     `json:"field_access_ready"`
	LastError         string   `json:"last_error"`
	ConfigJSON        string   `json:"config_json"`
	Description       string   `json:"description"`
	LastHeartbeatAt   string   `json:"last_heartbeat_at"`
	OnlineDeviceCount int      `json:"online_device_count"`
	TotalDeviceCount  int      `json:"total_device_count"`
}

// DeviceGatewayDriverItem 描述单个协议驱动的能力、状态与设备计数。
type DeviceGatewayDriverItem struct {
	Code                 string   `json:"code"`
	Name                 string   `json:"name"`
	ProtocolType         string   `json:"protocol_type"`
	Status               string   `json:"status"`
	Configured           bool     `json:"configured"`
	Version              string   `json:"version"`
	DefaultPort          int      `json:"default_port"`
	Capabilities         []string `json:"capabilities"`
	FieldAccessReady     bool     `json:"field_access_ready"`
	ExecutionReady       bool     `json:"execution_ready"`
	ConnectedDeviceCount int      `json:"connected_device_count"`
	LastHeartbeatAt      string   `json:"last_heartbeat_at"`
	LastError            string   `json:"last_error"`
	Description          string   `json:"description"`
}

// DeviceIntegrationEventItem 描述设备接入事件列表展示项。
type DeviceIntegrationEventItem struct {
	ID               uint   `json:"id"`
	TenantCode       string `json:"tenant_code"`
	GatewayCode      string `json:"gateway_code"`
	DriverCode       string `json:"driver_code"`
	ProtocolType     string `json:"protocol_type"`
	EventType        string `json:"event_type"`
	Status           string `json:"status"`
	DeviceID         *uint  `json:"device_id"`
	DeviceProductKey string `json:"device_product_key"`
	Message          string `json:"message"`
	Detail           string `json:"detail"`
	CreatedAt        string `json:"created_at"`
}

// DeviceGatewayOverview 描述设备接入网关页的总览数据。
type DeviceGatewayOverview struct {
	Gateway   DeviceGatewayItem         `json:"gateway"`
	Drivers   []DeviceGatewayDriverItem `json:"drivers"`
	Protocols []DeviceGatewayDriverItem `json:"protocols"`
}

// ListGateways 负责返回当前工作空间下的全部接入网关，供页面切换与联调使用。
func (s *DeviceGatewayService) ListGateways(ctx context.Context) ([]DeviceGatewayItem, error) {
	tenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	scope, err := s.resolveDeviceScope(ctx, tenantCode)
	if err != nil {
		return nil, err
	}
	if scope.Restricted && len(scope.DeviceIDs) == 0 {
		return []DeviceGatewayItem{}, nil
	}

	query := s.db.WithContext(ctx).Where("tenant_code = ?", tenantCode)
	if scope.Restricted {
		query = query.Where("gateway_code IN (?)", s.db.WithContext(ctx).
			Model(&model.Device{}).
			Select("DISTINCT gateway_code").
			Where("tenant_code = ? AND id IN ? AND gateway_code <> ''", tenantCode, scope.DeviceIDs))
	}

	var gateways []model.DeviceGateway
	if err := query.
		Order("id asc").
		Find(&gateways).Error; err != nil {
		return nil, fmt.Errorf("查询设备接入网关列表失败: %w", err)
	}

	items := make([]DeviceGatewayItem, 0, len(gateways))
	for index := range gateways {
		item, err := s.buildGatewayItem(ctx, &gateways[index])
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// DeviceGatewayDiscoverResult 描述自动发现设备后的汇总结果。
type DeviceGatewayDiscoverResult struct {
	GatewayCode      string `json:"gateway_code"`
	DiscoveredCount  int    `json:"discovered_count"`
	CreatedCount     int    `json:"created_count"`
	UpdatedCount     int    `json:"updated_count"`
	LastDiscoveredAt string `json:"last_discovered_at"`
}

// DeviceGatewaySyncResult 描述同步设备状态后的汇总结果。
type DeviceGatewaySyncResult struct {
	GatewayCode          string `json:"gateway_code"`
	UpdatedDeviceCount   int    `json:"updated_device_count"`
	FailedDeviceCount    int    `json:"failed_device_count"`
	TelemetryCount       int    `json:"telemetry_count"`
	FailedTelemetryCount int    `json:"failed_telemetry_count"`
	LastSyncedAt         string `json:"last_synced_at"`
	Status               string `json:"status"`
}

// DeviceRealtimeState 描述实时监控从外部网关只读回来的单设备状态。
type DeviceRealtimeState struct {
	DeviceID     uint
	Status       string
	StatusSource string
	ReportedAt   time.Time
}

// DeviceRealtimeRefreshResult 描述当前工作空间真实网关的只读回读结果。
type DeviceRealtimeRefreshResult struct {
	GatewayCount         int
	FailedGatewayCount   int
	ExpectedDeviceCount  int
	RefreshedDeviceCount int
	LastError            string
	States               []DeviceRealtimeState
}

// ReadRealtimeDeviceStates 负责批量读取当前工作空间已就绪现场驱动的设备状态。
// 此方法只做网络读取，不执行发现、控制、数据库状态回写或遥测历史写入。
func (s *DeviceGatewayService) ReadRealtimeDeviceStates(
	ctx context.Context,
	tenantCode string,
) (*DeviceRealtimeRefreshResult, error) {
	normalizedTenantCode := strings.TrimSpace(tenantCode)
	if normalizedTenantCode == "" {
		return nil, fmt.Errorf("实时状态回读缺少工作空间编码")
	}

	var gateways []model.DeviceGateway
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND status = ?", normalizedTenantCode, "active").
		Order("id asc").
		Find(&gateways).Error; err != nil {
		return nil, fmt.Errorf("查询实时状态网关失败: %w", err)
	}

	result := &DeviceRealtimeRefreshResult{States: make([]DeviceRealtimeState, 0)}
	for index := range gateways {
		gateway := gateways[index]
		adapter, ok := s.registry.GetByCode(gateway.DriverType)
		if !ok || !adapter.Meta().FieldAccessReady {
			continue
		}
		reader, ok := adapter.(integration.RealtimeStateReader)
		if !ok {
			continue
		}
		result.GatewayCount++

		var devices []model.Device
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ? AND gateway_code = ? AND source_kind = ?", normalizedTenantCode, gateway.GatewayCode, model.DeviceSourceKindReal).
			Order("id asc").
			Find(&devices).Error; err != nil {
			return nil, fmt.Errorf("查询实时状态设备失败: %w", err)
		}
		result.ExpectedDeviceCount += len(devices)
		if len(devices) == 0 {
			continue
		}

		bindings := make([]integration.DeviceBinding, 0, len(devices))
		deviceIDMap := make(map[string]uint, len(devices))
		for _, device := range devices {
			bindings = append(bindings, buildDeviceBinding(device))
			deviceIDMap[strings.ToLower(strings.TrimSpace(device.ExternalDeviceID))] = device.ID
		}
		snapshots, err := reader.ReadRealtimeStates(ctx, toGatewayConfig(gateway), bindings)
		if err != nil {
			result.FailedGatewayCount++
			result.LastError = err.Error()
			continue
		}
		for _, snapshot := range snapshots {
			deviceID, found := deviceIDMap[strings.ToLower(strings.TrimSpace(snapshot.ExternalDeviceID))]
			if !found {
				continue
			}
			result.States = append(result.States, DeviceRealtimeState{
				DeviceID:     deviceID,
				Status:       normalizeDeviceStatus(snapshot.Status),
				StatusSource: adapter.Meta().Code + "-live",
				ReportedAt:   snapshot.ReportedAt,
			})
			result.RefreshedDeviceCount++
		}
		if len(snapshots) < len(devices) {
			result.LastError = fmt.Sprintf("网关 %s 有 %d 条实体未返回当前状态", gateway.Name, len(devices)-len(snapshots))
		}
	}

	return result, nil
}

// GetOverview 负责返回设备接入网关和驱动注册状态的总览信息。
func (s *DeviceGatewayService) GetOverview(ctx context.Context) (*DeviceGatewayOverview, error) {
	return s.GetOverviewByCode(ctx, "")
}

// GetOverviewByCode 负责按网关编码返回指定网关及驱动状态。
func (s *DeviceGatewayService) GetOverviewByCode(ctx context.Context, gatewayCode string) (*DeviceGatewayOverview, error) {
	gateway, err := s.getGatewayByCodeOrPrimary(ctx, gatewayCode)
	if err != nil {
		return nil, err
	}

	gatewayItem, err := s.buildGatewayItem(ctx, gateway)
	if err != nil {
		return nil, err
	}

	drivers, err := s.ListDrivers(ctx, gateway.GatewayCode)
	if err != nil {
		return nil, err
	}

	return &DeviceGatewayOverview{
		Gateway:   gatewayItem,
		Drivers:   drivers,
		Protocols: drivers,
	}, nil
}

// UpdateGateway 负责保存统一接入网关配置，供网关页编辑抽屉使用。
func (s *DeviceGatewayService) UpdateGateway(
	ctx context.Context,
	gatewayID uint,
	input DeviceGatewayInput,
) (*DeviceGatewayOverview, error) {
	gateway, err := s.getGatewayByID(ctx, gatewayID)
	if err != nil {
		return nil, err
	}
	if err := validateDeviceGatewayInput(input); err != nil {
		return nil, err
	}

	gateway.Name = strings.TrimSpace(input.Name)
	gateway.Status = normalizeGatewayStatus(input.Status)
	gateway.Host = strings.TrimSpace(input.Host)
	gateway.Port = normalizeGatewayPort(input.Port)
	gateway.DriverType = normalizeGatewayDriverType(input.DriverType)
	gateway.Description = strings.TrimSpace(input.Description)
	configJSON, err := normalizeGatewayConfigJSON(input.ConfigJSON)
	if err != nil {
		return nil, err
	}
	gateway.ConfigJSON = configJSON
	gateway.LastHeartbeatAt = time.Now()

	if adapter, ok := s.registry.GetByCode(gateway.DriverType); ok {
		gateway.DriverVersion = adapter.Meta().Version
		gateway.Capabilities = marshalCapabilities(adapter.Meta().Capabilities)
		gateway.ProtocolSummary = gatewayProtocolSummary(adapter.Meta())
	} else {
		gateway.DriverVersion = ""
		gateway.Capabilities = ""
		gateway.ProtocolSummary = ""
	}

	if err := s.db.WithContext(ctx).Save(gateway).Error; err != nil {
		return nil, fmt.Errorf("保存设备接入网关失败: %w", err)
	}

	if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
		GatewayCode:  gateway.GatewayCode,
		DriverCode:   gateway.DriverType,
		ProtocolType: s.gatewayProtocolType(gateway.DriverType),
		EventType:    "config_update",
		Status:       "success",
		Message:      "更新设备接入网关配置",
		Detail:       fmt.Sprintf("网关状态=%s 地址=%s:%d", gateway.Status, gateway.Host, gateway.Port),
	}); err != nil {
		return nil, err
	}

	return s.GetOverviewByCode(ctx, gateway.GatewayCode)
}

// ListDrivers 负责返回当前已注册的协议驱动列表。
func (s *DeviceGatewayService) ListDrivers(
	ctx context.Context,
	gatewayCode string,
) ([]DeviceGatewayDriverItem, error) {
	gateway, err := s.getGatewayByCodeOrPrimary(ctx, gatewayCode)
	if err != nil {
		return nil, err
	}

	items := make([]DeviceGatewayDriverItem, 0, len(s.registry.List()))
	adapters := make([]integration.Adapter, 0, len(s.registry.List()))
	if gateway.DriverType == "home-assistant" {
		adapter, ok := s.registry.GetByCode(gateway.DriverType)
		if !ok {
			return nil, fmt.Errorf("Home Assistant 接入驱动未注册")
		}
		adapters = []integration.Adapter{adapter}
	} else {
		for _, adapter := range s.registry.List() {
			if adapter.Meta().Code == "home-assistant" {
				continue
			}
			adapters = append(adapters, adapter)
		}
	}

	for _, adapter := range adapters {
		meta := adapter.Meta()
		connectedCount, err := s.countProtocolDevices(ctx, gateway.GatewayCode, string(meta.ProtocolType))
		if err != nil {
			return nil, err
		}

		health, err := adapter.Health(ctx, toGatewayConfig(*gateway))
		if err != nil {
			return nil, fmt.Errorf("查询驱动运行态失败: %w", err)
		}

		status := health.Status
		lastError := health.LastError
		lastHeartbeatAt := ""
		if !health.LastHeartbeatAt.IsZero() {
			lastHeartbeatAt = health.LastHeartbeatAt.Format(timeLayoutRFC3339)
		}
		if gateway.Status == "inactive" {
			status = "offline"
		}
		if gateway.LastError != "" && gateway.DriverType == meta.Code {
			lastError = gateway.LastError
		}

		items = append(items, DeviceGatewayDriverItem{
			Code:                 meta.Code,
			Name:                 meta.Name,
			ProtocolType:         string(meta.ProtocolType),
			Status:               status,
			Configured:           gateway.DriverType == meta.Code,
			Version:              meta.Version,
			DefaultPort:          meta.DefaultPort,
			Capabilities:         capabilitiesToStrings(meta.Capabilities),
			FieldAccessReady:     meta.FieldAccessReady,
			ExecutionReady:       meta.ExecutionReady,
			ConnectedDeviceCount: connectedCount,
			LastHeartbeatAt:      lastHeartbeatAt,
			LastError:            lastError,
			Description:          meta.Description,
		})
	}

	return items, nil
}

// ListEvents 负责返回设备接入相关的最近事件。
func (s *DeviceGatewayService) ListEvents(
	ctx context.Context,
	gatewayCode string,
	limit int,
) ([]DeviceIntegrationEventItem, error) {
	gateway, err := s.getGatewayByCodeOrPrimary(ctx, gatewayCode)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 10
	}

	scope, err := s.resolveDeviceScope(ctx, gateway.TenantCode)
	if err != nil {
		return nil, err
	}
	if scope.Restricted && len(scope.DeviceIDs) == 0 {
		return []DeviceIntegrationEventItem{}, nil
	}

	eventQuery := s.db.WithContext(ctx).
		Where("tenant_code = ? AND gateway_code = ?", gateway.TenantCode, gateway.GatewayCode)
	if scope.Restricted {
		// 受限账号只读取明确绑定到授权设备的事件，网关级配置与发现事件不暴露设备和地址信息。
		eventQuery = eventQuery.Where("device_id IN ?", scope.DeviceIDs)
	}

	var events []model.DeviceIntegrationEvent
	if err := eventQuery.
		Order("id desc").
		Limit(limit).
		Find(&events).Error; err != nil {
		return nil, fmt.Errorf("查询设备接入事件失败: %w", err)
	}

	items := make([]DeviceIntegrationEventItem, 0, len(events))
	for _, event := range events {
		items = append(items, DeviceIntegrationEventItem{
			ID:               event.ID,
			TenantCode:       event.TenantCode,
			GatewayCode:      event.GatewayCode,
			DriverCode:       event.DriverCode,
			ProtocolType:     event.ProtocolType,
			EventType:        event.EventType,
			Status:           event.Status,
			DeviceID:         event.DeviceID,
			DeviceProductKey: event.DeviceProductKey,
			Message:          event.Message,
			Detail:           event.Detail,
			CreatedAt:        event.CreatedAt.Format(timeLayoutRFC3339),
		})
	}

	return items, nil
}

// DiscoverGateway 负责基于当前已注册驱动执行一次设备发现。
func (s *DeviceGatewayService) DiscoverGateway(
	ctx context.Context,
	gatewayCode string,
) (*DeviceGatewayDiscoverResult, error) {
	gateway, err := s.getGatewayByCodeOrPrimary(ctx, gatewayCode)
	if err != nil {
		return nil, err
	}

	currentTenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	discoveredCount := 0
	createdCount := 0
	updatedCount := 0

	adapters := s.discoveryAdapters(gateway.DriverType)
	if len(adapters) == 0 {
		return nil, fmt.Errorf("网关驱动 %s 未注册，无法发现设备", gateway.DriverType)
	}
	for _, adapter := range adapters {
		devices, err := adapter.DiscoverDevices(ctx, toGatewayConfig(*gateway))
		if err != nil {
			if recordErr := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
				GatewayCode:  gateway.GatewayCode,
				DriverCode:   adapter.Meta().Code,
				ProtocolType: string(adapter.Meta().ProtocolType),
				EventType:    "discover",
				Status:       "failed",
				Message:      "自动发现设备失败",
				Detail:       err.Error(),
			}); recordErr != nil {
				return nil, recordErr
			}
			gateway.LastError = err.Error()
			if adapter.Meta().FieldAccessReady {
				gateway.LastHeartbeatAt = now
			}
			if saveErr := s.db.WithContext(ctx).Save(gateway).Error; saveErr != nil {
				return nil, fmt.Errorf("保存设备发现失败状态失败: %w", saveErr)
			}
			if adapter.Meta().FieldAccessReady {
				if gateway.DriverType != "home-assistant" {
					return nil, fmt.Errorf("执行%s设备发现失败: %w", adapter.Meta().Name, err)
				}
				return nil, fmt.Errorf("执行 Home Assistant 设备发现失败: %w", err)
			}
			return nil, fmt.Errorf("当前网关未接入可执行驱动: %w", err)
		}

		for _, discovered := range devices {
			discoveredCount++

			var existing model.Device
			findErr := s.db.WithContext(ctx).
				Where("tenant_code = ? AND product_key = ?", currentTenantCode, discovered.ProductKey).
				First(&existing).Error
			if findErr != nil && findErr != gorm.ErrRecordNotFound {
				return nil, fmt.Errorf("查询已发现设备失败: %w", findErr)
			}

			device := model.Device{
				Name:             discovered.Name,
				ProductKey:       discovered.ProductKey,
				Category:         discovered.Category,
				ModelCode:        discovered.ModelCode,
				TenantCode:       currentTenantCode,
				GroupName:        discovered.GroupName,
				Tags:             strings.Join(discovered.Tags, ","),
				Status:           normalizeDeviceStatus(discovered.Status),
				GatewayCode:      gateway.GatewayCode,
				ProtocolType:     string(discovered.ProtocolType),
				SourceType:       discovered.SourceType,
				SourceKind:       sourceKindForDriver(adapter.Meta()),
				ExternalDeviceID: discovered.ExternalDeviceID,
				Description:      discovered.Description,
				LastSyncAt:       &now,
			}

			if findErr == gorm.ErrRecordNotFound {
				if err := s.db.WithContext(ctx).Create(&device).Error; err != nil {
					return nil, fmt.Errorf("写入自动发现设备失败: %w", err)
				}
				createdCount++
			} else {
				existing.Name = device.Name
				existing.Category = device.Category
				existing.ModelCode = device.ModelCode
				existing.GroupName = device.GroupName
				existing.Tags = device.Tags
				existing.Status = device.Status
				existing.GatewayCode = device.GatewayCode
				existing.ProtocolType = device.ProtocolType
				existing.SourceType = device.SourceType
				existing.SourceKind = device.SourceKind
				existing.ExternalDeviceID = device.ExternalDeviceID
				existing.Description = device.Description
				existing.LastSyncAt = device.LastSyncAt

				if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
					return nil, fmt.Errorf("更新自动发现设备失败: %w", err)
				}
				device = existing
				updatedCount++
			}

			if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
				GatewayCode:      gateway.GatewayCode,
				DriverCode:       adapter.Meta().Code,
				ProtocolType:     string(adapter.Meta().ProtocolType),
				EventType:        "discover",
				Status:           "success",
				DeviceID:         &device.ID,
				DeviceProductKey: device.ProductKey,
				Message:          "发现设备成功",
				Detail:           fmt.Sprintf("设备=%s 来源=%s", device.Name, device.SourceType),
			}); err != nil {
				return nil, err
			}
		}
	}

	gateway.LastHeartbeatAt = now
	gateway.LastError = ""
	if err := s.db.WithContext(ctx).Save(gateway).Error; err != nil {
		return nil, fmt.Errorf("更新网关发现时间失败: %w", err)
	}

	return &DeviceGatewayDiscoverResult{
		GatewayCode:      gateway.GatewayCode,
		DiscoveredCount:  discoveredCount,
		CreatedCount:     createdCount,
		UpdatedCount:     updatedCount,
		LastDiscoveredAt: now.Format(timeLayoutRFC3339),
	}, nil
}

// SyncGateway 负责基于统一驱动契约同步当前网关下设备状态与遥测数据。
func (s *DeviceGatewayService) SyncGateway(
	ctx context.Context,
	gatewayCode string,
) (*DeviceGatewaySyncResult, error) {
	gateway, err := s.getGatewayByCodeOrPrimary(ctx, gatewayCode)
	if err != nil {
		return nil, err
	}

	var devices []model.Device
	deviceQuery := s.db.WithContext(ctx).Where(
		"tenant_code = ? AND gateway_code = ? AND source_kind = ?",
		gateway.TenantCode,
		gateway.GatewayCode,
		model.DeviceSourceKindReal,
	)
	if err := deviceQuery.
		Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("查询网关设备失败: %w", err)
	}

	now := time.Now()
	updatedCount := 0
	failedDeviceCount := 0
	telemetryCount := 0
	failedTelemetryCount := 0
	lastFailure := ""
	adapter, ok := s.registry.GetByCode(gateway.DriverType)
	if !ok {
		return nil, fmt.Errorf("网关驱动 %s 未注册，无法同步设备状态", gateway.DriverType)
	}
	if !adapter.Meta().FieldAccessReady {
		health, healthErr := adapter.Health(ctx, toGatewayConfig(*gateway))
		diagnosis := "当前未接入现场执行器，无法同步设备状态"
		if healthErr != nil {
			diagnosis = healthErr.Error()
		} else if health != nil && strings.TrimSpace(health.LastError) != "" {
			diagnosis = health.LastError
		}
		gateway.LastError = diagnosis
		if err := s.db.WithContext(ctx).Save(gateway).Error; err != nil {
			return nil, fmt.Errorf("保存网关同步失败状态失败: %w", err)
		}
		if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
			GatewayCode:  gateway.GatewayCode,
			DriverCode:   adapter.Meta().Code,
			ProtocolType: string(adapter.Meta().ProtocolType),
			EventType:    "sync",
			Status:       "failed",
			Message:      "设备状态同步失败",
			Detail:       diagnosis,
		}); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("当前网关未接入可执行驱动: %s", diagnosis)
	}
	if len(devices) == 0 {
		return nil, fmt.Errorf("当前网关没有可同步设备，请先执行设备发现")
	}
	if adapter.Meta().FieldAccessReady {
		// 现场网关整体不可用时先快速失败，避免每个实体依次等待网络超时。
		health, healthErr := adapter.Health(ctx, toGatewayConfig(*gateway))
		if healthErr != nil || health == nil || health.Status != "ready" {
			diagnosis := fmt.Sprintf("%s当前不可用", adapter.Meta().Name)
			if healthErr != nil {
				diagnosis = healthErr.Error()
			} else if health != nil && strings.TrimSpace(health.LastError) != "" {
				diagnosis = health.LastError
			}
			gateway.LastHeartbeatAt = now
			if health != nil && !health.LastHeartbeatAt.IsZero() {
				gateway.LastHeartbeatAt = health.LastHeartbeatAt
			}
			gateway.LastError = diagnosis
			if err := s.db.WithContext(ctx).Save(gateway).Error; err != nil {
				return nil, fmt.Errorf("保存现场网关失败状态失败: %w", err)
			}
			if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
				GatewayCode:  gateway.GatewayCode,
				DriverCode:   adapter.Meta().Code,
				ProtocolType: string(adapter.Meta().ProtocolType),
				EventType:    "sync",
				Status:       "failed",
				Message:      "现场网关状态同步失败",
				Detail:       diagnosis,
			}); err != nil {
				return nil, err
			}
			if gateway.DriverType == "home-assistant" {
				return nil, fmt.Errorf("Home Assistant 网关不可用：%s", diagnosis)
			}
			return nil, fmt.Errorf("现场网关不可用：%s", diagnosis)
		}
	}

	for _, device := range devices {
		adapter, ok := s.lookupAdapter(device.ProtocolType, gateway.DriverType)
		if !ok {
			failedDeviceCount++
			lastFailure = fmt.Sprintf("设备 %s 未找到可用协议驱动", device.Name)
			if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
				GatewayCode:      gateway.GatewayCode,
				DriverCode:       gateway.DriverType,
				ProtocolType:     device.ProtocolType,
				EventType:        "sync",
				Status:           "failed",
				DeviceID:         &device.ID,
				DeviceProductKey: device.ProductKey,
				Message:          "设备状态同步失败",
				Detail:           "未找到可用协议驱动",
			}); err != nil {
				return nil, err
			}
			continue
		}

		binding := buildDeviceBinding(device)
		snapshot, err := adapter.SyncDeviceState(ctx, toGatewayConfig(*gateway), binding)
		if err != nil {
			failedDeviceCount++
			lastFailure = err.Error()
			if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
				GatewayCode:      gateway.GatewayCode,
				DriverCode:       adapter.Meta().Code,
				ProtocolType:     string(adapter.Meta().ProtocolType),
				EventType:        "sync",
				Status:           "failed",
				DeviceID:         &device.ID,
				DeviceProductKey: device.ProductKey,
				Message:          "设备状态同步失败",
				Detail:           err.Error(),
			}); err != nil {
				return nil, err
			}
			continue
		}

		device.Status = normalizeDeviceStatus(snapshot.Status)
		device.LastSyncAt = &snapshot.ReportedAt
		if err := s.db.WithContext(ctx).Save(&device).Error; err != nil {
			return nil, fmt.Errorf("保存设备同步状态失败: %w", err)
		}
		updatedCount++

		telemetries, err := adapter.PullTelemetry(ctx, toGatewayConfig(*gateway), buildDeviceBinding(device))
		if err != nil {
			failedTelemetryCount++
			lastFailure = err.Error()
			if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
				GatewayCode:      gateway.GatewayCode,
				DriverCode:       adapter.Meta().Code,
				ProtocolType:     string(adapter.Meta().ProtocolType),
				EventType:        "telemetry",
				Status:           "failed",
				DeviceID:         &device.ID,
				DeviceProductKey: device.ProductKey,
				Message:          "遥测拉取失败",
				Detail:           err.Error(),
			}); err != nil {
				return nil, err
			}
		} else {
			points := make([]model.TelemetryPoint, 0, len(telemetries))
			for _, telemetry := range telemetries {
				payloadJSON, err := marshalPayloadJSON(telemetry.Payload)
				if err != nil {
					return nil, err
				}

				point := model.TelemetryPoint{
					DeviceID:     device.ID,
					DeviceName:   device.Name,
					ProductKey:   device.ProductKey,
					TenantCode:   device.TenantCode,
					SourceType:   telemetry.SourceType,
					IsSample:     !device.IsRealSource(),
					MetricType:   telemetry.MetricCode,
					NumericValue: telemetry.Value,
					StringValue:  telemetry.TextValue,
					Unit:         telemetry.Unit,
					PayloadJSON:  payloadJSON,
					ReportedAt:   telemetry.ReportedAt,
				}

				if err := s.db.WithContext(ctx).Create(&point).Error; err != nil {
					return nil, fmt.Errorf("写入遥测数据失败: %w", err)
				}
				points = append(points, point)
				telemetryCount++
			}
			if s.influx != nil {
				// HA 遥测完成 MySQL 索引写入后同步归档，失败计入本次网关部分成功状态。
				if err := s.influx.WritePoints(ctx, points); err != nil {
					failedTelemetryCount++
					lastFailure = err.Error()
					if eventErr := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
						GatewayCode: gateway.GatewayCode, DriverCode: adapter.Meta().Code,
						ProtocolType: string(adapter.Meta().ProtocolType), EventType: "telemetry",
						Status: "failed", DeviceID: &device.ID, DeviceProductKey: device.ProductKey,
						Message: "InfluxDB 遥测归档失败", Detail: err.Error(),
					}); eventErr != nil {
						return nil, eventErr
					}
				}
			}
		}

		if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
			GatewayCode:      gateway.GatewayCode,
			DriverCode:       adapter.Meta().Code,
			ProtocolType:     string(adapter.Meta().ProtocolType),
			EventType:        "sync",
			Status:           "success",
			DeviceID:         &device.ID,
			DeviceProductKey: device.ProductKey,
			Message:          "设备状态同步成功",
			Detail:           fmt.Sprintf("状态=%s 最近上报=%s", device.Status, snapshot.ReportedAt.Format(timeLayoutRFC3339)),
		}); err != nil {
			return nil, err
		}
	}

	// 汇总状态必须真实反映逐设备执行结果，避免全部失败时仍返回固定成功。
	status := "success"
	gateway.LastHeartbeatAt = now
	gateway.LastError = ""
	if failedDeviceCount > 0 || failedTelemetryCount > 0 {
		status = "partial_success"
		gateway.LastError = fmt.Sprintf(
			"状态同步失败 %d 台，遥测拉取失败 %d 台，最近错误：%s",
			failedDeviceCount,
			failedTelemetryCount,
			lastFailure,
		)
	}
	if err := s.db.WithContext(ctx).Save(gateway).Error; err != nil {
		return nil, fmt.Errorf("更新网关同步时间失败: %w", err)
	}
	if updatedCount == 0 && failedDeviceCount > 0 {
		return nil, fmt.Errorf("设备状态同步全部失败：%s", gateway.LastError)
	}

	return &DeviceGatewaySyncResult{
		GatewayCode:          gateway.GatewayCode,
		UpdatedDeviceCount:   updatedCount,
		FailedDeviceCount:    failedDeviceCount,
		TelemetryCount:       telemetryCount,
		FailedTelemetryCount: failedTelemetryCount,
		LastSyncedAt:         now.Format(timeLayoutRFC3339),
		Status:               status,
	}, nil
}

// ExecuteDeviceCommand 负责通过统一协议适配器执行设备控制命令。
func (s *DeviceGatewayService) ExecuteDeviceCommand(
	ctx context.Context,
	device *model.Device,
	request integration.CommandRequest,
) (*integration.CommandResult, error) {
	gateway, err := s.getGatewayByCodeOrPrimary(ctx, device.GatewayCode)
	if err != nil {
		return nil, err
	}

	adapter, ok := s.lookupAdapter(device.ProtocolType, gateway.DriverType)
	if !ok {
		return nil, fmt.Errorf("未找到可用协议驱动")
	}

	result, err := adapter.SendCommand(ctx, toGatewayConfig(*gateway), buildDeviceBinding(*device), request)
	if err != nil {
		if recordErr := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
			GatewayCode:      gateway.GatewayCode,
			DriverCode:       adapter.Meta().Code,
			ProtocolType:     string(adapter.Meta().ProtocolType),
			EventType:        "control",
			Status:           "failed",
			DeviceID:         &device.ID,
			DeviceProductKey: device.ProductKey,
			Message:          "设备控制失败",
			Detail:           err.Error(),
		}); recordErr != nil {
			return nil, recordErr
		}
		return nil, err
	}

	if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
		GatewayCode:      gateway.GatewayCode,
		DriverCode:       adapter.Meta().Code,
		ProtocolType:     string(adapter.Meta().ProtocolType),
		EventType:        "control",
		Status:           "success",
		DeviceID:         &device.ID,
		DeviceProductKey: device.ProductKey,
		Message:          "设备控制成功",
		Detail:           result.Message,
	}); err != nil {
		return nil, err
	}

	return result, nil
}

// EnsureDeviceControlAvailable 负责确认设备已绑定具备真实现场执行能力的控制驱动。
func (s *DeviceGatewayService) EnsureDeviceControlAvailable(ctx context.Context, device model.Device) error {
	if s == nil || s.registry == nil {
		return fmt.Errorf("设备控制执行器未初始化")
	}
	if strings.TrimSpace(device.GatewayCode) == "" || strings.TrimSpace(device.ProtocolType) == "" || strings.TrimSpace(device.ExternalDeviceID) == "" {
		return fmt.Errorf("设备未完整绑定网关、协议和外部设备标识")
	}

	// 只查询设备明确绑定的当前工作空间网关，禁止回退到其它默认网关。
	var gateway model.DeviceGateway
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND gateway_code = ?", normalizeTenantCode(device.TenantCode), device.GatewayCode).
		First(&gateway).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("设备绑定的接入网关不存在")
		}
		return fmt.Errorf("查询设备接入网关失败: %w", err)
	}
	if gateway.Status != "active" {
		return fmt.Errorf("设备绑定的接入网关未启用")
	}

	adapter, ok := s.registry.GetByCode(strings.TrimSpace(gateway.DriverType))
	if !ok {
		return fmt.Errorf("未找到设备接入网关配置的协议驱动")
	}
	meta := adapter.Meta()
	if meta.ProtocolType != integration.ProtocolType(strings.TrimSpace(device.ProtocolType)) {
		return fmt.Errorf("设备协议与接入网关驱动不匹配")
	}
	if !meta.ExecutionReady {
		return fmt.Errorf("%s尚未接入现场执行器", meta.Name)
	}
	for _, capability := range meta.Capabilities {
		if capability == integration.CapabilityControl {
			return nil
		}
	}
	return fmt.Errorf("%s不支持设备控制", meta.Name)
}

// getPrimaryGateway 负责返回默认演示网关。
func (s *DeviceGatewayService) getPrimaryGateway(ctx context.Context) (*model.DeviceGateway, error) {
	currentTenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	scope, err := s.resolveDeviceScope(ctx, currentTenantCode)
	if err != nil {
		return nil, err
	}
	if scope.Restricted && len(scope.DeviceIDs) == 0 {
		return nil, newAccessError("当前账号暂无可见的设备接入网关")
	}

	query := s.db.WithContext(ctx).Where("tenant_code = ?", currentTenantCode)
	if scope.Restricted {
		query = query.Where("gateway_code IN (?)", s.db.WithContext(ctx).
			Model(&model.Device{}).
			Select("DISTINCT gateway_code").
			Where("tenant_code = ? AND id IN ? AND gateway_code <> ''", currentTenantCode, scope.DeviceIDs))
	}

	var gateway model.DeviceGateway
	if err := query.
		Order("id asc").
		First(&gateway).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			if scope.Restricted {
				return nil, newAccessError("当前账号暂无可见的设备接入网关")
			}
			return nil, fmt.Errorf("设备接入网关不存在")
		}
		return nil, fmt.Errorf("查询设备接入网关失败: %w", err)
	}

	return &gateway, nil
}

// getGatewayByCodeOrPrimary 负责优先按编码查找网关，未提供编码时回退到默认网关。
func (s *DeviceGatewayService) getGatewayByCodeOrPrimary(ctx context.Context, gatewayCode string) (*model.DeviceGateway, error) {
	if strings.TrimSpace(gatewayCode) == "" {
		return s.getPrimaryGateway(ctx)
	}

	currentTenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	var gateway model.DeviceGateway
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND gateway_code = ?", currentTenantCode, strings.TrimSpace(gatewayCode)).
		First(&gateway).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("设备接入网关不存在")
		}
		return nil, fmt.Errorf("查询设备接入网关失败: %w", err)
	}
	if err := s.ensureGatewayViewAccess(ctx, &gateway); err != nil {
		return nil, err
	}

	return &gateway, nil
}

// getGatewayByID 负责按主键查找网关。
func (s *DeviceGatewayService) getGatewayByID(ctx context.Context, gatewayID uint) (*model.DeviceGateway, error) {
	currentTenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	var gateway model.DeviceGateway
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", gatewayID, currentTenantCode).
		First(&gateway).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("设备接入网关不存在")
		}
		return nil, fmt.Errorf("查询设备接入网关失败: %w", err)
	}

	return &gateway, nil
}

// buildGatewayItem 负责构建网关页展示用的统一结构。
func (s *DeviceGatewayService) buildGatewayItem(
	ctx context.Context,
	gateway *model.DeviceGateway,
) (DeviceGatewayItem, error) {
	totalDeviceCount, onlineDeviceCount, err := s.countGatewayDevices(ctx, gateway.TenantCode, gateway.GatewayCode)
	if err != nil {
		return DeviceGatewayItem{}, err
	}

	protocolSummary := gateway.ProtocolSummary
	fieldAccessReady := false
	if adapter, ok := s.registry.GetByCode(gateway.DriverType); ok {
		meta := adapter.Meta()
		fieldAccessReady = meta.FieldAccessReady
		if gateway.DriverType == "home-assistant" {
			protocolSummary = gatewayProtocolSummary(meta)
		}
	}

	return DeviceGatewayItem{
		ID:                gateway.ID,
		TenantCode:        gateway.TenantCode,
		Name:              gateway.Name,
		GatewayCode:       gateway.GatewayCode,
		Status:            gateway.Status,
		Host:              gateway.Host,
		Port:              gateway.Port,
		ProtocolSummary:   protocolSummary,
		DriverType:        gateway.DriverType,
		DriverVersion:     gateway.DriverVersion,
		Capabilities:      splitCapabilities(gateway.Capabilities),
		FieldAccessReady:  fieldAccessReady,
		LastError:         gateway.LastError,
		ConfigJSON:        gateway.ConfigJSON,
		Description:       gateway.Description,
		LastHeartbeatAt:   gateway.LastHeartbeatAt.Format(timeLayoutRFC3339),
		OnlineDeviceCount: onlineDeviceCount,
		TotalDeviceCount:  totalDeviceCount,
	}, nil
}

// sourceKindForDriver 根据驱动是否具备现场接入能力确定自动发现设备的来源性质。
func sourceKindForDriver(meta integration.ProtocolDriverMeta) string {
	if meta.FieldAccessReady {
		return model.DeviceSourceKindReal
	}
	return model.DeviceSourceKindSample
}

// gatewayProtocolSummary 负责把单网关接入能力收口为当前驱动，而非平台全部协议合集。
func gatewayProtocolSummary(meta integration.ProtocolDriverMeta) string {
	if meta.ProtocolType == integration.ProtocolHomeAssistant {
		return "Home Assistant REST API"
	}
	return meta.Name
}

// countGatewayDevices 负责统计指定网关管理下的设备数量与在线数量。
func (s *DeviceGatewayService) countGatewayDevices(
	ctx context.Context,
	tenantCode string,
	gatewayCode string,
) (int, int, error) {
	scope, err := s.resolveDeviceScope(ctx, tenantCode)
	if err != nil {
		return 0, 0, err
	}
	if scope.Restricted && len(scope.DeviceIDs) == 0 {
		return 0, 0, nil
	}

	dbQuery := s.db.WithContext(ctx).Model(&model.Device{})
	if tenantCode = normalizeTenantCode(tenantCode); tenantCode != "" {
		dbQuery = dbQuery.Where("tenant_code = ?", tenantCode)
	}
	if strings.TrimSpace(gatewayCode) != "" {
		dbQuery = dbQuery.Where("gateway_code = ?", gatewayCode)
	}
	if scope.Restricted {
		dbQuery = dbQuery.Where("id IN ?", scope.DeviceIDs)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return 0, 0, fmt.Errorf("统计网关设备总数失败: %w", err)
	}

	var online int64
	onlineQuery := s.db.WithContext(ctx).Model(&model.Device{}).Where("status = ?", "online")
	if tenantCode = normalizeTenantCode(tenantCode); tenantCode != "" {
		onlineQuery = onlineQuery.Where("tenant_code = ?", tenantCode)
	}
	if strings.TrimSpace(gatewayCode) != "" {
		onlineQuery = onlineQuery.Where("gateway_code = ?", gatewayCode)
	}
	if scope.Restricted {
		onlineQuery = onlineQuery.Where("id IN ?", scope.DeviceIDs)
	}

	if err := onlineQuery.Count(&online).Error; err != nil {
		return 0, 0, fmt.Errorf("统计网关在线设备失败: %w", err)
	}

	return int(total), int(online), nil
}

// countProtocolDevices 负责统计某协议类型对应的设备数。
func (s *DeviceGatewayService) countProtocolDevices(
	ctx context.Context,
	gatewayCode string,
	protocolType string,
) (int, error) {
	currentTenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return 0, err
	}

	scope, err := s.resolveDeviceScope(ctx, currentTenantCode)
	if err != nil {
		return 0, err
	}
	if scope.Restricted && len(scope.DeviceIDs) == 0 {
		return 0, nil
	}

	query := s.db.WithContext(ctx).
		Model(&model.Device{}).
		Where("tenant_code = ? AND gateway_code = ? AND protocol_type = ?", currentTenantCode, gatewayCode, protocolType)
	if scope.Restricted {
		query = query.Where("id IN ?", scope.DeviceIDs)
	}

	var total int64
	if err := query.
		Count(&total).Error; err != nil {
		return 0, fmt.Errorf("统计协议设备数失败: %w", err)
	}

	return int(total), nil
}

// recordIntegrationEvent 负责统一写入接入事件日志。
func (s *DeviceGatewayService) recordIntegrationEvent(
	ctx context.Context,
	event model.DeviceIntegrationEvent,
) error {
	if strings.TrimSpace(event.TenantCode) == "" {
		tenantCode, err := s.resolveTenantCode(ctx)
		if err != nil {
			return err
		}
		event.TenantCode = tenantCode
	}
	if err := s.db.WithContext(ctx).Create(&event).Error; err != nil {
		return fmt.Errorf("写入设备接入事件失败: %w", err)
	}
	return nil
}

// discoveryAdapters 仅选择当前网关配置的驱动，避免一次发现跨协议生成错误结果。
func (s *DeviceGatewayService) discoveryAdapters(driverType string) []integration.Adapter {
	adapter, ok := s.registry.GetByCode(strings.TrimSpace(driverType))
	if !ok {
		return nil
	}
	return []integration.Adapter{adapter}
}

// gatewayProtocolType 负责把驱动编码转换为接入事件使用的短协议编码。
func (s *DeviceGatewayService) gatewayProtocolType(driverType string) string {
	if adapter, ok := s.registry.GetByCode(strings.TrimSpace(driverType)); ok {
		return string(adapter.Meta().ProtocolType)
	}
	return string(integration.ProtocolVendorCustom)
}

// lookupAdapter 负责优先按协议类型、再按网关主驱动查找适配器。
func (s *DeviceGatewayService) lookupAdapter(protocolType string, driverType string) (integration.Adapter, bool) {
	if strings.TrimSpace(driverType) == "home-assistant" {
		return s.registry.GetByCode("home-assistant")
	}
	if adapter, ok := s.registry.GetByProtocol(integration.ProtocolType(strings.TrimSpace(protocolType))); ok {
		return adapter, true
	}
	if adapter, ok := s.registry.GetByCode(strings.TrimSpace(driverType)); ok {
		return adapter, true
	}
	return nil, false
}

func normalizeGatewayStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "active", "inactive", "maintenance":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return "active"
	}
}

func normalizeGatewayPort(port int) int {
	if port <= 0 {
		return 1883
	}
	return port
}

// validateDeviceGatewayInput 负责在服务边界校验网关必填字段和端口范围。
func validateDeviceGatewayInput(input DeviceGatewayInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("网关名称不能为空")
	}
	if strings.TrimSpace(input.Host) == "" {
		return fmt.Errorf("网关地址不能为空")
	}
	if input.Port < 0 || input.Port > 65535 {
		return fmt.Errorf("网关端口必须在 1 到 65535 之间")
	}
	return nil
}

func normalizeGatewayDriverType(driverType string) string {
	normalized := strings.TrimSpace(driverType)
	if normalized == "" {
		return "mqtt-core"
	}
	return normalized
}

func normalizeGatewayCode(gatewayCode string) string {
	normalized := strings.ToLower(strings.TrimSpace(gatewayCode))
	if normalized == "" || len(normalized) > 64 {
		return ""
	}
	for _, character := range normalized {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') || character == '-' {
			continue
		}
		return ""
	}
	return normalized
}

func normalizeGatewayConfigJSON(configJSON string) (string, error) {
	content := strings.TrimSpace(configJSON)
	if content == "" {
		return "{}", nil
	}

	var config map[string]any
	if err := json.Unmarshal([]byte(content), &config); err != nil {
		return "", fmt.Errorf("网关扩展配置必须是合法 JSON: %w", err)
	}
	if containsGatewaySecret(config) {
		return "", fmt.Errorf("网关扩展配置禁止保存 Token、密码、密钥或 Authorization 等敏感凭据")
	}

	normalized, err := json.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("规范化网关扩展配置失败: %w", err)
	}
	return string(normalized), nil
}

func containsGatewaySecret(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		for key, nested := range typed {
			normalizedKey := strings.ToLower(strings.TrimSpace(key))
			for _, forbidden := range []string{"token", "password", "secret", "api_key", "apikey", "authorization"} {
				if strings.Contains(normalizedKey, forbidden) {
					return true
				}
			}
			if containsGatewaySecret(nested) {
				return true
			}
		}
	case []any:
		for _, nested := range typed {
			if containsGatewaySecret(nested) {
				return true
			}
		}
	}
	return false
}

func toGatewayConfig(gateway model.DeviceGateway) integration.GatewayConfig {
	return integration.GatewayConfig{
		TenantCode:  gateway.TenantCode,
		GatewayCode: gateway.GatewayCode,
		Name:        gateway.Name,
		Status:      gateway.Status,
		Host:        gateway.Host,
		Port:        gateway.Port,
		DriverType:  gateway.DriverType,
		ConfigJSON:  gateway.ConfigJSON,
	}
}

// resolveTenantCode 负责解析当前设备网关请求应使用的工作空间。
func (s *DeviceGatewayService) resolveTenantCode(ctx context.Context) (string, error) {
	return resolveScopedTenantCode(ctx, s.db, s.redis, "")
}

// resolveDeviceScope 负责让网关页只读统计继承当前账号设备访问策略。
func (s *DeviceGatewayService) resolveDeviceScope(ctx context.Context, tenantCode string) (*DeviceAccessScope, error) {
	if s.devices == nil {
		return &DeviceAccessScope{Restricted: false}, nil
	}
	return s.devices.resolveDeviceAccessScope(ctx, tenantCode, deviceAccessLevelView)
}

// ensureGatewayViewAccess 负责防止通过网关编码直接读取未授权设备所属网关。
func (s *DeviceGatewayService) ensureGatewayViewAccess(ctx context.Context, gateway *model.DeviceGateway) error {
	scope, err := s.resolveDeviceScope(ctx, gateway.TenantCode)
	if err != nil {
		return err
	}
	if !scope.Restricted {
		return nil
	}
	if len(scope.DeviceIDs) == 0 {
		return newAccessError("当前账号无权查看该设备接入网关")
	}

	var count int64
	if err := s.db.WithContext(ctx).
		Model(&model.Device{}).
		Where("tenant_code = ? AND gateway_code = ? AND id IN ?", gateway.TenantCode, gateway.GatewayCode, scope.DeviceIDs).
		Count(&count).Error; err != nil {
		return fmt.Errorf("校验设备接入网关访问范围失败: %w", err)
	}
	if count == 0 {
		return newAccessError("当前账号无权查看该设备接入网关")
	}
	return nil
}

func buildDeviceBinding(device model.Device) integration.DeviceBinding {
	return integration.DeviceBinding{
		DeviceID:         device.ID,
		Name:             device.Name,
		ProductKey:       device.ProductKey,
		ExternalDeviceID: device.ExternalDeviceID,
		Category:         device.Category,
		GroupName:        device.GroupName,
		ProtocolType:     integration.ProtocolType(device.ProtocolType),
		SourceType:       device.SourceType,
		CurrentStatus:    device.Status,
		ModelCode:        device.ModelCode,
	}
}

func capabilitiesToStrings(capabilities []integration.Capability) []string {
	result := make([]string, 0, len(capabilities))
	for _, capability := range capabilities {
		result = append(result, string(capability))
	}
	return result
}

func marshalCapabilities(capabilities []integration.Capability) string {
	return strings.Join(capabilitiesToStrings(capabilities), ",")
}

func splitCapabilities(content string) []string {
	items := strings.Split(content, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		normalized := strings.TrimSpace(item)
		if normalized == "" {
			continue
		}
		result = append(result, normalized)
	}
	return result
}

func marshalPayloadJSON(payload map[string]any) (string, error) {
	if len(payload) == 0 {
		return "{}", nil
	}
	content, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化遥测载荷失败: %w", err)
	}
	return string(content), nil
}
