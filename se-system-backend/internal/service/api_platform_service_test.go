package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupAPIPlatformTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupAPIPlatformTestDB() 打开数据库失败: %v", err)
	}

	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.Role{},
		&model.User{},
		&model.BaaSCollection{},
		&model.BaaSRecord{},
		&model.Device{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
	); err != nil {
		t.Fatalf("setupAPIPlatformTestDB() 执行迁移失败: %v", err)
	}

	if err := db.Create(&model.Tenant{
		TenantCode:    "sample-room-a",
		Name:          "样板间A",
		WorkspaceName: "样板间A工作空间",
		Status:        "active",
		OwnerName:     "系统管理员",
		IsCurrent:     true,
	}).Error; err != nil {
		t.Fatalf("setupAPIPlatformTestDB() 写入当前工作空间失败: %v", err)
	}

	if err := db.Create(&model.User{
		Username:     "api-admin",
		DisplayName:  "API 管理员",
		Email:        "api-admin@example.test",
		PasswordHash: "hashed-password",
		RoleCode:     "admin",
		TenantCode:   "sample-room-a",
		Status:       "active",
	}).Error; err != nil {
		t.Fatalf("setupAPIPlatformTestDB() 写入用户失败: %v", err)
	}
	if err := db.Create(&model.Role{
		TenantCode:      "sample-room-a",
		Code:            "admin",
		Name:            "管理员",
		PermissionCodes: "developer.resource.view",
	}).Error; err != nil {
		t.Fatalf("setupAPIPlatformTestDB() 写入角色失败: %v", err)
	}

	return db
}

func TestAPIPlatformDebuggerEnforcesTargetPermission(t *testing.T) {
	db := setupAPIPlatformTestDB(t)
	service := newAPIPlatformTestService(db)
	var user model.User
	if err := db.Where("username = ?", "api-admin").First(&user).Error; err != nil {
		t.Fatalf("First(api-admin) error = %v, want nil", err)
	}
	ctx := auth.WithClaims(context.Background(), &auth.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RoleCode: user.RoleCode,
		TokenUse: "access",
	})
	catalog := service.ListRESTEndpoints(ctx)
	for _, item := range catalog.Items {
		if item.ID == "users-list" && item.CanExecute {
			t.Fatalf("ListRESTEndpoints(users-list without user.manage).CanExecute = true, want false")
		}
		if item.ID == "devices-list" && item.CanExecute {
			t.Fatalf("ListRESTEndpoints(devices-list without device.view).CanExecute = true, want false")
		}
	}

	if _, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{EntryID: "users-list", Method: "GET"}); !IsAccessError(err) {
		t.Fatalf("ExecuteDebugger(users-list without user.manage) error = %T %[1]v, want AccessError", err)
	}
	if err := db.Model(&model.Role{}).
		Where("tenant_code = ? AND code = ?", defaultTenantCode, "admin").
		Update("permission_codes", "developer.resource.view,user.manage").Error; err != nil {
		t.Fatalf("Update(admin permissions) error = %v, want nil", err)
	}
	result, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{EntryID: "users-list", Method: "GET"})
	if err != nil {
		t.Fatalf("ExecuteDebugger(users-list with user.manage) error = %v, want nil", err)
	}
	if !result.Success || result.StatusCode != httpStatusOK {
		t.Errorf("ExecuteDebugger(users-list with user.manage) success/status = %v/%d, want true/200", result.Success, result.StatusCode)
	}
	catalog = service.ListRESTEndpoints(ctx)
	for _, item := range catalog.Items {
		if item.ID == "users-list" && !item.CanExecute {
			t.Fatalf("ListRESTEndpoints(users-list with user.manage).CanExecute = false, want true")
		}
	}
}

func newAPIPlatformTestService(db *gorm.DB) *APIPlatformService {
	return newAPIPlatformTestServiceWithDeviceService(db, NewDeviceService(db, nil, nil))
}

func newAPIPlatformTestServiceWithDeviceService(db *gorm.DB, deviceService *DeviceService) *APIPlatformService {
	// 测试只启用 API 平台必要依赖，确保注册中心与 REST 调试执行器走真实服务逻辑。
	cfg := config.Config{
		App: config.AppConfig{
			PublicBaseURL: "http://localhost:8081",
		},
		HTTP: config.HTTPConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
	}
	return NewAPIPlatformService(
		cfg,
		db,
		nil,
		nil,
		NewUserService(db, nil),
		deviceService,
		nil,
		nil,
		nil,
		nil,
		NewBaaSDatabaseService(db, nil, 10),
		NewSceneService(db, nil, deviceService),
	)
}

