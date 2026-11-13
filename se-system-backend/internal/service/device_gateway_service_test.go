package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/integration"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestDeviceGatewayUpdateGatewayWritesIntegrationEvent(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	gateway := seedDeviceGatewayTestTenant(t, db)
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	_, err := service.UpdateGateway(ctx, gateway.ID, DeviceGatewayInput{
		Name:        "样板间A统一接入网关",
		Status:      "active",
		Host:        "10.10.0.16",
		Port:        1883,
		DriverType:  "mqtt-core",
		Description: "保存配置写入事件测试",
	})
	if err != nil {
		t.Fatalf("UpdateGateway(%d) error = %v, want nil", gateway.ID, err)
	}

	var event model.DeviceIntegrationEvent
	if err := db.Where("gateway_code = ? AND event_type = ?", gateway.GatewayCode, "config_update").
		First(&event).Error; err != nil {
		t.Fatalf("First(DeviceIntegrationEvent) error = %v, want nil", err)
	}
	if event.Status != "success" {
		t.Errorf("DeviceIntegrationEvent.Status = %q, want %q", event.Status, "success")
	}
}

func TestDeviceGatewayUpdateGatewayRejectsSecretInConfigJSON(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	gateway := seedDeviceGatewayTestTenant(t, db)
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	_, err := service.UpdateGateway(ctx, gateway.ID, DeviceGatewayInput{
		Name:       "样板间A统一接入网关",
		Status:     "active",
		Host:       "192.168.1.190",
		Port:       8123,
		DriverType: "home-assistant",
		ConfigJSON: `{"include_entities":["light.training"],"token":"sensitive"}`,
	})
	if err == nil {
		t.Fatal("UpdateGateway(secret config) error = nil, want rejection")
	}
}

func TestDeviceGatewayCreateAndListHomeAssistantGateway(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	seedDeviceGatewayTestTenant(t, db)
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	overview, err := service.CreateGateway(ctx, DeviceGatewayInput{
		GatewayCode: "ha-training-room-a",
		Name:        "HA 实训网关",
		Status:      "active",
		Host:        "192.168.1.190",
		Port:        8123,
		DriverType:  "home-assistant",
		ConfigJSON:  `{"include_entities":["light.training"]}`,
	})
	if err != nil {
		t.Fatalf("CreateGateway() error = %v, want nil", err)
	}
	if overview.Gateway.GatewayCode != "ha-training-room-a" {
		t.Errorf("CreateGateway().GatewayCode = %q, want %q", overview.Gateway.GatewayCode, "ha-training-room-a")
	}
	if len(overview.Protocols) != 1 {
		t.Fatalf("CreateGateway().Protocols count = %d, want 1", len(overview.Protocols))
	}
	if !overview.Protocols[0].Configured {
		t.Error("CreateGateway().Protocols[0].Configured = false, want true")
	}
	if overview.Protocols[0].Code != "home-assistant" {
		t.Errorf("CreateGateway().Protocols[0].Code = %q, want %q", overview.Protocols[0].Code, "home-assistant")
	}

	gateways, err := service.ListGateways(ctx)
	if err != nil {
		t.Fatalf("ListGateways() error = %v, want nil", err)
	}
	if len(gateways) != 2 {
		t.Fatalf("ListGateways() count = %d, want 2", len(gateways))
	}
}

