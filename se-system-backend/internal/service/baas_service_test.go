package service

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupBaaSTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupBaaSTestDB() 打开数据库失败: %v", err)
	}

	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.BaaSCollection{},
		&model.BaaSRecord{},
		&model.BaaSObjectFile{},
		&model.BaaSScheduledTask{},
		&model.BaaSCloudFunction{},
		&model.Device{},
		&model.DeviceIntegrationEvent{},
		&model.DataCollectionRule{},
		&model.TelemetryPoint{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
	); err != nil {
		t.Fatalf("setupBaaSTestDB() 执行迁移失败: %v", err)
	}

	if err := db.Create(&model.Tenant{
		TenantCode:    defaultTenantCode,
		WorkspaceName: "样板间A工作空间",
		Status:        "active",
		IsCurrent:     true,
	}).Error; err != nil {
		t.Fatalf("setupBaaSTestDB() 写入默认工作空间失败: %v", err)
	}
	if err := db.Create(&model.Tenant{
		TenantCode:    "sample-room-b",
		WorkspaceName: "样板间B工作空间",
		Status:        "active",
	}).Error; err != nil {
		t.Fatalf("setupBaaSTestDB() 写入其它工作空间失败: %v", err)
	}

	return db
}

func TestBaaSDatabaseServiceTenantScopedCRUD(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	service := NewBaaSDatabaseService(db, nil, 10)

	collection, err := service.CreateCollection(ctx, BaaSCollectionInput{
		Name:           "环境数据",
		CollectionCode: "env-data",
		SchemaJSON:     `[{"field":"temperature","type":"number"}]`,
	})
	if err != nil {
		t.Fatalf("CreateCollection() error = %v, want nil", err)
	}
	if collection.TenantCode != defaultTenantCode {
		t.Errorf("CreateCollection() tenant = %q, want %q", collection.TenantCode, defaultTenantCode)
	}

	if err := db.Create(&model.BaaSCollection{
		TenantCode:     "sample-room-b",
		Name:           "其它工作空间集合",
		CollectionCode: "other-env-data",
		SchemaJSON:     "[]",
		StorageQuotaGB: 10,
	}).Error; err != nil {
		t.Fatalf("Create(other tenant collection) error = %v, want nil", err)
	}

	list, err := service.ListCollections(ctx, BaaSCollectionListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListCollections() error = %v, want nil", err)
	}
	if list.Total != 1 {
		t.Errorf("ListCollections() total = %d, want 1", list.Total)
	}

	record, err := service.CreateRecord(ctx, BaaSRecordInput{
		CollectionID: collection.ID,
		RecordKey:    "env-001",
		Title:        "客厅环境",
		Payload:      []byte(`{"temperature":24.6}`),
	})
	if err != nil {
		t.Fatalf("CreateRecord() error = %v, want nil", err)
	}
	if record.TenantCode != defaultTenantCode {
		t.Errorf("CreateRecord() tenant = %q, want %q", record.TenantCode, defaultTenantCode)
	}

	summary, err := service.GetSummary(ctx)
	if err != nil {
		t.Fatalf("GetSummary() error = %v, want nil", err)
	}
	if summary.RecordCount != 1 {
		t.Errorf("GetSummary() record count = %d, want 1", summary.RecordCount)
	}

	var otherCollection model.BaaSCollection
	if err := db.Where("tenant_code = ?", "sample-room-b").First(&otherCollection).Error; err != nil {
		t.Fatalf("First(other collection) error = %v, want nil", err)
	}
	if _, err := service.ListRecords(ctx, BaaSRecordListQuery{CollectionID: otherCollection.ID}); !IsAccessError(err) {
		t.Errorf("ListRecords(other tenant) error = %T %[1]v, want AccessError", err)
	}

	if err := service.DeleteRecord(ctx, record.ID, collection.ID); err != nil {
		t.Fatalf("DeleteRecord() error = %v, want nil", err)
	}
	summary, err = service.GetSummary(ctx)
	if err != nil {
		t.Fatalf("GetSummary(after delete) error = %v, want nil", err)
	}
	if summary.RecordCount != 0 {
		t.Errorf("GetSummary(after delete) record count = %d, want 0", summary.RecordCount)
	}
}