func TestAPIPlatformOverviewAndCatalogExposeContractCapabilities(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	ctx := context.Background()

	overview := service.GetOverview(ctx)
	if overview.RESTEndpointCount == 0 {
		t.Errorf("GetOverview().RESTEndpointCount = %d, want > 0", overview.RESTEndpointCount)
	}
	if overview.WebSocketEventCount == 0 {
		t.Errorf("GetOverview().WebSocketEventCount = %d, want > 0", overview.WebSocketEventCount)
	}
	if overview.MQTTTopicCount == 0 {
		t.Errorf("GetOverview().MQTTTopicCount = %d, want > 0", overview.MQTTTopicCount)
	}
	if overview.APIBaseURL != "http://localhost:8081/api/v1" {
		t.Errorf("GetOverview().APIBaseURL = %q, want %q", overview.APIBaseURL, "http://localhost:8081/api/v1")
	}

	catalog := service.ListRESTEndpoints(ctx)
	if len(catalog.Groups) == 0 {
		t.Fatalf("ListRESTEndpoints().Groups length = 0, want > 0")
	}
	if len(catalog.Items) != overview.RESTEndpointCount {
		t.Errorf("ListRESTEndpoints().Items length = %d, want %d", len(catalog.Items), overview.RESTEndpointCount)
	}
	if got, want := strings.Join(catalog.BusinessCategories, ","), "设备控制,数据查询,用户管理,场景管理"; got != want {
		t.Errorf("ListRESTEndpoints().BusinessCategories = %q, want %q", got, want)
	}

	hasDebuggerClause := false
	categoryCoverage := map[string]bool{
		APIBusinessCategoryDeviceControl:   false,
		APIBusinessCategoryDataQuery:       false,
		APIBusinessCategoryUserManagement:  false,
		APIBusinessCategorySceneManagement: false,
	}
	allowedCategories := map[string]bool{"": true}
	for _, category := range apiBusinessCategories() {
		allowedCategories[category] = true
	}
	for _, item := range catalog.Items {
		if !allowedCategories[item.BusinessCategory] {
			t.Errorf("ListRESTEndpoints() entry %q business category = %q, want fixed category or empty", item.ID, item.BusinessCategory)
		}
		if item.Status == APIPlatformStatusAvailable {
			if _, ok := categoryCoverage[item.BusinessCategory]; ok {
				categoryCoverage[item.BusinessCategory] = true
			}
		}
		for _, clause := range item.ContractClauses {
			if clause == "▲第21条" {
				hasDebuggerClause = true
				break
			}
		}
	}
	if !hasDebuggerClause {
		t.Errorf("ListRESTEndpoints() 缺少 ▲第21条 在线调试工具接口映射")
	}
	for category, covered := range categoryCoverage {
		if !covered {
			t.Errorf("ListRESTEndpoints() business category %q covered = false, want true", category)
		}
	}

	hasBaaSCRUD := map[string]bool{
		"baas-records-list":   false,
		"baas-records-create": false,
		"baas-records-update": false,
		"baas-records-delete": false,
	}
	for _, item := range catalog.Items {
		if _, ok := hasBaaSCRUD[item.ID]; ok {
			hasBaaSCRUD[item.ID] = item.Group == "BaaS服务层" && item.Status == APIPlatformStatusAvailable
		}
	}
	for entryID, ok := range hasBaaSCRUD {
		if !ok {
			t.Errorf("ListRESTEndpoints() BaaS CRUD entry %q available = false, want true", entryID)
		}
	}
}

func TestAPIPlatformCatalogExportMatchesRegistry(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	ctx := context.Background()

	jsonContent, contentType, filename, err := service.ExportCatalogContent(ctx, "json")
	if err != nil {
		t.Fatalf("ExportCatalogContent(json) error = %v", err)
	}
	if contentType != "application/json; charset=utf-8" || filename != "api-platform-catalog.json" {
		t.Fatalf("ExportCatalogContent(json) metadata = %q, %q", contentType, filename)
	}
	var payload APIPlatformCatalogExport
	if err := json.Unmarshal(jsonContent, &payload); err != nil {
		t.Fatalf("ExportCatalogContent(json) 无法解析: %v", err)
	}
	if payload.Total != len(service.registry()) || len(payload.Capabilities) != payload.Total {
		t.Fatalf("ExportCatalogContent(json) total = %d, capabilities = %d, registry = %d", payload.Total, len(payload.Capabilities), len(service.registry()))
	}
	if payload.APIBaseURL != "http://localhost:8081/api/v1" || payload.AuthHeader == "" {
		t.Fatalf("ExportCatalogContent(json) 基础接入信息不完整: %#v", payload)
	}

	csvContent, contentType, filename, err := service.ExportCatalogContent(ctx, "csv")
	if err != nil {
		t.Fatalf("ExportCatalogContent(csv) error = %v", err)
	}
	if contentType != "text/csv; charset=utf-8" || filename != "api-platform-catalog.csv" {
		t.Fatalf("ExportCatalogContent(csv) metadata = %q, %q", contentType, filename)
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(csvContent), "\xEF\xBB\xBF")))
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("ExportCatalogContent(csv) 无法解析: %v", err)
	}
	if len(records) != payload.Total+1 {
		t.Fatalf("ExportCatalogContent(csv) rows = %d, want %d", len(records), payload.Total+1)
	}
	if len(records[0]) < 10 || records[0][0] != "能力编码" {
		t.Fatalf("ExportCatalogContent(csv) 表头不完整: %#v", records[0])
	}

	if _, _, _, err := service.ExportCatalogContent(ctx, "yaml"); err == nil {
		t.Fatal("ExportCatalogContent(yaml) error = nil, want unsupported format error")
	}
}