func TestDeviceGatewayReadViewsHonorDeviceAccessScope(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	seedDeviceGatewayTestTenant(t, db)
	haGateway := model.DeviceGateway{
		TenantCode: "sample-room-a", Name: "HA 实训网关", GatewayCode: "ha-training-room-a",
		Status: "active", Host: "192.168.1.190", Port: 8123, DriverType: "home-assistant",
	}
	if err := db.Create(&haGateway).Error; err != nil {
		t.Fatalf("写入 Home Assistant 网关失败: %v", err)
	}
	devices := []model.Device{
		{Name: "平台样例灯", ProductKey: "gateway-scope-sample", Category: "light", TenantCode: "sample-room-a", GatewayCode: "gateway-room-a-main", Status: "online"},
		{Name: "真实筒灯", ProductKey: "gateway-scope-real", Category: "light", TenantCode: "sample-room-a", GatewayCode: haGateway.GatewayCode, SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal, ProtocolType: "home_assistant", ExternalDeviceID: "light.training", Status: "online"},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("写入网关范围设备失败: %v", err)
	}
	role := model.Role{TenantCode: "sample-room-a", Code: "developer", Name: "开发者", PermissionCodes: "device.view"}
	if err := db.Create(&role).Error; err != nil {
		t.Fatalf("写入网关范围角色失败: %v", err)
	}
	user := model.User{Username: "gateway-scope-user", DisplayName: "网关范围用户", PasswordHash: "hash", RoleCode: role.Code, TenantCode: "sample-room-a", Status: "active"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("写入网关范围用户失败: %v", err)
	}
	if err := db.Create(&model.DeviceAccessPolicy{
		TenantCode: "sample-room-a", TenantName: "样板间A工作空间", TargetType: "user", TargetID: user.ID,
		TargetCode: user.Username, TargetName: user.DisplayName, AccessLevel: "view",
		DeviceIDs: fmt.Sprint(devices[0].ID), DeviceNames: devices[0].Name,
	}).Error; err != nil {
		t.Fatalf("写入网关范围策略失败: %v", err)
	}
	events := []model.DeviceIntegrationEvent{
		{TenantCode: "sample-room-a", GatewayCode: "gateway-room-a-main", DriverCode: "mqtt-core", ProtocolType: "mqtt", EventType: "sync", Status: "success", DeviceID: &devices[0].ID, DeviceProductKey: devices[0].ProductKey, Message: "样例设备同步"},
		{TenantCode: "sample-room-a", GatewayCode: haGateway.GatewayCode, DriverCode: "home-assistant", ProtocolType: "home_assistant", EventType: "sync", Status: "success", DeviceID: &devices[1].ID, DeviceProductKey: devices[1].ProductKey, Message: "真实设备同步"},
	}
	if err := db.Create(&events).Error; err != nil {
		t.Fatalf("写入网关范围事件失败: %v", err)
	}

	deviceService := NewDeviceService(db, nil, nil)
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())
	service.SetDeviceService(deviceService)
	userContext := auth.WithClaims(context.Background(), &auth.Claims{UserID: user.ID, Username: user.Username, RoleCode: user.RoleCode})

	gateways, err := service.ListGateways(userContext)
	if err != nil {
		t.Fatalf("ListGateways(restricted) error = %v, want nil", err)
	}
	if len(gateways) != 1 || gateways[0].GatewayCode != "gateway-room-a-main" || gateways[0].TotalDeviceCount != 1 {
		t.Fatalf("ListGateways(restricted) = %+v, want sample gateway only", gateways)
	}
	if _, err := service.GetOverviewByCode(userContext, haGateway.GatewayCode); !IsAccessError(err) {
		t.Fatalf("GetOverviewByCode(ungranted gateway) error = %T %[1]v, want AccessError", err)
	}
	visibleEvents, err := service.ListEvents(userContext, "gateway-room-a-main", 20)
	if err != nil {
		t.Fatalf("ListEvents(restricted) error = %v, want nil", err)
	}
	if len(visibleEvents) != 1 || visibleEvents[0].DeviceProductKey != devices[0].ProductKey {
		t.Fatalf("ListEvents(restricted) = %+v, want granted device event only", visibleEvents)
	}
}

func TestDeviceGatewayCreateValidatesRequiredFieldsAndDuplicateCode(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	seedDeviceGatewayTestTenant(t, db)
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	for _, testCase := range []struct {
		name  string
		input DeviceGatewayInput
		want  string
	}{
		{name: "空名称", input: DeviceGatewayInput{GatewayCode: "ha-empty-name", Host: "192.168.1.190"}, want: "网关名称不能为空"},
		{name: "空地址", input: DeviceGatewayInput{GatewayCode: "ha-empty-host", Name: "HA 网关"}, want: "网关地址不能为空"},
		{name: "端口越界", input: DeviceGatewayInput{GatewayCode: "ha-invalid-port", Name: "HA 网关", Host: "192.168.1.190", Port: 70000}, want: "网关端口必须在 1 到 65535 之间"},
		{name: "编码重复", input: DeviceGatewayInput{GatewayCode: "gateway-room-a-main", Name: "重复网关", Host: "192.168.1.190"}, want: "已存在编码"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := service.CreateGateway(ctx, testCase.input)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("CreateGateway() error = %v, want contain %q", err, testCase.want)
			}
		})
	}
}