func TestBaaSSchedulerServiceTenantScopedExecution(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	deviceService := newTestControlledDeviceService(t, db)
	dataService := NewDataService(db, nil)
	sceneService := NewSceneService(db, nil)
	service := NewBaaSSchedulerService(db, nil, deviceService, dataService, sceneService)

	device := model.Device{
		TenantCode: defaultTenantCode,
		Name:       "测试灯光",
		ProductKey: "light-001",
		Category:   "light",
		Status:     "offline",
	}
	markTestControlledDevice(&device)
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(device) error = %v, want nil", err)
	}

	task, err := service.CreateTask(ctx, BaaSScheduledTaskInput{
		Name:            "灯光巡检",
		TaskCode:        "light-check",
		TaskType:        "device-control",
		Status:          "active",
		IntervalMinutes: 1,
		TargetValue:     "light-001",
		ActionValue:     "turn_on",
	})
	if err != nil {
		t.Fatalf("CreateTask() error = %v, want nil", err)
	}
	if task.TenantCode != defaultTenantCode {
		t.Errorf("CreateTask() tenant = %q, want %q", task.TenantCode, defaultTenantCode)
	}

	dueTime := time.Now().Add(-time.Minute)
	if err := db.Create(&model.BaaSScheduledTask{
		TenantCode:      "sample-room-b",
		Name:            "其它工作空间任务",
		TaskCode:        "other-light-check",
		TaskType:        "device-control",
		Status:          "active",
		IntervalMinutes: 1,
		TargetValue:     "light-other",
		ActionValue:     "turn_on",
		NextRunAt:       &dueTime,
	}).Error; err != nil {
		t.Fatalf("Create(other tenant task) error = %v, want nil", err)
	}

	list, err := service.ListTasks(ctx, BaaSScheduledTaskListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTasks() error = %v, want nil", err)
	}
	if list.Total != 1 {
		t.Errorf("ListTasks() total = %d, want 1", list.Total)
	}

	ranTask, err := service.RunTaskNow(ctx, task.ID)
	if err != nil {
		t.Fatalf("RunTaskNow() error = %v, want nil", err)
	}
	if ranTask.RunCount != 1 {
		t.Errorf("RunTaskNow() run count = %d, want 1", ranTask.RunCount)
	}
	if ranTask.LastStatus != "success" || !strings.Contains(ranTask.LastResult, "测试执行器已确认设备开启") {
		t.Errorf("RunTaskNow() = status %q result %q, want real successful device control", ranTask.LastStatus, ranTask.LastResult)
	}
	var controlledDevice model.Device
	if err := db.First(&controlledDevice, device.ID).Error; err != nil {
		t.Fatalf("First(controlled device) error = %v, want nil", err)
	}
	if controlledDevice.Status != "online" {
		t.Errorf("RunTaskNow() device status = %q, want online", controlledDevice.Status)
	}

	var otherTask model.BaaSScheduledTask
	if err := db.Where("tenant_code = ?", "sample-room-b").First(&otherTask).Error; err != nil {
		t.Fatalf("First(other task) error = %v, want nil", err)
	}
	if _, err := service.RunTaskNow(ctx, otherTask.ID); !IsAccessError(err) {
		t.Errorf("RunTaskNow(other tenant) error = %T %[1]v, want AccessError", err)
	}

	missingTargetInput := BaaSScheduledTaskInput{
		Name:            "缺失目标任务",
		TaskCode:        "missing-target",
		TaskType:        "device-control",
		Status:          "paused",
		IntervalMinutes: 1,
		TargetValue:     "missing-device",
		ActionValue:     "turn_on",
	}
	if _, err := service.CreateTask(ctx, missingTargetInput); err == nil {
		t.Fatalf("CreateTask(missing target) error = nil, want validation failure")
	}
	missingTargetTask := model.BaaSScheduledTask{
		TenantCode:      defaultTenantCode,
		Name:            missingTargetInput.Name,
		TaskCode:        missingTargetInput.TaskCode,
		TaskType:        missingTargetInput.TaskType,
		Status:          missingTargetInput.Status,
		IntervalMinutes: missingTargetInput.IntervalMinutes,
		TargetValue:     missingTargetInput.TargetValue,
		ActionValue:     missingTargetInput.ActionValue,
	}
	if err := db.Create(&missingTargetTask).Error; err != nil {
		t.Fatalf("Create(legacy missing target task) error = %v, want nil", err)
	}
	if _, err := service.RunTaskNow(ctx, missingTargetTask.ID); err == nil {
		t.Fatalf("RunTaskNow(missing target) error = nil, want failure")
	}
	var failedTask model.BaaSScheduledTask
	if err := db.First(&failedTask, missingTargetTask.ID).Error; err != nil {
		t.Fatalf("First(failed task) error = %v, want nil", err)
	}
	if failedTask.LastStatus != "failed" || !strings.Contains(failedTask.LastResult, "未找到目标设备") {
		t.Errorf("RunTaskNow(missing target) = status %q result %q, want persisted failure", failedTask.LastStatus, failedTask.LastResult)
	}

	// 把一个失败任务和一个成功任务同时设为到期，确认坏任务不会阻塞后续执行。
	dueTime = time.Now().Add(-time.Minute)
	if err := db.Model(&model.BaaSScheduledTask{}).
		Where("id IN ?", []uint{task.ID, missingTargetTask.ID}).
		Updates(map[string]any{"status": "active", "next_run_at": dueTime}).Error; err != nil {
		t.Fatalf("Update(due tasks) error = %v, want nil", err)
	}
	if err := db.Model(&model.Device{}).Where("id = ?", device.ID).Update("status", "offline").Error; err != nil {
		t.Fatalf("Update(device offline) error = %v, want nil", err)
	}
	if err := service.runDueTasks(ctx, time.Now()); err != nil {
		t.Fatalf("runDueTasks() error = %v, want nil", err)
	}
	var successfulDueTask model.BaaSScheduledTask
	if err := db.First(&successfulDueTask, task.ID).Error; err != nil {
		t.Fatalf("First(successful due task) error = %v, want nil", err)
	}
	if successfulDueTask.LastStatus != "success" || successfulDueTask.RunCount != 2 {
		t.Fatalf("runDueTasks(success) = status %q count %d, want success/2", successfulDueTask.LastStatus, successfulDueTask.RunCount)
	}
	if err := db.First(&failedTask, missingTargetTask.ID).Error; err != nil {
		t.Fatalf("First(failed due task) error = %v, want nil", err)
	}
	if failedTask.LastStatus != "failed" || failedTask.RunCount != 2 {
		t.Fatalf("runDueTasks(failure) = status %q count %d, want failed/2", failedTask.LastStatus, failedTask.RunCount)
	}
}