func TestCountAPIPlatformCapabilityStatusesUsesCurrentMQTTState(t *testing.T) {
	restCatalog := APIRESTCatalog{Items: []APIEndpointItem{
		{ID: "rest-ready", Status: APIPlatformStatusAvailable},
	}}
	websocketDocument := APIWebSocketDocument{Channels: []APIWebSocketChannel{
		{Entry: APIRegistryEntry{ID: "ws-ready", Status: APIPlatformStatusAvailable}},
	}}
	mqttDocument := APIMQTTDocument{Topics: []APIMQTTTopic{
		{ID: "mqtt-ready", Status: APIPlatformStatusAvailable},
		{ID: "mqtt-planned", Status: APIPlatformStatusPlanned},
	}}

	available, planned := countAPIPlatformCapabilityStatuses(restCatalog, websocketDocument, mqttDocument)
	if available != 3 || planned != 1 {
		t.Fatalf("countAPIPlatformCapabilityStatuses() = %d/%d, want 3/1", available, planned)
	}
}

func TestAPIPlatformSceneExamplesRequireExplicitDeviceAction(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	catalog := service.ListRESTEndpoints(context.Background())
	found := 0

	for _, item := range catalog.Items {
		if item.ID != "scenes-create" && item.ID != "scenes-update" {
			continue
		}
		found++
		if !strings.Contains(item.RequestExample, `"actions"`) || !strings.Contains(item.RequestExample, `"device_key"`) {
			t.Errorf("ListRESTEndpoints().%s request example = %q, want structured actions", item.ID, item.RequestExample)
		}
		if strings.Contains(item.RequestExample, "light.xiaomi_cn_2142280092_btlm2_s_2_light") {
			t.Errorf("ListRESTEndpoints().%s request example must not target the real downlight", item.ID)
		}
		hasActionsField := false
		for _, field := range item.RequestSchema.BodyFields {
			if field.Name == "actions" && field.Required && field.Type == "array" {
				hasActionsField = true
				break
			}
		}
		if !hasActionsField {
			t.Errorf("ListRESTEndpoints().%s missing required actions body field", item.ID)
		}
	}

	if found != 2 {
		t.Fatalf("ListRESTEndpoints() scene write examples = %d, want 2", found)
	}
}

func TestAPIPlatformExecuteDebuggerSceneCRUD(t *testing.T) {
	db := setupAPIPlatformTestDB(t)
	ctx := context.Background()
	device := model.Device{
		TenantCode: "sample-room-a",
		Name:       "调试场景灯",
		ProductKey: "debug-scene-light",
		Category:   "light",
		Status:     "offline",
	}
	markTestControlledDevice(&device)
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(scene device) error = %v, want nil", err)
	}
	service := newAPIPlatformTestServiceWithDeviceService(db, newTestControlledDeviceService(t, db))

	listResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID: "scenes-list",
		Method:  "GET",
		QueryParams: map[string]string{
			"page":     "1",
			"pageSize": "10",
		},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(scenes-list) error = %v, want nil", err)
	}
	if listResult.StatusCode != httpStatusOK || !listResult.Success {
		t.Fatalf("ExecuteDebugger(scenes-list) status/success = %d/%v, want 200/true", listResult.StatusCode, listResult.Success)
	}

	createResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "scenes-create",
		Method:                 "POST",
		BodyText:               `{"name":"调试场景","scene_code":"debug-scene","status":"enabled","trigger_type":"manual","trigger_summary":"调试台手动触发","action_summary":"打开调试场景灯","device_scope":"调试场景灯","actions":[{"device_key":"debug-scene-light","command":"turn_on"}],"created_by":"测试用户"}`,
		ConfirmDangerousAction: true,
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(scenes-create) error = %v, want nil", err)
	}
	if createResult.StatusCode != httpStatusOK || !createResult.Success {
		t.Fatalf("ExecuteDebugger(scenes-create) status/success = %d/%v, want 200/true", createResult.StatusCode, createResult.Success)
	}

	var scene model.SmartScene
	if err := db.Where("scene_code = ?", "debug-scene").First(&scene).Error; err != nil {
		t.Fatalf("First(created SmartScene) error = %v, want nil", err)
	}

	updateResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "scenes-update",
		Method:                 "PUT",
		ConfirmDangerousAction: true,
		PathParams: map[string]string{
			"id": strconv.FormatUint(uint64(scene.ID), 10),
		},
		BodyText: `{"name":"调试场景更新","scene_code":"debug-scene","status":"enabled","trigger_type":"manual","trigger_summary":"调试台手动触发","action_summary":"打开调试场景灯","device_scope":"调试场景灯","actions":[{"device_key":"debug-scene-light","command":"turn_on"}],"created_by":"测试用户"}`,
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(scenes-update) error = %v, want nil", err)
	}
	if !updateResult.Success {
		t.Fatalf("ExecuteDebugger(scenes-update).Success = false, want true")
	}

	executeResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "scenes-execute",
		Method:                 "POST",
		ConfirmDangerousAction: true,
		PathParams: map[string]string{
			"id": strconv.FormatUint(uint64(scene.ID), 10),
		},
		BodyText: `{"trigger_source":"api-debugger","executed_by":"测试用户"}`,
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(scenes-execute) error = %v, want nil", err)
	}
	if !executeResult.Success {
		t.Fatalf("ExecuteDebugger(scenes-execute).Success = false, want true")
	}
	var executionCount int64
	if err := db.Model(&model.SmartSceneExecution{}).Where("scene_id = ?", scene.ID).Count(&executionCount).Error; err != nil {
		t.Fatalf("Count(SmartSceneExecution) error = %v, want nil", err)
	}
	if executionCount != 1 {
		t.Errorf("Count(SmartSceneExecution) = %d, want 1", executionCount)
	}
	historyResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID: "scenes-executions",
		Method:  "GET",
		PathParams: map[string]string{
			"id": strconv.FormatUint(uint64(scene.ID), 10),
		},
		QueryParams: map[string]string{"page": "1", "pageSize": "10"},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(scenes-executions) error = %v, want nil", err)
	}
	if !historyResult.Success {
		t.Fatalf("ExecuteDebugger(scenes-executions).Success = false, want true")
	}
	if err := db.First(&device, device.ID).Error; err != nil {
		t.Fatalf("First(scene device after execute) error = %v, want nil", err)
	}
	if device.Status != "online" {
		t.Errorf("ExecuteDebugger(scenes-execute) device status = %q, want online", device.Status)
	}

	deleteResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "scenes-delete",
		Method:                 "DELETE",
		ConfirmDangerousAction: true,
		PathParams: map[string]string{
			"id": strconv.FormatUint(uint64(scene.ID), 10),
		},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(scenes-delete) error = %v, want nil", err)
	}
	if !deleteResult.Success {
		t.Fatalf("ExecuteDebugger(scenes-delete).Success = false, want true")
	}
	var sceneCount int64
	if err := db.Model(&model.SmartScene{}).Where("id = ?", scene.ID).Count(&sceneCount).Error; err != nil {
		t.Fatalf("Count(deleted SmartScene) error = %v, want nil", err)
	}
	if sceneCount != 0 {
		t.Errorf("Count(deleted SmartScene) = %d, want 0", sceneCount)
	}
}