func TestDeviceGatewayHomeAssistantDiscoveryOnlyCreatesFilteredEntities(t *testing.T) {
	haServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		if request.Method == http.MethodGet && request.URL.Path == "/api/states" {
			_ = json.NewEncoder(writer).Encode([]map[string]any{
				{
					"entity_id":    "light.training_downlight",
					"state":        "off",
					"attributes":   map[string]any{"friendly_name": "实训筒灯", "brightness": 128},
					"last_updated": time.Now().Format(time.RFC3339Nano),
				},
				{
					"entity_id":    "sensor.unselected_temperature",
					"state":        "24.5",
					"attributes":   map[string]any{"friendly_name": "未选择温度"},
					"last_updated": time.Now().Format(time.RFC3339Nano),
				},
			})
			return
		}
		http.NotFound(writer, request)
	}))
	t.Cleanup(haServer.Close)

	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	seedDeviceGatewayTestTenant(t, db)
	gateway := model.DeviceGateway{
		TenantCode:  "sample-room-a",
		Name:        "HA 实训网关",
		GatewayCode: "ha-training-room-a",
		Status:      "active",
		Host:        haServer.URL,
		DriverType:  "home-assistant",
		ConfigJSON:  `{"include_entities":["light.training_downlight"]}`,
	}
	if err := db.Create(&gateway).Error; err != nil {
		t.Fatalf("Create(Home Assistant gateway) error = %v, want nil", err)
	}
	registry := integration.NewRegistry(integration.WithHomeAssistantConfig("test-token", time.Second, time.Second))
	service := NewDeviceGatewayService(db, nil, registry)

	result, err := service.DiscoverGateway(ctx, gateway.GatewayCode)
	if err != nil {
		t.Fatalf("DiscoverGateway(Home Assistant) error = %v, want nil", err)
	}
	if result.DiscoveredCount != 1 || result.CreatedCount != 1 {
		t.Fatalf("DiscoverGateway(Home Assistant) = %#v, want one created entity", result)
	}

	var devices []model.Device
	if err := db.Where("gateway_code = ?", gateway.GatewayCode).Find(&devices).Error; err != nil {
		t.Fatalf("Find(Home Assistant devices) error = %v, want nil", err)
	}
	if len(devices) != 1 || devices[0].ExternalDeviceID != "light.training_downlight" || devices[0].SourceType != "home-assistant" {
		t.Fatalf("Home Assistant devices = %#v, want only selected real entity", devices)
	}
}

func TestDeviceGatewayHomeAssistantDiscoveryReturnsConnectionFailure(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	seedDeviceGatewayTestTenant(t, db)
	gateway := model.DeviceGateway{
		TenantCode:  "sample-room-a",
		Name:        "HA 缺少令牌网关",
		GatewayCode: "ha-missing-token",
		Status:      "active",
		Host:        "http://192.168.1.190",
		Port:        8123,
		DriverType:  "home-assistant",
		ConfigJSON:  `{"include_entities":["light.training_downlight"]}`,
	}
	if err := db.Create(&gateway).Error; err != nil {
		t.Fatalf("Create(Home Assistant gateway) error = %v, want nil", err)
	}
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	_, err := service.DiscoverGateway(ctx, gateway.GatewayCode)
	if err == nil || !strings.Contains(err.Error(), "长期访问令牌未配置") {
		t.Fatalf("DiscoverGateway(missing token) error = %v, want token diagnosis", err)
	}
	if err := db.First(&gateway, gateway.ID).Error; err != nil {
		t.Fatalf("First(Home Assistant gateway) error = %v, want nil", err)
	}
	if !strings.Contains(gateway.LastError, "长期访问令牌") {
		t.Fatalf("DeviceGateway.LastError = %q, want token diagnosis", gateway.LastError)
	}
}