func TestBaaSSchedulerServiceDefaultsToPaused(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	deviceService := newTestControlledDeviceService(t, db)
	service := NewBaaSSchedulerService(db, nil, deviceService, nil, nil)

	device := model.Device{
		TenantCode: defaultTenantCode,
		Name:       "默认状态测试灯",
		ProductKey: "default-status-light",
		Category:   "light",
		Status:     "offline",
	}
	markTestControlledDevice(&device)
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(default status device) error = %v, want nil", err)
	}

	task, err := service.CreateTask(ctx, BaaSScheduledTaskInput{
		Name:            "默认暂停任务",
		TaskCode:        "default-paused-task",
		TaskType:        "device-control",
		IntervalMinutes: 1,
		TargetValue:     device.ProductKey,
		ActionValue:     "turn_on",
	})
	if err != nil {
		t.Fatalf("CreateTask(default status) error = %v, want nil", err)
	}
	if task.Status != "paused" {
		t.Errorf("CreateTask(default status) = %q, want paused", task.Status)
	}

	var stored model.BaaSScheduledTask
	if err := db.First(&stored, task.ID).Error; err != nil {
		t.Fatalf("First(default status task) error = %v, want nil", err)
	}
	if stored.NextRunAt != nil {
		t.Errorf("CreateTask(default status) next run = %v, want nil", stored.NextRunAt)
	}
}