func TestAPIPlatformRESTCatalogUsesScopedBaaSCollectionDefault(t *testing.T) {
	db := setupAPIPlatformTestDB(t)
	service := newAPIPlatformTestService(db)
	ctx := context.Background()

	collection := model.BaaSCollection{
		TenantCode:     defaultTenantCode,
		Name:           "目录默认集合",
		CollectionCode: "catalog-default",
		SchemaJSON:     `{}`,
		StorageQuotaGB: 10,
	}
	if err := db.Create(&collection).Error; err != nil {
		t.Fatalf("Create(BaaSCollection) error = %v, want nil", err)
	}

	catalog := service.ListRESTEndpoints(ctx)
	for _, item := range catalog.Items {
		if item.ID != "baas-records-create" {
			continue
		}
		if !strings.Contains(item.RequestExample, fmt.Sprintf(`"collection_id": %d`, collection.ID)) {
			t.Errorf("ListRESTEndpoints().baas-records-create.RequestExample = %q, want collection_id %d", item.RequestExample, collection.ID)
		}
		for _, field := range item.RequestSchema.BodyFields {
			if field.Name == "collection_id" && field.DefaultValue != strconv.FormatUint(uint64(collection.ID), 10) {
				t.Errorf("ListRESTEndpoints().collection_id.DefaultValue = %q, want %d", field.DefaultValue, collection.ID)
			}
		}
		return
	}

	t.Fatalf("ListRESTEndpoints() missing baas-records-create entry")
}

func TestAPIPlatformExecuteDebuggerUsersListSuccess(t *testing.T) {
	db := setupAPIPlatformTestDB(t)
	service := newAPIPlatformTestService(db)
	ctx := context.Background()

	result, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID: "users-list",
		Method:  "GET",
		QueryParams: map[string]string{
			"page":     "1",
			"pageSize": "10",
		},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(users-list) error = %v, want nil", err)
	}
	if result.StatusCode != httpStatusOK {
		t.Errorf("ExecuteDebugger(users-list).StatusCode = %d, want %d", result.StatusCode, httpStatusOK)
	}
	if !result.Success {
		t.Errorf("ExecuteDebugger(users-list).Success = false, want true")
	}
	if result.ResolvedPath != "/users" {
		t.Errorf("ExecuteDebugger(users-list).ResolvedPath = %q, want %q", result.ResolvedPath, "/users")
	}
	if !strings.Contains(result.CurlCommand, "/api/v1/users") {
		t.Errorf("ExecuteDebugger(users-list).CurlCommand = %q, want contains /api/v1/users", result.CurlCommand)
	}
}

func TestAPIPlatformExecuteDebuggerRejectsInvalidRequests(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	ctx := context.Background()

	if _, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{EntryID: "users-list", Method: "POST"}); err == nil {
		t.Fatalf("ExecuteDebugger(method mismatch) error = nil, want non-nil")
	}
	if _, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{EntryID: "missing-entry", Method: "GET"}); err == nil {
		t.Fatalf("ExecuteDebugger(missing-entry) error = nil, want non-nil")
	}

	db := setupAPIPlatformTestDB(t)
	serviceWithDB := newAPIPlatformTestService(db)
	result, err := serviceWithDB.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "users-update-status",
		Method:                 "PATCH",
		BodyText:               "{invalid-json",
		ConfirmDangerousAction: true,
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(invalid json) error = %v, want nil result with 400", err)
	}
	if result.StatusCode != 400 {
		t.Errorf("ExecuteDebugger(invalid json).StatusCode = %d, want 400", result.StatusCode)
	}
	if result.Success {
		t.Errorf("ExecuteDebugger(invalid json).Success = true, want false")
	}
}