func TestDeviceGatewayHomeAssistantSyncReturnsFailureWhenAllDevicesFail(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	seedDeviceGatewayTestTenant(t, db)
	gateway := model.DeviceGateway{
		TenantCode:  "sample-room-a",
		Name:        "HA 缺少令牌网关",
		GatewayCode: "ha-sync-missing-token",
		Status:      "active",
		Host:        "http://192.168.1.190",
		Port:        8123,
		DriverType:  "home-assistant",
	}
	if err := db.Create(&gateway).Error; err != nil {
		t.Fatalf("Create(Home Assistant gateway) error = %v, want nil", err)
	}
	device := model.Device{
		TenantCode:       gateway.TenantCode,
		Name:             "实训筒灯",
		ProductKey:       "ha-sync-light",
		Category:         "light",
		Status:           "offline",
		GatewayCode:      gateway.GatewayCode,
		ProtocolType:     "home_assistant",
		SourceType:       "home-assistant",
		SourceKind:       model.DeviceSourceKindReal,
		ExternalDeviceID: "light.training_downlight",
	}
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(Home Assistant device) error = %v, want nil", err)
	}
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	_, err := service.SyncGateway(ctx, gateway.GatewayCode)
	if err == nil || !strings.Contains(err.Error(), "Home Assistant 网关不可用") {
		t.Fatalf("SyncGateway(unavailable gateway) error = %v, want gateway diagnosis", err)
	}
	if err := db.First(&gateway, gateway.ID).Error; err != nil {
		t.Fatalf("First(Home Assistant gateway) error = %v, want nil", err)
	}
	if !strings.Contains(gateway.LastError, "长期访问令牌") {
		t.Fatalf("DeviceGateway.LastError = %q, want token diagnosis", gateway.LastError)
	}
	var failedEventCount int64
	if err := db.Model(&model.DeviceIntegrationEvent{}).
		Where("tenant_code = ? AND gateway_code = ? AND event_type = ? AND status = ?", gateway.TenantCode, gateway.GatewayCode, "sync", "failed").
		Count(&failedEventCount).Error; err != nil {
		t.Fatalf("Count(failed sync event) error = %v, want nil", err)
	}
	if failedEventCount != 1 {
		t.Fatalf("failed sync event count = %d, want 1", failedEventCount)
	}
}

func TestDeviceGatewayHomeAssistantSyncStopsAfterFailedHealthCheck(t *testing.T) {
	stateRequestCount := 0
	haServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/api/" {
			http.Error(writer, "service unavailable", http.StatusServiceUnavailable)
			return
		}
		stateRequestCount++
		http.NotFound(writer, request)
	}))
	t.Cleanup(haServer.Close)

	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	seedDeviceGatewayTestTenant(t, db)
	gateway := model.DeviceGateway{
		TenantCode:  "sample-room-a",
		Name:        "HA 不可用网关",
		GatewayCode: "ha-sync-unavailable",
		Status:      "active",
		Host:        haServer.URL,
		DriverType:  "home-assistant",
	}
	if err := db.Create(&gateway).Error; err != nil {
		t.Fatalf("Create(Home Assistant gateway) error = %v, want nil", err)
	}
	devices := []model.Device{
		{
			TenantCode:       gateway.TenantCode,
			Name:             "实训筒灯",
			ProductKey:       "ha-sync-unavailable-light",
			Category:         "light",
			Status:           "offline",
			GatewayCode:      gateway.GatewayCode,
			ProtocolType:     "home_assistant",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "light.training_downlight",
		},
		{
			TenantCode:       gateway.TenantCode,
			Name:             "实训温度计",
			ProductKey:       "ha-sync-unavailable-sensor",
			Category:         "security",
			Status:           "offline",
			GatewayCode:      gateway.GatewayCode,
			ProtocolType:     "home_assistant",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "sensor.training_temperature",
		},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Home Assistant devices) error = %v, want nil", err)
	}
	registry := integration.NewRegistry(integration.WithHomeAssistantConfig("test-token", time.Second, time.Second))
	service := NewDeviceGatewayService(db, nil, registry)

	_, err := service.SyncGateway(ctx, gateway.GatewayCode)
	if err == nil || !strings.Contains(err.Error(), "Home Assistant 网关不可用") {
		t.Fatalf("SyncGateway(unavailable gateway) error = %v, want health diagnosis", err)
	}
	if stateRequestCount != 0 {
		t.Fatalf("Home Assistant state request count = %d, want 0 after failed health check", stateRequestCount)
	}
	if err := db.First(&gateway, gateway.ID).Error; err != nil {
		t.Fatalf("First(Home Assistant gateway) error = %v, want nil", err)
	}
	if !strings.Contains(gateway.LastError, "HTTP 503") {
		t.Fatalf("DeviceGateway.LastError = %q, want HTTP 503 diagnosis", gateway.LastError)
	}
}