func TestBaaSSchedulerServiceRejectsSampleDeviceWithoutExecutionDriver(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	service := NewBaaSSchedulerService(db, nil, NewDeviceService(db, nil, nil), nil, nil)
	device := model.Device{
		TenantCode:       defaultTenantCode,
		Name:             "平台样例灯",
		ProductKey:       "sample-scheduler-light",
		Category:         "light",
		Status:           "online",
		GatewayCode:      "gateway-room-a-main",
		ProtocolType:     "mqtt",
		SourceType:       "mqtt_core",
		ExternalDeviceID: "sample-scheduler-light-entity",
	}
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(sample scheduler device) error = %v, want nil", err)
	}

	_, err := service.CreateTask(ctx, BaaSScheduledTaskInput{
		Name:            "非法样例控制任务",
		TaskCode:        "sample-device-control-task",
		TaskType:        "device-control",
		Status:          "active",
		IntervalMinutes: 1,
		TargetValue:     device.ProductKey,
		ActionValue:     "turn_on",
	})
	if err == nil || !strings.Contains(err.Error(), "不可执行") {
		t.Fatalf("CreateTask(sample device) error = %v, want execution diagnosis", err)
	}
}

func TestBaaSStorageServiceTenantScopedListAndSummary(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	service := NewBaaSStorageService(db, nil, nil, 50)

	if err := db.Create(&model.BaaSObjectFile{
		TenantCode:  defaultTenantCode,
		BucketName:  "smart-home-assets",
		FileName:    "manual.txt",
		StoredName:  "manual.txt",
		ContentType: "text/plain",
		Category:    "document",
		SizeBytes:   128,
		StoragePath: defaultTenantCode + "/seed/manual.txt",
		UploadedBy:  "测试用户",
	}).Error; err != nil {
		t.Fatalf("Create(current tenant file) error = %v, want nil", err)
	}
	if err := db.Create(&model.BaaSObjectFile{
		TenantCode:  "sample-room-b",
		BucketName:  "smart-home-assets",
		FileName:    "other.txt",
		StoredName:  "other.txt",
		ContentType: "text/plain",
		Category:    "document",
		SizeBytes:   256,
		StoragePath: "sample-room-b/seed/other.txt",
		UploadedBy:  "测试用户",
	}).Error; err != nil {
		t.Fatalf("Create(other tenant file) error = %v, want nil", err)
	}

	list, err := service.ListFiles(ctx, BaaSObjectFileListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListFiles() error = %v, want nil", err)
	}
	if list.Total != 1 {
		t.Errorf("ListFiles() total = %d, want 1", list.Total)
	}
	if got := list.Items[0].TenantCode; got != defaultTenantCode {
		t.Errorf("ListFiles() tenant = %q, want %q", got, defaultTenantCode)
	}

	summary, err := service.GetSummary(ctx)
	if err != nil {
		t.Fatalf("GetSummary() error = %v, want nil", err)
	}
	if summary.FileCount != 1 || summary.UsedStorageBytes != 128 {
		t.Errorf("GetSummary() = count %d bytes %d, want count 1 bytes 128", summary.FileCount, summary.UsedStorageBytes)
	}
	if summary.StorageAvailable || summary.StorageStatusMessage != "对象存储客户端未配置" {
		t.Errorf("GetSummary() storage status = %t/%q, want unavailable diagnosis", summary.StorageAvailable, summary.StorageStatusMessage)
	}
}