func TestAPIPlatformExecuteDebuggerRequiresWriteConfirmation(t *testing.T) {
	db := setupAPIPlatformTestDB(t)
	service := newAPIPlatformTestService(db)

	_, err := service.ExecuteDebugger(context.Background(), APIDebuggerExecuteRequest{
		EntryID:  "baas-records-create",
		Method:   "POST",
		BodyText: `{"collection_id":1,"record_key":"should-not-write","title":"不应写入","payload_json":"{}"}`,
	})
	if err == nil || !strings.Contains(err.Error(), "真实写操作") {
		t.Fatalf("ExecuteDebugger(write without confirmation) error = %v, want 真实写操作 confirmation error", err)
	}

	var count int64
	if err := db.Model(&model.BaaSRecord{}).Where("record_key = ?", "should-not-write").Count(&count).Error; err != nil {
		t.Fatalf("Count(BaaSRecord) error = %v, want nil", err)
	}
	if count != 0 {
		t.Fatalf("Count(unconfirmed BaaSRecord) = %d, want 0", count)
	}
}

func TestAPIPlatformExecuteDebuggerBaaSRecordCRUD(t *testing.T) {
	db := setupAPIPlatformTestDB(t)
	service := newAPIPlatformTestService(db)
	ctx := context.Background()

	collection := model.BaaSCollection{
		TenantCode:     defaultTenantCode,
		Name:           "调试集合",
		CollectionCode: "debug-records",
		Description:    "API 调试台 CRUD 测试集合",
		SchemaJSON:     `{"fields":[{"name":"source","type":"string"}]}`,
		StorageQuotaGB: 10,
		RecordCount:    1,
	}
	if err := db.Create(&collection).Error; err != nil {
		t.Fatalf("Create(BaaSCollection) error = %v, want nil", err)
	}
	record := model.BaaSRecord{
		TenantCode:   defaultTenantCode,
		CollectionID: collection.ID,
		RecordKey:    "seed-record",
		Title:        "初始化记录",
		PayloadJSON:  `{"source":"seed"}`,
		PayloadSize:  int64(len(`{"source":"seed"}`)),
	}
	if err := db.Create(&record).Error; err != nil {
		t.Fatalf("Create(BaaSRecord) error = %v, want nil", err)
	}

	listResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID: "baas-records-list",
		Method:  "GET",
		QueryParams: map[string]string{
			"collectionId": strconv.FormatUint(uint64(collection.ID), 10),
			"page":         "1",
			"pageSize":     "10",
		},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(baas-records-list) error = %v, want nil", err)
	}
	if !listResult.Success {
		t.Fatalf("ExecuteDebugger(baas-records-list).Success = false, want true")
	}

	createResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "baas-records-create",
		Method:                 "POST",
		BodyText:               fmt.Sprintf(`{"collection_id":%d,"record_key":"debug-create","title":"调试台新增","payload_json":"{\"source\":\"debugger\",\"step\":\"create\"}"}`, collection.ID),
		ConfirmDangerousAction: true,
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(baas-records-create) error = %v, want nil", err)
	}
	if createResult.StatusCode != httpStatusOK || !createResult.Success {
		t.Fatalf("ExecuteDebugger(baas-records-create) status/success = %d/%v, want 200/true", createResult.StatusCode, createResult.Success)
	}

	var created model.BaaSRecord
	if err := db.Where("record_key = ?", "debug-create").First(&created).Error; err != nil {
		t.Fatalf("First(created BaaSRecord) error = %v, want nil", err)
	}

	updateResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "baas-records-update",
		Method:                 "PUT",
		ConfirmDangerousAction: true,
		PathParams: map[string]string{
			"id": strconv.FormatUint(uint64(created.ID), 10),
		},
		BodyText: fmt.Sprintf(`{"collection_id":%d,"record_key":"debug-create","title":"调试台编辑","payload_json":"{\"source\":\"debugger\",\"step\":\"update\"}"}`, collection.ID),
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(baas-records-update) error = %v, want nil", err)
	}
	if !updateResult.Success {
		t.Fatalf("ExecuteDebugger(baas-records-update).Success = false, want true")
	}
	if err := db.First(&created, created.ID).Error; err != nil {
		t.Fatalf("First(updated BaaSRecord) error = %v, want nil", err)
	}
	if created.Title != "调试台编辑" || !strings.Contains(created.PayloadJSON, "update") {
		t.Errorf("ExecuteDebugger(baas-records-update) record = title %q payload %q, want updated values", created.Title, created.PayloadJSON)
	}

	deleteResult, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "baas-records-delete",
		Method:                 "DELETE",
		ConfirmDangerousAction: true,
		PathParams: map[string]string{
			"id": strconv.FormatUint(uint64(created.ID), 10),
		},
		QueryParams: map[string]string{
			"collectionId": strconv.FormatUint(uint64(collection.ID), 10),
		},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(baas-records-delete) error = %v, want nil", err)
	}
	if !deleteResult.Success {
		t.Fatalf("ExecuteDebugger(baas-records-delete).Success = false, want true")
	}
	var count int64
	if err := db.Model(&model.BaaSRecord{}).Where("id = ?", created.ID).Count(&count).Error; err != nil {
		t.Fatalf("Count(deleted BaaSRecord) error = %v, want nil", err)
	}
	if count != 0 {
		t.Errorf("Count(deleted BaaSRecord) = %d, want 0", count)
	}
}