func TestDeviceGatewayListOverviewAndEventsAreTenantScoped(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	gatewayA := seedDeviceGatewayTestTenant(t, db)
	tenantB := model.Tenant{TenantCode: "sample-room-b", Name: "样板间B", WorkspaceName: "样板间B工作空间", Status: "active"}
	if err := db.Create(&tenantB).Error; err != nil {
		t.Fatalf("Create(Tenant B) error = %v, want nil", err)
	}
	users := []model.User{
		{Username: "admin-a", DisplayName: "管理员A", PasswordHash: "not-used", RoleCode: "admin", TenantCode: "sample-room-a", Status: "active"},
		{Username: "admin-b", DisplayName: "管理员B", PasswordHash: "not-used", RoleCode: "admin", TenantCode: "sample-room-b", Status: "active"},
	}
	if err := db.Create(&users).Error; err != nil {
		t.Fatalf("Create(Users) error = %v, want nil", err)
	}
	ctxA := auth.WithClaims(context.Background(), &auth.Claims{UserID: users[0].ID, Username: users[0].Username, RoleCode: "admin"})
	ctxB := auth.WithClaims(context.Background(), &auth.Claims{UserID: users[1].ID, Username: users[1].Username, RoleCode: "admin"})
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	overviewB, err := service.CreateGateway(ctxB, DeviceGatewayInput{
		GatewayCode: gatewayA.GatewayCode,
		Name:        "样板间B同编码网关",
		Host:        "10.20.0.15",
		Port:        1883,
		DriverType:  "mqtt-core",
	})
	if err != nil {
		t.Fatalf("CreateGateway(Tenant B) error = %v, want nil", err)
	}
	if overviewB.Gateway.TenantCode != tenantB.TenantCode {
		t.Fatalf("CreateGateway(Tenant B).TenantCode = %q, want %q", overviewB.Gateway.TenantCode, tenantB.TenantCode)
	}

	gatewaysA, err := service.ListGateways(ctxA)
	if err != nil || len(gatewaysA) != 1 || gatewaysA[0].TenantCode != "sample-room-a" {
		t.Fatalf("ListGateways(Tenant A) = %#v, %v, want only tenant A", gatewaysA, err)
	}
	gatewaysB, err := service.ListGateways(ctxB)
	if err != nil || len(gatewaysB) != 1 || gatewaysB[0].TenantCode != "sample-room-b" {
		t.Fatalf("ListGateways(Tenant B) = %#v, %v, want only tenant B", gatewaysB, err)
	}

	eventsA, err := service.ListEvents(ctxA, gatewayA.GatewayCode, 20)
	if err != nil {
		t.Fatalf("ListEvents(Tenant A) error = %v, want nil", err)
	}
	if len(eventsA) != 0 {
		t.Fatalf("ListEvents(Tenant A) leaked events = %#v, want none", eventsA)
	}
	eventsB, err := service.ListEvents(ctxB, gatewayA.GatewayCode, 20)
	if err != nil || len(eventsB) != 1 || eventsB[0].TenantCode != tenantB.TenantCode {
		t.Fatalf("ListEvents(Tenant B) = %#v, %v, want one tenant B event", eventsB, err)
	}
}