func TestBaaSFunctionServiceExecutionSecurity(t *testing.T) {
	ctx := context.Background()
	db := setupBaaSTestDB(t)
	service := NewBaaSFunctionService(db, nil)

	nodeFunction, err := service.CreateFunction(ctx, BaaSFunctionInput{
		Name:           "设备汇总",
		FunctionCode:   "device-summary",
		Runtime:        "nodejs",
		Status:         "active",
		TriggerType:    "http",
		TimeoutSeconds: 5,
		EntryHandler:   "handler",
		SourceCode:     `exports.handler = async (payload, context) => ({requestId: context.requestId, total: payload.items.length});`,
	})
	if err != nil {
		t.Fatalf("CreateFunction(node) error = %v, want nil", err)
	}
	if nodeFunction.LastRunAt != "" {
		t.Errorf("CreateFunction(node).LastRunAt = %q, want empty before first execution", nodeFunction.LastRunAt)
	}
	result, err := service.RunFunction(ctx, nodeFunction.ID, BaaSFunctionRunInput{PayloadJSON: `{"items":[1,2,3]}`})
	if err != nil {
		t.Fatalf("RunFunction(node) error = %v, want nil", err)
	}
	if !strings.Contains(result.Output, `"total": 3`) {
		t.Errorf("RunFunction(node) output = %q, want total 3", result.Output)
	}
	var executedFunction model.BaaSCloudFunction
	if err := db.First(&executedFunction, nodeFunction.ID).Error; err != nil {
		t.Fatalf("First(executed node function) error = %v, want nil", err)
	}
	if executedFunction.LastRunAt == nil {
		t.Errorf("RunFunction(node).LastRunAt = nil, want execution timestamp")
	}

	pythonFunction, err := service.CreateFunction(ctx, BaaSFunctionInput{
		Name:           "能源汇总",
		FunctionCode:   "energy-summary",
		Runtime:        "python",
		Status:         "active",
		TriggerType:    "schedule",
		TimeoutSeconds: 5,
		EntryHandler:   "handler",
		SourceCode:     `def handler(payload, context): return {"total": sum(payload.get("items", [])), "trigger": context.get("triggerType")}`,
	})
	if err != nil {
		t.Fatalf("CreateFunction(python) error = %v, want nil", err)
	}
	result, err = service.RunFunction(ctx, pythonFunction.ID, BaaSFunctionRunInput{PayloadJSON: `{"items":[1,2,3]}`})
	if err != nil {
		t.Fatalf("RunFunction(python) error = %v, want nil", err)
	}
	if !strings.Contains(result.Output, `"total": 6`) {
		t.Errorf("RunFunction(python) output = %q, want total 6", result.Output)
	}

	if _, err := service.CreateFunction(ctx, BaaSFunctionInput{
		Name:           "危险函数",
		FunctionCode:   "dangerous-function",
		Runtime:        "nodejs",
		Status:         "active",
		TriggerType:    "http",
		TimeoutSeconds: 5,
		EntryHandler:   "handler",
		SourceCode:     `const fs = require("fs"); exports.handler = () => fs.readdirSync(".");`,
	}); err == nil {
		t.Errorf("CreateFunction(dangerous) error = nil, want security error")
	}

	timeoutFunction, err := service.CreateFunction(ctx, BaaSFunctionInput{
		Name:           "超时函数",
		FunctionCode:   "timeout-function",
		Runtime:        "nodejs",
		Status:         "active",
		TriggerType:    "http",
		TimeoutSeconds: 1,
		EntryHandler:   "handler",
		SourceCode:     `exports.handler = async () => new Promise((resolve) => setTimeout(() => resolve({ok: true}), 2000));`,
	})
	if err != nil {
		t.Fatalf("CreateFunction(timeout) error = %v, want nil", err)
	}
	if _, err := service.RunFunction(ctx, timeoutFunction.ID, BaaSFunctionRunInput{PayloadJSON: `{}`}); err == nil {
		t.Errorf("RunFunction(timeout) error = nil, want timeout error")
	}

	if err := db.Create(&model.BaaSCloudFunction{
		TenantCode:     "sample-room-b",
		Name:           "其它工作空间函数",
		FunctionCode:   "other-function",
		Runtime:        "nodejs",
		Status:         "active",
		TriggerType:    "http",
		TimeoutSeconds: 5,
		EntryHandler:   "handler",
		SourceCode:     `exports.handler = async () => ({ok: true});`,
		CreatedBy:      "测试",
	}).Error; err != nil {
		t.Fatalf("Create(other function) error = %v, want nil", err)
	}
	var otherFunction model.BaaSCloudFunction
	if err := db.Where("tenant_code = ?", "sample-room-b").First(&otherFunction).Error; err != nil {
		t.Fatalf("First(other function) error = %v, want nil", err)
	}
	if _, err := service.RunFunction(ctx, otherFunction.ID, BaaSFunctionRunInput{PayloadJSON: `{}`}); !IsAccessError(err) {
		t.Errorf("RunFunction(other tenant) error = %T %[1]v, want AccessError", err)
	}
}