func TestAPIPlatformExecuteDebuggerBaaSRecordRejectsInvalidInput(t *testing.T) {
	db := setupAPIPlatformTestDB(t)
	service := newAPIPlatformTestService(db)
	ctx := context.Background()

	result, err := service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "baas-records-create",
		Method:                 "POST",
		BodyText:               "{invalid-json",
		ConfirmDangerousAction: true,
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(baas-records-create invalid json) error = %v, want nil result with 400", err)
	}
	if result.StatusCode != 400 || result.Success {
		t.Errorf("ExecuteDebugger(baas-records-create invalid json) status/success = %d/%v, want 400/false", result.StatusCode, result.Success)
	}

	result, err = service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID:                "baas-records-delete",
		Method:                 "DELETE",
		ConfirmDangerousAction: true,
		PathParams: map[string]string{
			"id": "1",
		},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(baas-records-delete missing collectionId) error = %v, want nil result with 400", err)
	}
	if result.StatusCode != 400 || result.Success {
		t.Errorf("ExecuteDebugger(baas-records-delete missing collectionId) status/success = %d/%v, want 400/false", result.StatusCode, result.Success)
	}

	otherCollection := model.BaaSCollection{
		TenantCode:     "sample-room-b",
		Name:           "其它租户集合",
		CollectionCode: "other-records",
		SchemaJSON:     `{}`,
		StorageQuotaGB: 10,
	}
	if err := db.Create(&otherCollection).Error; err != nil {
		t.Fatalf("Create(other BaaSCollection) error = %v, want nil", err)
	}
	result, err = service.ExecuteDebugger(ctx, APIDebuggerExecuteRequest{
		EntryID: "baas-records-list",
		Method:  "GET",
		QueryParams: map[string]string{
			"collectionId": strconv.FormatUint(uint64(otherCollection.ID), 10),
		},
	})
	if err != nil {
		t.Fatalf("ExecuteDebugger(baas-records-list other tenant) error = %v, want nil result with 403", err)
	}
	if result.StatusCode != 403 || result.Success {
		t.Errorf("ExecuteDebugger(baas-records-list other tenant) status/success = %d/%v, want 403/false", result.StatusCode, result.Success)
	}
}

func TestAPIPlatformRealtimeSessionsValidateActions(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	ctx := context.Background()

	websocketSession, err := service.OpenWebSocketSession(ctx, APIWebSocketSessionRequest{
		EntryID: "device-status-stream",
		Action:  "connect",
	})
	if err != nil {
		t.Fatalf("OpenWebSocketSession(connect) error = %v, want nil", err)
	}
	if websocketSession.ConnectionURL != "ws://localhost:8081/api/v1/ws/device-status" {
		t.Errorf("OpenWebSocketSession(connect).ConnectionURL = %q, want ws://localhost:8081/api/v1/ws/device-status", websocketSession.ConnectionURL)
	}
	service.cfg.App.PublicBaseURL = "https://example.smart-home.test:18080"
	cloudSession, err := service.OpenWebSocketSession(ctx, APIWebSocketSessionRequest{
		EntryID: "device-status-stream",
		Action:  "connect",
	})
	if err != nil {
		t.Fatalf("OpenWebSocketSession(cloud connect) error = %v, want nil", err)
	}
	if cloudSession.ConnectionURL != "wss://example.smart-home.test:18080/api/v1/ws/device-status" {
		t.Errorf("OpenWebSocketSession(cloud connect).ConnectionURL = %q, want wss://example.smart-home.test:18080/api/v1/ws/device-status", cloudSession.ConnectionURL)
	}
	if !strings.Contains(websocketSession.Heartbeat, "双向消息") {
		t.Errorf("OpenWebSocketSession(connect).Heartbeat = %q, want contains 双向消息", websocketSession.Heartbeat)
	}
	hasClientPing := false
	hasSnapshotRequest := false
	for _, event := range websocketSession.Events {
		if event.Name == "client_ping" && event.Direction == "客户端 → 服务端" {
			hasClientPing = true
		}
		if event.Name == "request_snapshot" && event.Direction == "客户端 → 服务端" {
			hasSnapshotRequest = true
		}
	}
	if !hasClientPing || !hasSnapshotRequest {
		t.Errorf("OpenWebSocketSession(connect).Events client_ping/request_snapshot = %v/%v, want true/true", hasClientPing, hasSnapshotRequest)
	}
	websocketDoc := service.GetWebSocketDocument(ctx)
	if !strings.Contains(websocketDoc.ConnectionCode, "双向") || !strings.Contains(websocketDoc.ConnectionCode, "socket.send") {
		t.Errorf("GetWebSocketDocument().ConnectionCode = %q, want contains 双向 and socket.send", websocketDoc.ConnectionCode)
	}
	if !containsString(websocketDoc.UsageSteps, "发送 subscribe_device_status、client_ping 或 request_snapshot，查看 ACK、pong 或即时快照响应。") {
		t.Errorf("GetWebSocketDocument().UsageSteps = %#v, want bidirectional send step", websocketDoc.UsageSteps)
	}
	if _, err := service.OpenWebSocketSession(ctx, APIWebSocketSessionRequest{EntryID: "device-status-stream", Action: "invalid"}); err == nil {
		t.Fatalf("OpenWebSocketSession(invalid action) error = nil, want non-nil")
	}

	for _, action := range []string{"test", "publish", "subscribe"} {
		_, err := service.ExecuteMQTTSession(ctx, APIMQTTSessionRequest{
			EntryID: "device-control-topic",
			Action:  action,
			Payload: `{"command":"turn_on"}`,
		})
		if err == nil || !strings.Contains(err.Error(), "未配置真实 MQTT Broker") {
			t.Fatalf("ExecuteMQTTSession(%q) error = %v, want 未配置真实 MQTT Broker", action, err)
		}
	}
	mqttDocument := service.GetMQTTDocument(ctx)
	if mqttDocument.ExecutionAvailable || mqttDocument.ExecutionStatus != "未配置真实 Broker" {
		t.Errorf("GetMQTTDocument() execution = %v/%q, want false/未配置真实 Broker", mqttDocument.ExecutionAvailable, mqttDocument.ExecutionStatus)
	}
	for _, topic := range mqttDocument.Topics {
		if topic.Status != APIPlatformStatusPlanned || !topic.RequiresBroker || !topic.RequiresHardware {
			t.Errorf("GetMQTTDocument().Topics[%s] status/broker/hardware = %q/%v/%v, want planned/true/true", topic.ID, topic.Status, topic.RequiresBroker, topic.RequiresHardware)
		}
	}
	if _, err := service.ExecuteMQTTSession(ctx, APIMQTTSessionRequest{EntryID: "device-control-topic", Action: "invalid"}); err == nil {
		t.Fatalf("ExecuteMQTTSession(invalid action) error = nil, want non-nil")
	}
}

