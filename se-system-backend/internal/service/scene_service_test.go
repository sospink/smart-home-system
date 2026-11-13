package service

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupSceneTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupSceneTestDB() 打开数据库失败: %v", err)
	}

	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.Device{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
	); err != nil {
		t.Fatalf("setupSceneTestDB() 执行迁移失败: %v", err)
	}

	if err := db.Create(&model.Tenant{
		TenantCode:    defaultTenantCode,
		WorkspaceName: "样板间A工作空间",
		Status:        "active",
		IsCurrent:     true,
	}).Error; err != nil {
		t.Fatalf("setupSceneTestDB() 写入默认工作空间失败: %v", err)
	}
	if err := db.Create(&model.Tenant{
		TenantCode:    "sample-room-b",
		WorkspaceName: "样板间B工作空间",
		Status:        "active",
	}).Error; err != nil {
		t.Fatalf("setupSceneTestDB() 写入其它工作空间失败: %v", err)
	}

	return db
}

func TestSceneServiceTenantScopedCRUDAndExecution(t *testing.T) {
	ctx := context.Background()
	db := setupSceneTestDB(t)
	deviceService := newTestControlledDeviceService(t, db)
	service := NewSceneService(db, nil, deviceService)
	device := model.Device{
		TenantCode: defaultTenantCode,
		Name:       "测试灯光",
		ProductKey: "scene-light-001",
		Category:   "light",
		Status:     "offline",
	}
	markTestControlledDevice(&device)
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(scene device) error = %v, want nil", err)
	}

	scene, err := service.CreateScene(ctx, SceneInput{
		Name:           "回家模式",
		SceneCode:      "home-arrival",
		Status:         "enabled",
		TriggerType:    "manual",
		TriggerSummary: "调试台手动触发",
		ActionSummary:  "打开客厅主灯并记录执行结果",
		DeviceScope:    "客厅主灯",
		Actions:        []model.SmartSceneAction{{DeviceKey: device.ProductKey, Command: "turn_on"}},
		CreatedBy:      "测试用户",
	})
	if err != nil {
		t.Fatalf("CreateScene() error = %v, want nil", err)
	}
	if scene.TenantCode != defaultTenantCode {
		t.Errorf("CreateScene() tenant = %q, want %q", scene.TenantCode, defaultTenantCode)
	}

	if err := db.Create(&model.SmartScene{
		TenantCode:    "sample-room-b",
		Name:          "其它工作空间场景",
		SceneCode:     "other-scene",
		Status:        "enabled",
		TriggerType:   "manual",
		ActionSummary: "其它租户动作",
	}).Error; err != nil {
		t.Fatalf("Create(other tenant scene) error = %v, want nil", err)
	}

	list, err := service.ListScenes(ctx, SceneListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListScenes() error = %v, want nil", err)
	}
	if list.Total != 1 {
		t.Errorf("ListScenes() total = %d, want 1", list.Total)
	}

	updated, err := service.UpdateScene(ctx, scene.ID, SceneInput{
		Name:           "回家模式更新",
		SceneCode:      "home-arrival",
		Status:         "enabled",
		TriggerType:    "manual",
		TriggerSummary: "调试台手动触发",
		ActionSummary:  "打开玄关灯并记录执行结果",
		DeviceScope:    "玄关灯",
		Actions:        []model.SmartSceneAction{{DeviceKey: device.ProductKey, Command: "turn_on"}},
		CreatedBy:      "测试用户",
	})
	if err != nil {
		t.Fatalf("UpdateScene() error = %v, want nil", err)
	}
	if updated.Name != "回家模式更新" || updated.ActionSummary != "打开玄关灯并记录执行结果" {
		t.Errorf("UpdateScene() result = name %q action %q, want updated values", updated.Name, updated.ActionSummary)
	}

	executed, err := service.ExecuteScene(ctx, scene.ID, SceneExecuteInput{
		TriggerSource: "api-debugger",
		ExecutedBy:    "测试用户",
	})
	if err != nil {
		t.Fatalf("ExecuteScene() error = %v, want nil", err)
	}
	if executed.Execution.ResultStatus != "success" {
		t.Errorf("ExecuteScene() status = %q, want success", executed.Execution.ResultStatus)
	}
	if executed.Scene.ExecuteCount != 1 {
		t.Errorf("ExecuteScene() count = %d, want 1", executed.Scene.ExecuteCount)
	}
	executions, err := service.ListSceneExecutions(ctx, scene.ID, 1, 10)
	if err != nil {
		t.Fatalf("ListSceneExecutions() error = %v, want nil", err)
	}
	if executions.Total != 1 || len(executions.Items) != 1 || len(executions.Items[0].ActionResults) != 1 {
		t.Fatalf("ListSceneExecutions() = total %d items %#v, want one execution with one action result", executions.Total, executions.Items)
	}
	var controlledDevice model.Device
	if err := db.First(&controlledDevice, device.ID).Error; err != nil {
		t.Fatalf("First(controlled scene device) error = %v, want nil", err)
	}
	if controlledDevice.Status != "online" {
		t.Errorf("ExecuteScene() device status = %q, want online", controlledDevice.Status)
	}

	var otherScene model.SmartScene
	if err := db.Where("tenant_code = ?", "sample-room-b").First(&otherScene).Error; err != nil {
		t.Fatalf("First(other scene) error = %v, want nil", err)
	}
	if _, err := service.ExecuteScene(ctx, otherScene.ID, SceneExecuteInput{}); !IsAccessError(err) {
		t.Errorf("ExecuteScene(other tenant) error = %T %[1]v, want AccessError", err)
	}

	if err := service.DeleteScene(ctx, scene.ID); err != nil {
		t.Fatalf("DeleteScene() error = %v, want nil", err)
	}
	var sceneCount int64
	if err := db.Model(&model.SmartScene{}).Where("id = ?", scene.ID).Count(&sceneCount).Error; err != nil {
		t.Fatalf("Count(deleted scene) error = %v, want nil", err)
	}
	if sceneCount != 0 {
		t.Errorf("Count(deleted scene) = %d, want 0", sceneCount)
	}
}

