package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/integration"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DeviceGatewayService 负责设备接入网关、协议驱动与接入事件的查询和配置保存。
type DeviceGatewayService struct {
	db       *gorm.DB
	redis    *redis.Client
	registry *integration.Registry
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
	Name        string `json:"name"`
	Status      string `json:"status"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	DriverType  string `json:"driver_type"`
	Description string `json:"description"`
	ConfigJSON  string `json:"config_json"`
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
	Version              string   `json:"version"`
	DefaultPort          int      `json:"default_port"`
	Capabilities         []string `json:"capabilities"`
	ConnectedDeviceCount int      `json:"connected_device_count"`
	LastHeartbeatAt      string   `json:"last_heartbeat_at"`
	LastError            string   `json:"last_error"`
	Description          string   `json:"description"`
}

// DeviceIntegrationEventItem 描述设备接入事件列表展示项。
type DeviceIntegrationEventItem struct {
	ID               uint   `json:"id"`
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
	GatewayCode        string `json:"gateway_code"`
	UpdatedDeviceCount int    `json:"updated_device_count"`
	TelemetryCount     int    `json:"telemetry_count"`
	LastSyncedAt       string `json:"last_synced_at"`
	Status             string `json:"status"`
}

// GetOverview 负责返回设备接入网关和驱动注册状态的总览信息。
func (s *DeviceGatewayService) GetOverview(ctx context.Context) (*DeviceGatewayOverview, error) {
	gateway, err := s.getPrimaryGateway(ctx)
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

	gateway.Name = strings.TrimSpace(input.Name)
	gateway.Status = normalizeGatewayStatus(input.Status)
	gateway.Host = strings.TrimSpace(input.Host)
	gateway.Port = normalizeGatewayPort(input.Port)
	gateway.DriverType = normalizeGatewayDriverType(input.DriverType)
	gateway.Description = strings.TrimSpace(input.Description)
	gateway.ConfigJSON = normalizeGatewayConfigJSON(input.ConfigJSON)
	gateway.LastHeartbeatAt = time.Now()

	if adapter, ok := s.registry.GetByCode(gateway.DriverType); ok {
		gateway.DriverVersion = adapter.Meta().Version
		gateway.Capabilities = marshalCapabilities(adapter.Meta().Capabilities)
	} else {
		gateway.DriverVersion = ""
		gateway.Capabilities = ""
	}

	if err := s.db.WithContext(ctx).Save(gateway).Error; err != nil {
		return nil, fmt.Errorf("保存设备接入网关失败: %w", err)
	}

	if err := s.recordIntegrationEvent(ctx, model.DeviceIntegrationEvent{
		GatewayCode:  gateway.GatewayCode,
		DriverCode:   gateway.DriverType,
		ProtocolType: strings.TrimSpace(gateway.ProtocolSummary),
		EventType:    "config_update",
		Status:       "success",
		Message:      "更新设备接入网关配置",
		Detail:       fmt.Sprintf("网关状态=%s 地址=%s:%d", gateway.Status, gateway.Host, gateway.Port),
	}); err != nil {
		return nil, err
	}

	return s.GetOverview(ctx)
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
	for _, adapter := range s.registry.List() {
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
			Version:              meta.Version,
			DefaultPort:          meta.DefaultPort,
			Capabilities:         capabilitiesToStrings(meta.Capabilities),
			ConnectedDeviceCount: connectedCount,
			LastHeartbeatAt:      health.LastHeartbeatAt.Format(timeLayoutRFC3339),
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

	var events []model.DeviceIntegrationEvent
	if err := s.db.WithContext(ctx).
		Where("gateway_code = ?", gateway.GatewayCode).
		Order("id desc").
		Limit(limit).
		Find(&events).Error; err != nil {
		return nil, fmt.Errorf("查询设备接入事件失败: %w", err)
	}

	items := make([]DeviceIntegrationEventItem, 0, len(events))
	for _, event := range events {
		items = append(items, DeviceIntegrationEventItem{
			ID:               event.ID,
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

// DiscoverGateway 负责基于当前已注册驱动执行一次演示设备发现。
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

	for _, adapter := range s.registry.List() {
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
			continue
		}

		for _, discovered := range devices {
			discoveredCount++

			var existing model.Device
			findErr := s.db.WithContext(ctx).
				Where("product_key = ?", discovered.ProductKey).
				First(&existing).Error
			if findErr != nil && findErr != gorm.ErrRecordNotFound {
				return nil, fmt.Errorf("查询已发现设备失败: %w", findErr)
			}

			device := model.Device{
				Name:             discovered.Name,
				ProductKey:       discovered.ProductKey,
				Category:         discovered.Category,
				TenantCode:       currentTenantCode,
				GroupName:        discovered.GroupName,
				Tags:             strings.Join(discovered.Tags, ","),
				Status:           normalizeDeviceStatus(discovered.Status),
				GatewayCode:      gateway.GatewayCode,
				ProtocolType:     string(discovered.ProtocolType),
				SourceType:       discovered.SourceType,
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
				existing.GroupName = device.GroupName
				existing.Tags = device.Tags
				existing.Status = device.Status
				existing.GatewayCode = device.GatewayCode
				existing.ProtocolType = device.ProtocolType
				existing.SourceType = device.SourceType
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
	if err := s.db.WithContext(ctx).
		Where("gateway_code = ?", gateway.GatewayCode).
		Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("查询网关设备失败: %w", err)
	}

	now := time.Now()
	updatedCount := 0
	telemetryCount := 0

	for _, device := range devices {
		adapter, ok := s.lookupAdapter(device.ProtocolType, gateway.DriverType)
		if !ok {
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
					MetricType:   telemetry.MetricCode,
					NumericValue: telemetry.Value,
					StringValue:  telemetry.MetricLabel,
					Unit:         telemetry.Unit,
					PayloadJSON:  payloadJSON,
					ReportedAt:   telemetry.ReportedAt,
				}

				if err := s.db.WithContext(ctx).Create(&point).Error; err != nil {
					return nil, fmt.Errorf("写入遥测数据失败: %w", err)
				}
				telemetryCount++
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

	gateway.LastHeartbeatAt = now
	gateway.LastError = ""
	if err := s.db.WithContext(ctx).Save(gateway).Error; err != nil {
		return nil, fmt.Errorf("更新网关同步时间失败: %w", err)
	}

	return &DeviceGatewaySyncResult{
		GatewayCode:        gateway.GatewayCode,
		UpdatedDeviceCount: updatedCount,
		TelemetryCount:     telemetryCount,
		LastSyncedAt:       now.Format(timeLayoutRFC3339),
		Status:             "success",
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

// getPrimaryGateway 负责返回默认演示网关。
func (s *DeviceGatewayService) getPrimaryGateway(ctx context.Context) (*model.DeviceGateway, error) {
	currentTenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	var gateway model.DeviceGateway
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", currentTenantCode).
		Order("id asc").
		First(&gateway).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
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

	return DeviceGatewayItem{
		ID:                gateway.ID,
		TenantCode:        gateway.TenantCode,
		Name:              gateway.Name,
		GatewayCode:       gateway.GatewayCode,
		Status:            gateway.Status,
		Host:              gateway.Host,
		Port:              gateway.Port,
		ProtocolSummary:   gateway.ProtocolSummary,
		DriverType:        gateway.DriverType,
		DriverVersion:     gateway.DriverVersion,
		Capabilities:      splitCapabilities(gateway.Capabilities),
		LastError:         gateway.LastError,
		ConfigJSON:        gateway.ConfigJSON,
		Description:       gateway.Description,
		LastHeartbeatAt:   gateway.LastHeartbeatAt.Format(timeLayoutRFC3339),
		OnlineDeviceCount: onlineDeviceCount,
		TotalDeviceCount:  totalDeviceCount,
	}, nil
}

// countGatewayDevices 负责统计指定网关管理下的设备数量与在线数量。
func (s *DeviceGatewayService) countGatewayDevices(
	ctx context.Context,
	tenantCode string,
	gatewayCode string,
) (int, int, error) {
	dbQuery := s.db.WithContext(ctx).Model(&model.Device{})
	if tenantCode = normalizeTenantCode(tenantCode); tenantCode != "" {
		dbQuery = dbQuery.Where("tenant_code = ?", tenantCode)
	}
	if strings.TrimSpace(gatewayCode) != "" {
		dbQuery = dbQuery.Where("gateway_code = ?", gatewayCode)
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

	var total int64
	if err := s.db.WithContext(ctx).
		Model(&model.Device{}).
		Where("tenant_code = ? AND gateway_code = ? AND protocol_type = ?", currentTenantCode, gatewayCode, protocolType).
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
	if err := s.db.WithContext(ctx).Create(&event).Error; err != nil {
		return fmt.Errorf("写入设备接入事件失败: %w", err)
	}
	return nil
}

// lookupAdapter 负责优先按协议类型、再按网关主驱动查找适配器。
func (s *DeviceGatewayService) lookupAdapter(protocolType string, driverType string) (integration.Adapter, bool) {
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

func normalizeGatewayDriverType(driverType string) string {
	normalized := strings.TrimSpace(driverType)
	if normalized == "" {
		return "mqtt-core"
	}
	return normalized
}

func normalizeGatewayConfigJSON(configJSON string) string {
	content := strings.TrimSpace(configJSON)
	if content == "" {
		return "{}"
	}
	return content
}

func toGatewayConfig(gateway model.DeviceGateway) integration.GatewayConfig {
	return integration.GatewayConfig{
		GatewayCode: gateway.GatewayCode,
		Name:        gateway.Name,
		Status:      gateway.Status,
		Host:        gateway.Host,
		Port:        gateway.Port,
		ConfigJSON:  gateway.ConfigJSON,
	}
}

// resolveTenantCode 负责解析当前设备网关请求应使用的工作空间。
func (s *DeviceGatewayService) resolveTenantCode(ctx context.Context) (string, error) {
	return resolveScopedTenantCode(ctx, s.db, s.redis, "")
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