func TestDeviceGatewayReservedDriverRejectsDiscoveryAndSyncWithoutFakeData(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	gateway := seedDeviceGatewayTestTenant(t, db)
	service := NewDeviceGatewayService(db, nil, integration.NewRegistry())

	_, err := service.DiscoverGateway(ctx, gateway.GatewayCode)
	if err == nil || !strings.Contains(err.Error(), "未接入现场执行器") {
		t.Fatalf("DiscoverGateway(%q) error = %v, want field driver diagnosis", gateway.GatewayCode, err)
	}

	var deviceCount int64
	if err := db.Model(&model.Device{}).Count(&deviceCount).Error; err != nil {
		t.Fatalf("Count(Device) error = %v, want nil", err)
	}
	if deviceCount != 0 {
		t.Fatalf("Device count after reserved discovery = %d, want 0", deviceCount)
	}

	_, err = service.SyncGateway(ctx, gateway.GatewayCode)
	if err == nil || !strings.Contains(err.Error(), "未接入现场执行器") {
		t.Fatalf("SyncGateway(%q) error = %v, want field driver diagnosis", gateway.GatewayCode, err)
	}

	var telemetryCount int64
	if err := db.Model(&model.TelemetryPoint{}).Count(&telemetryCount).Error; err != nil {
		t.Fatalf("Count(TelemetryPoint) error = %v, want nil", err)
	}
	if telemetryCount != 0 {
		t.Errorf("TelemetryPoint count after reserved sync = %d, want 0", telemetryCount)
	}

	var failedEventCount int64
	if err := db.Model(&model.DeviceIntegrationEvent{}).
		Where("gateway_code = ? AND status = ?", gateway.GatewayCode, "failed").
		Count(&failedEventCount).Error; err != nil {
		t.Fatalf("Count(failed DeviceIntegrationEvent) error = %v, want nil", err)
	}
	if failedEventCount != 2 {
		t.Errorf("failed DeviceIntegrationEvent count = %d, want 2", failedEventCount)
	}
}

func TestDeviceModelBoundDeviceCountUsesModelCode(t *testing.T) {
	db := setupDeviceGatewayTestDB(t)
	ctx := context.Background()
	seedDeviceGatewayTestTenant(t, db)
	service := NewDeviceModelService(db, nil)

	definition := model.DeviceModelDefinition{
		TenantCode:    "sample-room-a",
		Name:          "智能照明模型",
		ModelCode:     "model-light-basic",
		Category:      "light",
		PropertyCodes: `["power"]`,
		FunctionCodes: `["turn_on"]`,
		EventCodes:    `["fault"]`,
		Description:   "模型绑定统计测试",
	}
	if err := db.Create(&definition).Error; err != nil {
		t.Fatalf("Create(DeviceModelDefinition) error = %v, want nil", err)
	}
	devices := []model.Device{
		{
			Name:       "绑定模型设备",
			ProductKey: "bound-light-001",
			Category:   "light",
			ModelCode:  "model-light-basic",
			TenantCode: "sample-room-a",
			Status:     "online",
		},
		{
			Name:       "同分类未绑定设备",
			ProductKey: "unbound-light-001",
			Category:   "light",
			ModelCode:  "model-other",
			TenantCode: "sample-room-a",
			Status:     "online",
		},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	result, err := service.ListDeviceModels(ctx, DeviceModelListQuery{
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("ListDeviceModels() error = %v, want nil", err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("ListDeviceModels() item count = %d, want 1", len(result.Items))
	}
	if result.Items[0].BoundDeviceCount != 1 {
		t.Errorf("BoundDeviceCount = %d, want 1", result.Items[0].BoundDeviceCount)
	}
}

func setupDeviceGatewayTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", url.QueryEscape(t.Name()))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("gorm.Open(sqlite) error = %v, want nil", err)
	}

	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.User{},
		&model.Role{},
		&model.Device{},
		&model.DeviceAccessPolicy{},
		&model.DeviceGateway{},
		&model.DeviceIntegrationEvent{},
		&model.DeviceModelDefinition{},
		&model.TelemetryPoint{},
	); err != nil {
		t.Fatalf("AutoMigrate(Device gateway models) error = %v, want nil", err)
	}

	return db
}

func seedDeviceGatewayTestTenant(t *testing.T, db *gorm.DB) model.DeviceGateway {
	t.Helper()

	tenant := model.Tenant{
		TenantCode:    "sample-room-a",
		Name:          "样板间A",
		WorkspaceName: "样板间A工作空间",
		Status:        "active",
		IsCurrent:     true,
	}
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatalf("Create(Tenant) error = %v, want nil", err)
	}

	gateway := model.DeviceGateway{
		TenantCode:      tenant.TenantCode,
		Name:            "样板间A统一接入网关",
		GatewayCode:     "gateway-room-a-main",
		Status:          "active",
		Host:            "10.10.0.15",
		Port:            1883,
		ProtocolSummary: "Zigbee / WiFi / BLE蓝牙协议 / MQTT",
		DriverType:      "mqtt-core",
	}
	if err := db.Create(&gateway).Error; err != nil {
		t.Fatalf("Create(DeviceGateway) error = %v, want nil", err)
	}

	return gateway
}