func TestSceneServiceRejectsInvalidInput(t *testing.T) {
	ctx := context.Background()
	db := setupSceneTestDB(t)
	service := NewSceneService(db, nil)

	if _, err := service.CreateScene(ctx, SceneInput{SceneCode: "missing-name", ActionSummary: "动作"}); err == nil {
		t.Fatalf("CreateScene(missing name) error = nil, want non-nil")
	}
	if _, err := service.CreateScene(ctx, SceneInput{Name: "缺少编码", ActionSummary: "动作"}); err == nil {
		t.Fatalf("CreateScene(missing code) error = nil, want non-nil")
	}
	if _, err := service.CreateScene(ctx, SceneInput{Name: "缺少动作", SceneCode: "missing-action"}); err == nil {
		t.Fatalf("CreateScene(missing action) error = nil, want non-nil")
	}
	if _, err := service.CreateScene(ctx, SceneInput{
		Name:          "非法控制命令",
		SceneCode:     "invalid-command",
		ActionSummary: "执行非法命令",
		Actions:       []model.SmartSceneAction{{DeviceKey: "device-001", Command: "reboot"}},
	}); err == nil {
		t.Fatalf("CreateScene(invalid action) error = nil, want non-nil")
	}
	if _, err := service.CreateScene(ctx, SceneInput{
		Name:          "空启用场景",
		SceneCode:     "enabled-without-actions",
		Status:        "enabled",
		ActionSummary: "尚未配置动作",
	}); err == nil || !strings.Contains(err.Error(), "至少配置一个") {
		t.Fatalf("CreateScene(enabled without actions) error = %v, want action diagnosis", err)
	}
	if _, err := service.CreateScene(ctx, SceneInput{
		Name:          "目标不存在场景",
		SceneCode:     "missing-target",
		Status:        "enabled",
		ActionSummary: "控制不存在设备",
		Actions:       []model.SmartSceneAction{{DeviceKey: "missing-device", Command: "turn_on"}},
	}); err == nil || !strings.Contains(err.Error(), "未找到") {
		t.Fatalf("CreateScene(missing target) error = %v, want target diagnosis", err)
	}

	first, err := service.CreateScene(ctx, SceneInput{Name: "唯一场景", SceneCode: "unique-scene", ActionSummary: "等待配置"})
	if err != nil {
		t.Fatalf("CreateScene(unique) error = %v, want nil", err)
	}
	if first.Status != "disabled" {
		t.Errorf("CreateScene(default status) = %q, want disabled", first.Status)
	}
	if _, err := service.CreateScene(ctx, SceneInput{Name: "重复场景", SceneCode: first.SceneCode, ActionSummary: "等待配置"}); err == nil {
		t.Fatalf("CreateScene(duplicate code) error = nil, want non-nil")
	}
}