func TestAPIPlatformDocumentationIncludesCompleteContract20Fields(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	ctx := context.Background()

	documentation := service.GetDocumentation(ctx)
	mqttDocument := service.GetMQTTDocument(ctx)
	mqttStatuses := make(map[string]string, len(mqttDocument.Topics))
	for _, topic := range mqttDocument.Topics {
		mqttStatuses[topic.ID] = topic.Status
	}
	if documentation.APIBaseURL == "" {
		t.Fatalf("GetDocumentation().APIBaseURL is empty, want configured base URL")
	}
	if documentation.AuthHeader == "" {
		t.Fatalf("GetDocumentation().AuthHeader is empty, want auth description")
	}
	if len(documentation.ErrorCodes) == 0 {
		t.Fatalf("GetDocumentation().ErrorCodes length = 0, want common error codes")
	}
	if len(documentation.Registry) == 0 {
		t.Fatalf("GetDocumentation().Registry length = 0, want registered APIs")
	}

	for _, entry := range documentation.Registry {
		if strings.TrimSpace(entry.Description) == "" {
			t.Errorf("GetDocumentation().Registry[%s].Description is empty, want 接口说明", entry.ID)
		}
		if entry.Protocol != APIPlatformProtocolMQTT && strings.TrimSpace(entry.SampleResponse) == "" {
			t.Errorf("GetDocumentation().Registry[%s].SampleResponse is empty, want 返回格式示例", entry.ID)
		}
		if strings.TrimSpace(entry.SampleRequest) == "" {
			t.Errorf("GetDocumentation().Registry[%s].SampleRequest is empty, want 调用示例", entry.ID)
		}
		if entry.Protocol == APIPlatformProtocolREST && entry.Method == "" {
			t.Errorf("GetDocumentation().Registry[%s].Method is empty, want REST method", entry.ID)
		}
		if entry.Protocol == APIPlatformProtocolREST && entry.Path == "" {
			t.Errorf("GetDocumentation().Registry[%s].Path is empty, want REST path", entry.ID)
		}
		if entry.Protocol == APIPlatformProtocolWebSocket && len(entry.RequestSchema.BodyFields) == 0 {
			t.Errorf("GetDocumentation().Registry[%s].RequestSchema.BodyFields length = 0, want WebSocket 上行参数定义", entry.ID)
		}
		if entry.Protocol == APIPlatformProtocolMQTT && len(entry.RequestSchema.BodyFields) == 0 {
			t.Errorf("GetDocumentation().Registry[%s].RequestSchema.BodyFields length = 0, want MQTT 消息参数定义", entry.ID)
		}
		if entry.Protocol == APIPlatformProtocolMQTT && entry.Status != mqttStatuses[entry.ID] {
			t.Errorf("GetDocumentation().Registry[%s].Status = %q, want current MQTT status %q", entry.ID, entry.Status, mqttStatuses[entry.ID])
		}
	}
}

func TestAPIPlatformDocumentationReflectsAvailableMQTTBroker(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	availableTopics := make([]APIMQTTTopic, 0)
	for _, entry := range service.registry() {
		if entry.Protocol == APIPlatformProtocolMQTT {
			availableTopics = append(availableTopics, APIMQTTTopic{
				ID:     entry.ID,
				Status: APIPlatformStatusAvailable,
			})
		}
	}

	documentation := service.buildDocumentation(APIMQTTDocument{
		ExecutionAvailable: true,
		ExecutionStatus:    "Broker 已连接",
		Topics:             availableTopics,
	})

	for _, entry := range documentation.Registry {
		if entry.Protocol == APIPlatformProtocolMQTT && entry.Status != APIPlatformStatusAvailable {
			t.Errorf("buildDocumentation().Registry[%s].Status = %q, want available", entry.ID, entry.Status)
		}
	}

	for _, section := range documentation.Sections {
		if section.Key != "quick-start" {
			continue
		}
		if !strings.Contains(section.ContentMarkdown, "MQTT Broker 当前已连接") {
			t.Errorf("buildDocumentation().quick-start = %q, want current MQTT connected guidance", section.ContentMarkdown)
		}
		if strings.Contains(section.ContentMarkdown, "必须在真实 Broker 配置完成后") {
			t.Errorf("buildDocumentation().quick-start contains stale MQTT configuration guidance")
		}
		return
	}

	t.Fatalf("buildDocumentation().Sections missing quick-start section")
}