func TestBaaSDeployServiceExportsMinIOAndRuntime(t *testing.T) {
	service := NewBaaSDeployService(config.Config{
		BaaS: config.BaaSConfig{
			DatabaseCapacityGB:      10,
			ObjectStorageCapacityGB: 50,
			MinIO: config.MinIOConfig{
				Endpoint:  "127.0.0.1:9000",
				AccessKey: "minioadmin",
				SecretKey: "change_me",
			},
		},
		MySQL: config.MySQLConfig{
			Host:   "mysql",
			Port:   3306,
			User:   "root",
			DBName: "smart_home_system",
		},
		Redis: config.RedisConfig{Addr: "redis:6379"},
	})

	profiles, err := service.GetProfiles(context.Background())
	if err != nil {
		t.Fatalf("GetProfiles() error = %v, want nil", err)
	}
	if !strings.Contains(profiles.Local.ComposeYAML, "minio:") {
		t.Errorf("GetProfiles() compose = %q, want MinIO service", profiles.Local.ComposeYAML)
	}
	hasRuntime := false
	for _, item := range profiles.Local.Services {
		if item.Code == "function-runtime" {
			hasRuntime = true
		}
	}
	if !hasRuntime {
		t.Errorf("GetProfiles() services missing function-runtime")
	}

	envContent, contentType, filename, err := service.ExportProfileContent(context.Background(), "local", "env")
	if err != nil {
		t.Fatalf("ExportProfileContent(local env) error = %v, want nil", err)
	}
	if contentType != "text/plain" || filename != "baas-local.env" {
		t.Errorf("ExportProfileContent(local env) contentType/filename = %q/%q, want text/plain/baas-local.env", contentType, filename)
	}
	if !strings.Contains(envContent, "SHS_BAAS_MINIO_ENDPOINT") {
		t.Errorf("ExportProfileContent(local env) = %q, want MinIO endpoint", envContent)
	}
	for _, expected := range []string{"SHS_MYSQL_HOST=mysql", "SHS_MYSQL_PORT=3306", "SHS_REDIS_ADDR=redis:6379", "SHS_BAAS_MINIO_ENDPOINT=minio:9000", "MYSQL_ROOT_PASSWORD=change_me", "MINIO_ROOT_PASSWORD=change_me"} {
		if !strings.Contains(envContent, expected) {
			t.Errorf("ExportProfileContent(local env) = %q, want %q", envContent, expected)
		}
	}
	if strings.Contains(envContent, "13306") || strings.Contains(envContent, "19000") {
		t.Errorf("ExportProfileContent(local env) must not leak runtime tunnel ports: %q", envContent)
	}
	if strings.Count(profiles.Local.ComposeYAML, "./baas-local.env") != 3 {
		t.Errorf("GetProfiles() compose = %q, want matching exported env filename", profiles.Local.ComposeYAML)
	}
	if profiles.Local.StartCommand != "docker compose -f baas-local-compose.yaml up -d" {
		t.Errorf("GetProfiles() start command = %q, want exported compose filename", profiles.Local.StartCommand)
	}
}