func TestSceneServiceRejectsReadOnlyHomeAssistantEntity(t *testing.T) {
	ctx := context.Background()
	db := setupSceneTestDB(t)
	deviceService := NewDeviceService(db, nil, nil)
	service := NewSceneService(db, nil, deviceService)
	device := model.Device{
		TenantCode:       defaultTenantCode,
		Name:             "网关诊断实体",
		ProductKey:       "readonly-entity",
		Category:         "sensor",
		Status:           "online",
		SourceType:       "home-assistant",
		SourceKind:       model.DeviceSourceKindReal,
		ExternalDeviceID: "sensor.gateway_ip",
	}
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(readonly device) error = %v, want nil", err)
	}
	_, err := service.CreateScene(ctx, SceneInput{
		Name:          "非法只读场景",
		SceneCode:     "readonly-scene",
		Status:        "enabled",
		ActionSummary: "尝试控制只读实体",
		Actions:       []model.SmartSceneAction{{DeviceKey: device.ExternalDeviceID, Command: "turn_on"}},
	})
	if err == nil || !strings.Contains(err.Error(), "只读实体") {
		t.Fatalf("CreateScene(readonly) error = %v, want readonly diagnosis", err)
	}
}

func TestSceneServiceRejectsSampleDeviceWithoutExecutionDriver(t *testing.T) {
	ctx := context.Background()
	db := setupSceneTestDB(t)
	deviceService := NewDeviceService(db, nil, nil)
	service := NewSceneService(db, nil, deviceService)
	device := model.Device{
		TenantCode:       defaultTenantCode,
		Name:             "平台样例灯",
		ProductKey:       "sample-scene-light",
		Category:         "light",
		Status:           "online",
		GatewayCode:      "gateway-room-a-main",
		ProtocolType:     "mqtt",
		SourceType:       "mqtt_core",
		ExternalDeviceID: "sample-scene-light-entity",
	}
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(sample scene device) error = %v, want nil", err)
	}

	_, err := service.CreateScene(ctx, SceneInput{
		Name:          "非法样例场景",
		SceneCode:     "sample-device-scene",
		Status:        "enabled",
		ActionSummary: "尝试控制平台样例",
		Actions:       []model.SmartSceneAction{{DeviceKey: device.ProductKey, Command: "turn_on"}},
	})
	if err == nil || !strings.Contains(err.Error(), "不可执行") {
		t.Fatalf("CreateScene(sample device) error = %v, want execution diagnosis", err)
	}
}

func TestSceneServicePersistsMissingActionFailure(t *testing.T) {
	ctx := context.Background()
	db := setupSceneTestDB(t)
	service := NewSceneService(db, nil, NewDeviceService(db, nil, nil))

	scene := model.SmartScene{
		TenantCode:    defaultTenantCode,
		Name:          "待配置场景",
		SceneCode:     "pending-scene",
		Status:        "enabled",
		TriggerType:   "manual",
		ActionSummary: "等待配置设备动作",
	}
	if err := db.Create(&scene).Error; err != nil {
		t.Fatalf("Create(legacy pending scene) error = %v, want nil", err)
	}
	if _, err := service.ExecuteScene(ctx, scene.ID, SceneExecuteInput{ExecutedBy: "测试用户"}); err == nil {
		t.Fatalf("ExecuteScene(pending) error = nil, want failure")
	}

	var execution model.SmartSceneExecution
	if err := db.Where("scene_id = ?", scene.ID).First(&execution).Error; err != nil {
		t.Fatalf("First(failed execution) error = %v, want nil", err)
	}
	if execution.ResultStatus != "failed" || execution.DurationMS < 0 {
		t.Fatalf("failed execution = status %q duration %d, want failed and real non-negative duration", execution.ResultStatus, execution.DurationMS)
	}
	var savedScene model.SmartScene
	if err := db.First(&savedScene, scene.ID).Error; err != nil {
		t.Fatalf("First(failed scene) error = %v, want nil", err)
	}
	if savedScene.ExecuteCount != 1 || savedScene.LastExecutedAt == nil {
		t.Fatalf("failed scene = count %d last %v, want recorded attempt", savedScene.ExecuteCount, savedScene.LastExecutedAt)
	}
}