func TestAPIPlatformMQTTTopicsExposeMatchingParameters(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	document := service.GetMQTTDocument(context.Background())
	wantParameterByTopic := map[string]string{
		"device-status-topic":   "deviceId",
		"device-control-topic":  "deviceId",
		"scene-trigger-topic":   "sceneCode",
		"gateway-command-topic": "gatewayCode",
	}

	if len(document.Topics) != len(wantParameterByTopic) {
		t.Fatalf("GetMQTTDocument().Topics length = %d, want %d", len(document.Topics), len(wantParameterByTopic))
	}
	for _, topic := range document.Topics {
		wantParameter, ok := wantParameterByTopic[topic.ID]
		if !ok {
			t.Errorf("GetMQTTDocument().Topics contains unexpected ID %q", topic.ID)
			continue
		}
		parameterNames := make(map[string]bool, len(topic.RequestSchema.BodyFields))
		for _, field := range topic.RequestSchema.BodyFields {
			parameterNames[field.Name] = true
			if field.Name == wantParameter && !field.Required {
				t.Errorf("GetMQTTDocument().Topics[%s] parameter %q Required = false, want true", topic.ID, wantParameter)
			}
		}
		if !parameterNames[wantParameter] {
			t.Errorf("GetMQTTDocument().Topics[%s] parameters = %#v, want %q", topic.ID, parameterNames, wantParameter)
		}
		for _, unrelated := range []string{"deviceId", "sceneCode", "gatewayCode"} {
			if unrelated != wantParameter && parameterNames[unrelated] {
				t.Errorf("GetMQTTDocument().Topics[%s] parameters unexpectedly contain %q", topic.ID, unrelated)
			}
		}
		if !strings.Contains(topic.PayloadExample, `"`+wantParameter+`"`) {
			t.Errorf("GetMQTTDocument().Topics[%s].PayloadExample = %q, want parameter %q", topic.ID, topic.PayloadExample, wantParameter)
		}
	}
}

func TestResolveMQTTSessionTopicEnforcesTemplateAndWorkspace(t *testing.T) {
	service := newAPIPlatformTestService(nil)
	entries := make(map[string]APIRegistryEntry)
	for _, entry := range service.registry() {
		if entry.Protocol == APIPlatformProtocolMQTT {
			entries[entry.ID] = entry
		}
	}

	tests := []struct {
		name        string
		entryID     string
		payload     string
		wantTopic   string
		wantPayload string
		wantErr     string
	}{
		{
			name:        "设备 Topic 使用当前工作空间",
			entryID:     "device-control-topic",
			payload:     `{"tenantCode":"other-room","deviceId":"device-1","command":"turn_on"}`,
			wantTopic:   "smart-home/sample-room-a/device/device-1/control",
			wantPayload: `"tenantCode":"sample-room-a"`,
		},
		{
			name:        "场景 Topic 解析场景编码",
			entryID:     "scene-trigger-topic",
			payload:     `{"sceneCode":"arrival","command":"execute"}`,
			wantTopic:   "smart-home/sample-room-a/scene/arrival/trigger",
			wantPayload: `"sceneCode":"arrival"`,
		},
		{
			name:        "网关 Topic 解析网关编码",
			entryID:     "gateway-command-topic",
			payload:     `{"gatewayCode":"gateway-a","command":"query_status"}`,
			wantTopic:   "smart-home/sample-room-a/gateway/gateway-a/command",
			wantPayload: `"gatewayCode":"gateway-a"`,
		},
		{
			name:    "设备 Topic 缺少设备标识",
			entryID: "device-status-topic",
			payload: `{"command":"report_status"}`,
			wantErr: "缺少参数 deviceId",
		},
		{
			name:    "场景 Topic 拒绝占位符",
			entryID: "scene-trigger-topic",
			payload: `{"sceneCode":"<scene_code>","command":"execute"}`,
			wantErr: "缺少参数 sceneCode",
		},
		{
			name:    "网关 Topic 缺少网关编码",
			entryID: "gateway-command-topic",
			payload: `{"command":"query_status"}`,
			wantErr: "缺少参数 gatewayCode",
		},
		{
			name:    "非法 JSON",
			entryID: "device-control-topic",
			payload: `{`,
			wantErr: "JSON 报文格式非法",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, ok := entries[tt.entryID]
			if !ok {
				t.Fatalf("registry()[%q] missing", tt.entryID)
			}
			topic, payload, err := resolveMQTTSessionTopic(entry, "sample-room-a", tt.payload)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("resolveMQTTSessionTopic(%q, %q) error = %v, want contains %q", tt.entryID, tt.payload, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveMQTTSessionTopic(%q, %q) error = %v, want nil", tt.entryID, tt.payload, err)
			}
			if topic != tt.wantTopic {
				t.Errorf("resolveMQTTSessionTopic(%q, %q) topic = %q, want %q", tt.entryID, tt.payload, topic, tt.wantTopic)
			}
			if !strings.Contains(payload, tt.wantPayload) {
				t.Errorf("resolveMQTTSessionTopic(%q, %q) payload = %q, want contains %q", tt.entryID, tt.payload, payload, tt.wantPayload)
			}
		})
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}
