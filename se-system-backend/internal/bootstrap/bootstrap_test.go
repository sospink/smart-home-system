package bootstrap

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestCleanupLegacyBaaSSampleDataAndReconcileCounts(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开 BaaS 初始化清理测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.BaaSCollection{}, &model.BaaSRecord{}, &model.BaaSObjectFile{}); err != nil {
		t.Fatalf("迁移 BaaS 初始化清理测试表失败: %v", err)
	}

	collection := model.BaaSCollection{TenantCode: defaultTenantCode, Name: "设备遥测数据", CollectionCode: "device-telemetry", SchemaJSON: "[]", RecordCount: 99}
	if err := db.Create(&collection).Error; err != nil {
		t.Fatalf("写入 BaaS 测试集合失败: %v", err)
	}
	records := []model.BaaSRecord{
		{TenantCode: defaultTenantCode, CollectionID: collection.ID, RecordKey: "living-room-telemetry", Title: "旧初始化记录", PayloadJSON: `{"device_code":"env-living-room-01","temperature":24.6,"humidity":48,"reported_at":"2026-04-13T10:00:00+08:00"}`},
		{TenantCode: defaultTenantCode, CollectionID: collection.ID, RecordKey: "user-record", Title: "用户记录", PayloadJSON: `{"value":1}`},
	}
	if err := db.Create(&records).Error; err != nil {
		t.Fatalf("写入 BaaS 测试记录失败: %v", err)
	}
	legacyFile := model.BaaSObjectFile{TenantCode: defaultTenantCode, BucketName: "smart-home-assets", FileName: "device-manual.txt", StoredName: "device-manual-seed.txt", StoragePath: defaultTenantCode + "/seed/device-manual-seed.txt"}
	userFile := model.BaaSObjectFile{TenantCode: defaultTenantCode, BucketName: "user-assets", FileName: "user.txt", StoredName: "user.txt", StoragePath: defaultTenantCode + "/upload/user.txt"}
	if err := db.Create(&[]model.BaaSObjectFile{legacyFile, userFile}).Error; err != nil {
		t.Fatalf("写入 BaaS 测试文件失败: %v", err)
	}

	if err := cleanupLegacyBaaSSampleData(db, nil); err != nil {
		t.Fatalf("清理 BaaS 旧初始化数据失败: %v", err)
	}
	if err := reconcileBaaSCollectionRecordCounts(db); err != nil {
		t.Fatalf("校准 BaaS 集合记录数失败: %v", err)
	}

	var recordCount int64
	if err := db.Model(&model.BaaSRecord{}).Count(&recordCount).Error; err != nil {
		t.Fatalf("统计 BaaS 清理后记录失败: %v", err)
	}
	var fileCount int64
	if err := db.Model(&model.BaaSObjectFile{}).Count(&fileCount).Error; err != nil {
		t.Fatalf("统计 BaaS 清理后文件失败: %v", err)
	}
	if err := db.First(&collection, collection.ID).Error; err != nil {
		t.Fatalf("查询 BaaS 清理后集合失败: %v", err)
	}
	if recordCount != 1 || fileCount != 1 || collection.RecordCount != 1 {
		t.Fatalf("BaaS 清理结果 = 记录 %d / 文件 %d / 集合计数 %d，期望均为 1", recordCount, fileCount, collection.RecordCount)
	}
	if err := db.WithContext(context.Background()).Where("record_key = ?", "user-record").First(&model.BaaSRecord{}).Error; err != nil {
		t.Fatalf("用户创建记录不应被清理: %v", err)
	}
}

func TestMigrateAppProjectTenantScopeAllowsSameCodeAcrossWorkspaces(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开应用项目索引迁移测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.AppProject{}); err != nil {
		t.Fatalf("迁移应用项目测试表失败: %v", err)
	}
	if err := db.Migrator().DropIndex(&model.AppProject{}, "uk_app_project_tenant_code"); err != nil {
		t.Fatalf("删除应用项目联合索引测试前置失败: %v", err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX idx_app_projects_project_code ON app_projects(project_code)").Error; err != nil {
		t.Fatalf("创建应用项目旧全局唯一索引失败: %v", err)
	}

	first := model.AppProject{
		TenantCode: "workspace-a", Name: "工作空间 A 项目", ProjectCode: "shared-project-code",
		TargetType: "Web", Status: "draft", OwnerName: "测试用户",
	}
	if err := db.Create(&first).Error; err != nil {
		t.Fatalf("写入首个应用项目失败: %v", err)
	}
	beforeMigration := model.AppProject{
		TenantCode: "workspace-b", Name: "迁移前工作空间 B 项目", ProjectCode: first.ProjectCode,
		TargetType: "Web", Status: "draft", OwnerName: "测试用户",
	}
	if err := db.Create(&beforeMigration).Error; err == nil {
		t.Fatal("旧全局唯一索引允许跨工作空间同编码项目，测试前置条件不成立")
	}

	if err := migrateAppProjectTenantScope(db); err != nil {
		t.Fatalf("迁移应用项目租户联合唯一索引失败: %v", err)
	}
	second := model.AppProject{
		TenantCode: "workspace-b", Name: "工作空间 B 项目", ProjectCode: first.ProjectCode,
		TargetType: "H5", Status: "draft", OwnerName: "测试用户",
	}
	if err := db.Create(&second).Error; err != nil {
		t.Fatalf("联合索引迁移后跨工作空间同编码项目创建失败: %v", err)
	}
	sameWorkspaceDuplicate := model.AppProject{
		TenantCode: first.TenantCode, Name: "工作空间 A 重复项目", ProjectCode: first.ProjectCode,
		TargetType: "H5", Status: "draft", OwnerName: "测试用户",
	}
	if err := db.Create(&sameWorkspaceDuplicate).Error; err == nil {
		t.Fatal("联合索引迁移后同工作空间重复项目编码创建成功，期望唯一约束错误")
	}
}

func TestCleanupLegacyAppDeliverySamples(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开应用交付初始化清理测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.AppProject{}, &model.AppProjectVersion{}, &model.AppPackage{}, &model.AppRelease{}); err != nil {
		t.Fatalf("迁移应用交付初始化清理测试表失败: %v", err)
	}

	project := model.AppProject{TenantCode: defaultTenantCode, Name: "测试项目", ProjectCode: "test-project", TargetType: "Web", Status: "draft", OwnerName: "测试用户"}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("写入应用交付测试项目失败: %v", err)
	}
	legacyPackage := model.AppPackage{TenantCode: defaultTenantCode, ProjectID: project.ID, PackageCode: "pkg-lighting-control-demo-init", PackageName: "旧初始化包", SourceVersion: "v1.0.0", TargetType: "H5", Status: "success", CreatedBy: "系统"}
	userPackage := model.AppPackage{TenantCode: defaultTenantCode, ProjectID: project.ID, PackageCode: "pkg-user-created", PackageName: "用户打包", SourceVersion: "v1.0.1", TargetType: "Web", Status: "success", CreatedBy: "测试用户"}
	if err := db.Create(&legacyPackage).Error; err != nil {
		t.Fatalf("写入旧初始化打包测试记录失败: %v", err)
	}
	if err := db.Create(&userPackage).Error; err != nil {
		t.Fatalf("写入用户打包测试记录失败: %v", err)
	}
	legacyRelease := model.AppRelease{TenantCode: defaultTenantCode, ProjectID: project.ID, PackageID: &legacyPackage.ID, ReleaseCode: "rel-lighting-control-demo-init", ReleaseName: "旧初始化发布", PublishTarget: "cloud", Environment: "production", Status: "success", SourceVersion: "v1.0.0", PublishedBy: "系统"}
	userRelease := model.AppRelease{TenantCode: defaultTenantCode, ProjectID: project.ID, PackageID: &userPackage.ID, ReleaseCode: "rel-user-created", ReleaseName: "用户发布", PublishTarget: "local", Environment: "production", Status: "success", SourceVersion: "v1.0.1", AccessURL: "http://example.test/h5/rel-user-created", PublishedBy: "测试用户"}
	if err := db.Create(&legacyRelease).Error; err != nil {
		t.Fatalf("写入旧初始化发布测试记录失败: %v", err)
	}
	if err := db.Create(&userRelease).Error; err != nil {
		t.Fatalf("写入用户发布测试记录失败: %v", err)
	}

	if err := cleanupLegacyAppDeliverySamples(db); err != nil {
		t.Fatalf("清理应用交付旧初始化数据失败: %v", err)
	}
	if err := reconcileAppPackagePreviewURLs(db); err != nil {
		t.Fatalf("校准应用打包预览地址失败: %v", err)
	}

	var packageCount int64
	if err := db.Model(&model.AppPackage{}).Count(&packageCount).Error; err != nil {
		t.Fatalf("统计清理后打包记录失败: %v", err)
	}
	var releaseCount int64
	if err := db.Model(&model.AppRelease{}).Count(&releaseCount).Error; err != nil {
		t.Fatalf("统计清理后发布记录失败: %v", err)
	}
	if packageCount != 1 || releaseCount != 1 {
		t.Fatalf("应用交付清理结果 = 打包 %d / 发布 %d，期望均为 1", packageCount, releaseCount)
	}
	if err := db.Where("package_code = ?", userPackage.PackageCode).First(&model.AppPackage{}).Error; err != nil {
		t.Fatalf("用户真实打包记录不应被清理: %v", err)
	}
	var storedUserPackage model.AppPackage
	if err := db.Where("package_code = ?", userPackage.PackageCode).First(&storedUserPackage).Error; err != nil {
		t.Fatalf("查询用户真实打包记录失败: %v", err)
	}
	if storedUserPackage.PreviewURL != userRelease.AccessURL || storedUserPackage.QRContent != userRelease.AccessURL {
		t.Fatalf("用户打包预览地址 = %q / %q，期望 %q", storedUserPackage.PreviewURL, storedUserPackage.QRContent, userRelease.AccessURL)
	}
	if err := db.Where("release_code = ?", userRelease.ReleaseCode).First(&model.AppRelease{}).Error; err != nil {
		t.Fatalf("用户真实发布记录不应被清理: %v", err)
	}
}

func TestAppManagementStatusDefaultsDoNotCreateSuccessRecords(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开应用交付默认状态测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.AppProject{}, &model.AppProjectVersion{}, &model.AppPackage{}, &model.AppRelease{}); err != nil {
		t.Fatalf("迁移应用交付默认状态测试表失败: %v", err)
	}

	project := model.AppProject{TenantCode: defaultTenantCode, Name: "状态默认值项目", ProjectCode: "status-default-project", TargetType: "H5", Status: "draft", OwnerName: "测试用户"}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("写入应用交付默认状态测试项目失败: %v", err)
	}
	appPackage := model.AppPackage{TenantCode: defaultTenantCode, ProjectID: project.ID, PackageCode: "pkg-status-default", PackageName: "状态默认值打包", SourceVersion: "v1.0.0", TargetType: "H5", CreatedBy: "测试用户"}
	if err := db.Create(&appPackage).Error; err != nil {
		t.Fatalf("写入默认状态打包记录失败: %v", err)
	}
	appRelease := model.AppRelease{TenantCode: defaultTenantCode, ProjectID: project.ID, PackageID: &appPackage.ID, ReleaseCode: "rel-status-default", ReleaseName: "状态默认值发布", PublishTarget: "cloud", Environment: "production", SourceVersion: "v1.0.0", PublishedBy: "测试用户"}
	if err := db.Create(&appRelease).Error; err != nil {
		t.Fatalf("写入默认状态发布记录失败: %v", err)
	}

	if appPackage.Status != "packing" {
		t.Fatalf("打包默认状态 = %q，期望 packing", appPackage.Status)
	}
	if appRelease.Status != "publishing" {
		t.Fatalf("发布默认状态 = %q，期望 publishing", appRelease.Status)
	}
}

func TestAutomationStatusDefaultsRequireExplicitActivation(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开自动化默认状态测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.SmartScene{},
		&model.SmartSceneExecution{},
		&model.BaaSScheduledTask{},
		&model.DataCollectionRule{},
	); err != nil {
		t.Fatalf("迁移自动化默认状态测试表失败: %v", err)
	}

	scene := model.SmartScene{TenantCode: defaultTenantCode, Name: "默认状态场景", SceneCode: "default-status-scene", ActionSummary: "等待显式启用"}
	if err := db.Create(&scene).Error; err != nil {
		t.Fatalf("写入默认状态场景失败: %v", err)
	}
	execution := model.SmartSceneExecution{TenantCode: defaultTenantCode, SceneID: scene.ID, SceneCode: scene.SceneCode}
	if err := db.Create(&execution).Error; err != nil {
		t.Fatalf("写入默认状态场景执行记录失败: %v", err)
	}
	task := model.BaaSScheduledTask{TenantCode: defaultTenantCode, Name: "默认状态任务", TaskCode: "default-status-task", TaskType: "device-control"}
	if err := db.Create(&task).Error; err != nil {
		t.Fatalf("写入默认状态定时任务失败: %v", err)
	}
	rule := model.DataCollectionRule{Name: "默认状态采集规则", RuleCode: "default-status-rule", SourceType: "status", TenantCode: defaultTenantCode}
	if err := db.Create(&rule).Error; err != nil {
		t.Fatalf("写入默认状态采集规则失败: %v", err)
	}

	if scene.Status != "disabled" {
		t.Errorf("场景数据库默认状态 = %q，期望 disabled", scene.Status)
	}
	if execution.ResultStatus != "pending" {
		t.Errorf("场景执行数据库默认状态 = %q，期望 pending", execution.ResultStatus)
	}
	if task.Status != "paused" || task.NextRunAt != nil {
		t.Errorf("定时任务数据库默认状态 = %q / 下次执行 %v，期望 paused / nil", task.Status, task.NextRunAt)
	}
	if rule.Status != "disabled" {
		t.Errorf("采集规则数据库默认状态 = %q，期望 disabled", rule.Status)
	}
}

func TestAutomationSeedsPreserveUserConfiguration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开自动化初始化保护测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Device{}, &model.BaaSScheduledTask{}, &model.DataCollectionRule{}); err != nil {
		t.Fatalf("迁移自动化初始化保护测试表失败: %v", err)
	}

	devices := []model.Device{
		{Name: "客厅主灯", ProductKey: "light-living-room-001", Category: "light", TenantCode: defaultTenantCode},
		{Name: "玄关门锁", ProductKey: "lock-entry-001", Category: "door_lock", TenantCode: defaultTenantCode},
		{Name: "卧室空调", ProductKey: "ac-bedroom-001", Category: "air_conditioner", TenantCode: "sample-room-b"},
		{Name: "书房环境传感器", ProductKey: "sensor-study-001", Category: "sensor", TenantCode: "sample-room-b"},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("写入自动化初始化保护测试设备失败: %v", err)
	}
	if err := seedBaaSScheduledTasks(db); err != nil {
		t.Fatalf("首次初始化定时任务失败: %v", err)
	}
	if err := seedDataCollectionRules(db); err != nil {
		t.Fatalf("首次初始化采集规则失败: %v", err)
	}

	var task model.BaaSScheduledTask
	if err := db.Where("tenant_code = ? AND task_code = ?", defaultTenantCode, "living-room-light-check").First(&task).Error; err != nil {
		t.Fatalf("查询初始化定时任务失败: %v", err)
	}
	if task.Status != "paused" {
		t.Fatalf("初始化定时任务状态 = %q，期望 paused", task.Status)
	}
	var rule model.DataCollectionRule
	if err := db.Where("tenant_code = ? AND rule_code = ?", defaultTenantCode, "device-status-collect").First(&rule).Error; err != nil {
		t.Fatalf("查询初始化采集规则失败: %v", err)
	}
	if rule.Status != "disabled" {
		t.Fatalf("初始化采集规则状态 = %q，期望 disabled", rule.Status)
	}

	nextRunAt := time.Now().Add(time.Hour).Truncate(time.Second)
	if err := db.Model(&task).Updates(map[string]any{
		"status":           "active",
		"interval_minutes": 17,
		"next_run_at":      &nextRunAt,
	}).Error; err != nil {
		t.Fatalf("修改定时任务用户配置失败: %v", err)
	}
	if err := db.Model(&rule).Updates(map[string]any{
		"status":           "active",
		"interval_seconds": 37,
	}).Error; err != nil {
		t.Fatalf("修改采集规则用户配置失败: %v", err)
	}

	if err := seedBaaSScheduledTasks(db); err != nil {
		t.Fatalf("重复初始化定时任务失败: %v", err)
	}
	if err := seedDataCollectionRules(db); err != nil {
		t.Fatalf("重复初始化采集规则失败: %v", err)
	}
	if err := db.First(&task, task.ID).Error; err != nil {
		t.Fatalf("复查定时任务用户配置失败: %v", err)
	}
	if task.Status != "active" || task.IntervalMinutes != 17 || task.NextRunAt == nil {
		t.Errorf("重复初始化后定时任务 = 状态 %q / 间隔 %d / 下次 %v，期望保留 active / 17 / 非空", task.Status, task.IntervalMinutes, task.NextRunAt)
	}
	if err := db.First(&rule, rule.ID).Error; err != nil {
		t.Fatalf("复查采集规则用户配置失败: %v", err)
	}
	if rule.Status != "active" || rule.IntervalSeconds != 37 {
		t.Errorf("重复初始化后采集规则 = 状态 %q / 间隔 %d，期望保留 active / 37", rule.Status, rule.IntervalSeconds)
	}
}

func TestIdentitySeedsPreserveUserConfiguration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开身份初始化保护测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Tenant{}, &model.Role{}, &model.User{}); err != nil {
		t.Fatalf("迁移身份初始化保护测试表失败: %v", err)
	}

	bootstrapConfig := config.BootstrapConfig{
		AdminUsername:    "admin",
		AdminPassword:    "bootstrap-password",
		AdminDisplayName: "系统管理员",
	}
	if err := seedTenants(db); err != nil {
		t.Fatalf("首次初始化工作空间失败: %v", err)
	}
	if err := seedRoles(db); err != nil {
		t.Fatalf("首次初始化角色失败: %v", err)
	}
	if err := seedAdminUser(db, bootstrapConfig); err != nil {
		t.Fatalf("首次初始化管理员失败: %v", err)
	}
	if err := seedDemoUsers(db); err != nil {
		t.Fatalf("首次初始化示例账号失败: %v", err)
	}

	var tenant model.Tenant
	if err := db.Where("tenant_code = ?", defaultTenantCode).First(&tenant).Error; err != nil {
		t.Fatalf("查询初始化工作空间失败: %v", err)
	}
	if err := db.Model(&tenant).Updates(map[string]any{
		"name":           "用户维护项目组",
		"workspace_name": "用户维护工作空间",
		"status":         "disabled",
		"owner_name":     "用户负责人",
		"member_count":   27,
		"project_count":  9,
		"description":    "用户维护的工作空间说明",
		"is_current":     false,
	}).Error; err != nil {
		t.Fatalf("修改工作空间用户配置失败: %v", err)
	}

	var role model.Role
	if err := db.Where("tenant_code = ? AND code = ?", defaultTenantCode, "admin").First(&role).Error; err != nil {
		t.Fatalf("查询初始化角色失败: %v", err)
	}
	if err := db.Model(&role).Updates(map[string]any{
		"name":             "用户维护管理员",
		"description":      "用户维护的角色说明",
		"permission_codes": "device.view,audit.view",
	}).Error; err != nil {
		t.Fatalf("修改角色用户配置失败: %v", err)
	}

	adminPasswordHash, err := auth.HashPassword("user-admin-password")
	if err != nil {
		t.Fatalf("生成管理员测试密码失败: %v", err)
	}
	var adminUser model.User
	if err := db.Where("username = ?", "admin").First(&adminUser).Error; err != nil {
		t.Fatalf("查询初始化管理员失败: %v", err)
	}
	if err := db.Model(&adminUser).Updates(map[string]any{
		"display_name":  "用户维护管理员",
		"email":         "user-admin@example.test",
		"password_hash": adminPasswordHash,
		"status":        "disabled",
	}).Error; err != nil {
		t.Fatalf("修改管理员用户配置失败: %v", err)
	}

	demoPasswordHash, err := auth.HashPassword("user-demo-password")
	if err != nil {
		t.Fatalf("生成示例账号测试密码失败: %v", err)
	}
	var demoUser model.User
	if err := db.Where("username = ?", "developer-demo").First(&demoUser).Error; err != nil {
		t.Fatalf("查询初始化示例账号失败: %v", err)
	}
	if err := db.Model(&demoUser).Updates(map[string]any{
		"display_name":  "用户维护开发账号",
		"email":         "user-developer@example.test",
		"password_hash": demoPasswordHash,
		"status":        "disabled",
	}).Error; err != nil {
		t.Fatalf("修改示例账号用户配置失败: %v", err)
	}

	if err := seedTenants(db); err != nil {
		t.Fatalf("重复初始化工作空间失败: %v", err)
	}
	if err := seedRoles(db); err != nil {
		t.Fatalf("重复初始化角色失败: %v", err)
	}
	if err := seedAdminUser(db, bootstrapConfig); err != nil {
		t.Fatalf("重复初始化管理员失败: %v", err)
	}
	if err := seedDemoUsers(db); err != nil {
		t.Fatalf("重复初始化示例账号失败: %v", err)
	}

	if err := db.First(&tenant, tenant.ID).Error; err != nil {
		t.Fatalf("复查工作空间用户配置失败: %v", err)
	}
	if tenant.Name != "用户维护项目组" || tenant.WorkspaceName != "用户维护工作空间" || tenant.Status != "disabled" || tenant.OwnerName != "用户负责人" || tenant.MemberCount != 27 || tenant.ProjectCount != 9 || tenant.Description != "用户维护的工作空间说明" || tenant.IsCurrent {
		t.Errorf("重复初始化后工作空间被覆盖: %+v", tenant)
	}
	if err := db.First(&role, role.ID).Error; err != nil {
		t.Fatalf("复查角色用户配置失败: %v", err)
	}
	if role.Name != "用户维护管理员" || role.Description != "用户维护的角色说明" || role.PermissionCodes != "device.view,audit.view" {
		t.Errorf("重复初始化后角色被覆盖: %+v", role)
	}
	if err := db.First(&adminUser, adminUser.ID).Error; err != nil {
		t.Fatalf("复查管理员用户配置失败: %v", err)
	}
	if adminUser.DisplayName != "用户维护管理员" || adminUser.Email != "user-admin@example.test" || adminUser.Status != "disabled" || !auth.ComparePassword(adminUser.PasswordHash, "user-admin-password") {
		t.Errorf("重复初始化后管理员被覆盖: %+v", adminUser)
	}
	if err := db.First(&demoUser, demoUser.ID).Error; err != nil {
		t.Fatalf("复查示例账号用户配置失败: %v", err)
	}
	if demoUser.DisplayName != "用户维护开发账号" || demoUser.Email != "user-developer@example.test" || demoUser.Status != "disabled" || !auth.ComparePassword(demoUser.PasswordHash, "user-demo-password") {
		t.Errorf("重复初始化后示例账号被覆盖: %+v", demoUser)
	}
}

func TestBusinessSeedsPreserveEditableDefinitions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开业务初始化保护测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Device{},
		&model.DeviceGateway{},
		&model.DeviceModelDefinition{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
		&model.BaaSCollection{},
		&model.BaaSRecord{},
		&model.BaaSCloudFunction{},
	); err != nil {
		t.Fatalf("迁移业务初始化保护测试表失败: %v", err)
	}

	if err := seedDevices(db); err != nil {
		t.Fatalf("首次初始化设备失败: %v", err)
	}
	if err := seedDeviceGateway(db); err != nil {
		t.Fatalf("首次初始化网关失败: %v", err)
	}
	if err := seedDeviceModels(db); err != nil {
		t.Fatalf("首次初始化设备模型失败: %v", err)
	}
	if err := seedSmartScenes(db); err != nil {
		t.Fatalf("首次初始化场景失败: %v", err)
	}
	if err := seedBaaSCollections(db, 10); err != nil {
		t.Fatalf("首次初始化 BaaS 集合失败: %v", err)
	}
	if err := seedBaaSCloudFunctions(db); err != nil {
		t.Fatalf("首次初始化云函数失败: %v", err)
	}

	var device model.Device
	if err := db.Where("product_key = ?", "light-living-room-001").First(&device).Error; err != nil {
		t.Fatalf("查询初始化设备失败: %v", err)
	}
	if err := db.Model(&device).Updates(map[string]any{
		"name":        "用户维护灯具",
		"status":      "disabled",
		"group_name":  "用户分组",
		"tags":        "用户标签",
		"description": "用户维护的设备说明",
	}).Error; err != nil {
		t.Fatalf("修改设备用户配置失败: %v", err)
	}

	var gateway model.DeviceGateway
	if err := db.Where("tenant_code = ? AND gateway_code = ?", defaultTenantCode, "gateway-room-a-main").First(&gateway).Error; err != nil {
		t.Fatalf("查询初始化网关失败: %v", err)
	}
	if err := db.Model(&gateway).Updates(map[string]any{
		"name":        "用户维护网关",
		"status":      "disabled",
		"host":        "192.0.2.10",
		"port":        2883,
		"description": "用户维护的网关说明",
	}).Error; err != nil {
		t.Fatalf("修改网关用户配置失败: %v", err)
	}

	var definition model.DeviceModelDefinition
	if err := db.Where("tenant_code = ? AND model_code = ?", defaultTenantCode, "model-light-basic").First(&definition).Error; err != nil {
		t.Fatalf("查询初始化设备模型失败: %v", err)
	}
	if err := db.Model(&definition).Updates(map[string]any{
		"name":           "用户维护照明模型",
		"category":       "custom-light",
		"property_codes": `["power","custom_property"]`,
		"function_codes": `["custom_action"]`,
		"event_codes":    `["custom_event"]`,
		"description":    "用户维护的设备模型说明",
	}).Error; err != nil {
		t.Fatalf("修改设备模型用户配置失败: %v", err)
	}

	var scene model.SmartScene
	if err := db.Where("tenant_code = ? AND scene_code = ?", defaultTenantCode, "home-arrival").First(&scene).Error; err != nil {
		t.Fatalf("查询初始化场景失败: %v", err)
	}
	actions := []model.SmartSceneAction{{DeviceKey: "light-living-room-001", Command: "turn_on"}}
	scene.Name = "用户维护场景"
	scene.Status = "enabled"
	scene.TriggerType = "manual"
	scene.TriggerSummary = "用户维护的触发条件"
	scene.ActionSummary = "用户维护的设备动作"
	scene.Actions = actions
	if err := db.Save(&scene).Error; err != nil {
		t.Fatalf("修改场景用户配置失败: %v", err)
	}

	var collection model.BaaSCollection
	if err := db.Where("tenant_code = ? AND collection_code = ?", defaultTenantCode, "device-telemetry").First(&collection).Error; err != nil {
		t.Fatalf("查询初始化 BaaS 集合失败: %v", err)
	}
	if err := db.Model(&collection).Updates(map[string]any{
		"name":             "用户维护集合",
		"description":      "用户维护的集合说明",
		"schema_json":      `[{"field":"custom","type":"string"}]`,
		"storage_quota_gb": 21,
	}).Error; err != nil {
		t.Fatalf("修改 BaaS 集合用户配置失败: %v", err)
	}

	var function model.BaaSCloudFunction
	if err := db.Where("tenant_code = ? AND function_code = ?", defaultTenantCode, "device-status-aggregator").First(&function).Error; err != nil {
		t.Fatalf("查询初始化云函数失败: %v", err)
	}
	if err := db.Model(&function).Updates(map[string]any{
		"name":            "用户维护函数",
		"status":          "disabled",
		"trigger_type":    "schedule",
		"timeout_seconds": 37,
		"source_code":     "exports.handler = async () => ({ custom: true });",
		"description":     "用户维护的云函数说明",
	}).Error; err != nil {
		t.Fatalf("修改云函数用户配置失败: %v", err)
	}

	if err := seedDevices(db); err != nil {
		t.Fatalf("重复初始化设备失败: %v", err)
	}
	if err := seedDeviceGateway(db); err != nil {
		t.Fatalf("重复初始化网关失败: %v", err)
	}
	if err := seedDeviceModels(db); err != nil {
		t.Fatalf("重复初始化设备模型失败: %v", err)
	}
	if err := seedSmartScenes(db); err != nil {
		t.Fatalf("重复初始化场景失败: %v", err)
	}
	if err := seedBaaSCollections(db, 10); err != nil {
		t.Fatalf("重复初始化 BaaS 集合失败: %v", err)
	}
	if err := seedBaaSCloudFunctions(db); err != nil {
		t.Fatalf("重复初始化云函数失败: %v", err)
	}

	if err := db.First(&device, device.ID).Error; err != nil {
		t.Fatalf("复查设备用户配置失败: %v", err)
	}
	if device.Name != "用户维护灯具" || device.Status != "disabled" || device.GroupName != "用户分组" || device.Tags != "用户标签" || device.Description != "用户维护的设备说明" {
		t.Errorf("重复初始化后设备被覆盖: %+v", device)
	}
	if err := db.First(&gateway, gateway.ID).Error; err != nil {
		t.Fatalf("复查网关用户配置失败: %v", err)
	}
	if gateway.Name != "用户维护网关" || gateway.Status != "disabled" || gateway.Host != "192.0.2.10" || gateway.Port != 2883 || gateway.Description != "用户维护的网关说明" {
		t.Errorf("重复初始化后网关被覆盖: %+v", gateway)
	}
	if err := db.First(&definition, definition.ID).Error; err != nil {
		t.Fatalf("复查设备模型用户配置失败: %v", err)
	}
	if definition.Name != "用户维护照明模型" || definition.Category != "custom-light" || definition.PropertyCodes != `["power","custom_property"]` || definition.FunctionCodes != `["custom_action"]` || definition.EventCodes != `["custom_event"]` || definition.Description != "用户维护的设备模型说明" || definition.BoundDeviceCount != 1 {
		t.Errorf("重复初始化后设备模型定义或绑定数不正确: %+v", definition)
	}
	if err := db.First(&scene, scene.ID).Error; err != nil {
		t.Fatalf("复查场景用户配置失败: %v", err)
	}
	if scene.Name != "用户维护场景" || scene.Status != "enabled" || scene.TriggerSummary != "用户维护的触发条件" || scene.ActionSummary != "用户维护的设备动作" || len(scene.Actions) != 1 {
		t.Errorf("重复初始化后场景被覆盖: %+v", scene)
	}
	if err := db.First(&collection, collection.ID).Error; err != nil {
		t.Fatalf("复查 BaaS 集合用户配置失败: %v", err)
	}
	if collection.Name != "用户维护集合" || collection.Description != "用户维护的集合说明" || collection.SchemaJSON != `[{"field":"custom","type":"string"}]` || collection.StorageQuotaGB != 21 {
		t.Errorf("重复初始化后 BaaS 集合被覆盖: %+v", collection)
	}
	if err := db.First(&function, function.ID).Error; err != nil {
		t.Fatalf("复查云函数用户配置失败: %v", err)
	}
	if function.Name != "用户维护函数" || function.Status != "disabled" || function.TriggerType != "schedule" || function.TimeoutSeconds != 37 || function.SourceCode != "exports.handler = async () => ({ custom: true });" || function.Description != "用户维护的云函数说明" {
		t.Errorf("重复初始化后云函数被覆盖: %+v", function)
	}
}

func TestPrepareDefaultDataBootstrapTreatsExistingDatabaseAsInitialized(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开历史库初始化状态测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.BootstrapState{}, &model.Tenant{}); err != nil {
		t.Fatalf("迁移历史库初始化状态测试表失败: %v", err)
	}
	tenant := model.Tenant{
		TenantCode:    defaultTenantCode,
		Name:          "既有项目组",
		WorkspaceName: "既有工作空间",
		Status:        "active",
		OwnerName:     "既有负责人",
	}
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatalf("写入历史库工作空间失败: %v", err)
	}

	shouldSeed, err := prepareDefaultDataBootstrap(db)
	if err != nil {
		t.Fatalf("识别历史库初始化状态失败: %v", err)
	}
	if shouldSeed {
		t.Fatal("历史库不应再次安装默认数据")
	}

	var state model.BootstrapState
	if err := db.Where("state_key = ?", defaultDataBootstrapKey).First(&state).Error; err != nil {
		t.Fatalf("查询历史库迁移后的初始化状态失败: %v", err)
	}
	if state.StateValue != "completed" {
		t.Fatalf("历史库初始化状态 = %q，期望 completed", state.StateValue)
	}
}

func TestDefaultDataBootstrapDoesNotRestoreDeletedSamples(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开默认数据一次性初始化测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.BootstrapState{},
		&model.Tenant{},
		&model.Role{},
		&model.User{},
		&model.Device{},
		&model.DeviceGateway{},
		&model.DeviceModelDefinition{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
		&model.BaaSCollection{},
		&model.BaaSRecord{},
		&model.BaaSScheduledTask{},
		&model.BaaSCloudFunction{},
		&model.DataCollectionRule{},
		&model.TelemetryPoint{},
		&model.AppProject{},
		&model.AppProjectVersion{},
		&model.DeviceAccessPolicy{},
	); err != nil {
		t.Fatalf("迁移默认数据一次性初始化测试表失败: %v", err)
	}

	cfg := config.Config{
		BaaS: config.BaaSConfig{DatabaseCapacityGB: 10},
		Bootstrap: config.BootstrapConfig{
			AdminUsername:    "admin",
			AdminPassword:    "bootstrap-password",
			AdminDisplayName: "系统管理员",
		},
	}
	shouldSeed, err := prepareDefaultDataBootstrap(db)
	if err != nil {
		t.Fatalf("检查全新数据库初始化状态失败: %v", err)
	}
	if !shouldSeed {
		t.Fatal("全新数据库应安装默认数据")
	}
	if err := seedDefaultData(db, cfg); err != nil {
		t.Fatalf("首次安装默认数据失败: %v", err)
	}

	deleteCases := []struct {
		name  string
		query *gorm.DB
	}{
		{name: "设备模型", query: db.Where("tenant_code = ? AND model_code = ?", defaultTenantCode, "model-light-basic").Delete(&model.DeviceModelDefinition{})},
		{name: "场景", query: db.Where("tenant_code = ? AND scene_code = ?", defaultTenantCode, "home-arrival").Delete(&model.SmartScene{})},
		{name: "BaaS 集合", query: db.Where("tenant_code = ? AND collection_code = ?", defaultTenantCode, "device-telemetry").Delete(&model.BaaSCollection{})},
		{name: "云函数", query: db.Where("tenant_code = ? AND function_code = ?", defaultTenantCode, "device-status-aggregator").Delete(&model.BaaSCloudFunction{})},
		{name: "定时任务", query: db.Where("tenant_code = ? AND task_code = ?", defaultTenantCode, "living-room-light-check").Delete(&model.BaaSScheduledTask{})},
		{name: "采集规则", query: db.Where("tenant_code = ? AND rule_code = ?", defaultTenantCode, "device-status-collect").Delete(&model.DataCollectionRule{})},
	}
	for _, deleteCase := range deleteCases {
		if deleteCase.query.Error != nil {
			t.Fatalf("删除默认%s失败: %v", deleteCase.name, deleteCase.query.Error)
		}
	}

	shouldSeed, err = prepareDefaultDataBootstrap(db)
	if err != nil {
		t.Fatalf("重复检查默认数据初始化状态失败: %v", err)
	}
	if shouldSeed {
		t.Fatal("已完成初始化的数据库不应再次安装默认数据")
	}

	assertMissing := []struct {
		name  string
		model any
		where string
		args  []any
	}{
		{name: "设备模型", model: &model.DeviceModelDefinition{}, where: "tenant_code = ? AND model_code = ?", args: []any{defaultTenantCode, "model-light-basic"}},
		{name: "场景", model: &model.SmartScene{}, where: "tenant_code = ? AND scene_code = ?", args: []any{defaultTenantCode, "home-arrival"}},
		{name: "BaaS 集合", model: &model.BaaSCollection{}, where: "tenant_code = ? AND collection_code = ?", args: []any{defaultTenantCode, "device-telemetry"}},
		{name: "云函数", model: &model.BaaSCloudFunction{}, where: "tenant_code = ? AND function_code = ?", args: []any{defaultTenantCode, "device-status-aggregator"}},
		{name: "定时任务", model: &model.BaaSScheduledTask{}, where: "tenant_code = ? AND task_code = ?", args: []any{defaultTenantCode, "living-room-light-check"}},
		{name: "采集规则", model: &model.DataCollectionRule{}, where: "tenant_code = ? AND rule_code = ?", args: []any{defaultTenantCode, "device-status-collect"}},
	}
	for _, missing := range assertMissing {
		var count int64
		if err := db.Model(missing.model).Where(missing.where, missing.args...).Count(&count).Error; err != nil {
			t.Fatalf("统计已删除%s失败: %v", missing.name, err)
		}
		if count != 0 {
			t.Errorf("已删除%s被重复初始化恢复，数量 = %d", missing.name, count)
		}
	}
}

func TestMigrateHomeAssistantDeviceSemantics(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开设备语义迁移测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Device{}, &model.DeviceGateway{}); err != nil {
		t.Fatalf("迁移设备与网关表失败: %v", err)
	}

	devices := []model.Device{
		{Name: "HA 诊断实体", ProductKey: "ha-sensor", Category: "security", ModelCode: "model-security-basic", SourceType: "home-assistant", ExternalDeviceID: "sensor.gateway_ip"},
		{Name: "HA 筒灯", ProductKey: "ha-light", Category: "light", ModelCode: "model-light-basic", SourceType: "home-assistant", ExternalDeviceID: "light.downlight"},
		{Name: "平台传感器", ProductKey: "sample-sensor", Category: "security", ModelCode: "model-security-basic", SourceType: "mqtt_core", ExternalDeviceID: "sensor.sample"},
		{Name: "HA 自定义传感器", ProductKey: "ha-custom-sensor", Category: "sensor", ModelCode: "custom-sensor-model", SourceType: "home-assistant", ExternalDeviceID: "sensor.custom"},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("写入设备语义迁移测试数据失败: %v", err)
	}
	gateway := model.DeviceGateway{
		TenantCode:      "sample-room-a",
		Name:            "HA 网关",
		GatewayCode:     "ha-gateway",
		Status:          "active",
		Host:            "http://192.168.1.10",
		Port:            8123,
		ProtocolSummary: "Home Assistant / MQTT / Zigbee / WiFi / BLE蓝牙协议",
		DriverType:      "home-assistant",
	}
	if err := db.Create(&gateway).Error; err != nil {
		t.Fatalf("写入网关语义迁移测试数据失败: %v", err)
	}
	if err := migrateHomeAssistantDeviceSemantics(db); err != nil {
		t.Fatalf("修正 Home Assistant 设备语义失败: %v", err)
	}

	var migrated []model.Device
	if err := db.Order("id asc").Find(&migrated).Error; err != nil {
		t.Fatalf("查询设备语义迁移结果失败: %v", err)
	}
	if migrated[0].Category != "sensor" || migrated[0].ModelCode != "model-sensor-basic" {
		t.Fatalf("HA 诊断实体迁移结果 = %s/%s，期望 sensor/model-sensor-basic", migrated[0].Category, migrated[0].ModelCode)
	}
	if migrated[1].Category != "light" || migrated[1].ModelCode != "model-light-basic" {
		t.Fatalf("HA 筒灯不应被修改，实际 = %s/%s", migrated[1].Category, migrated[1].ModelCode)
	}
	if migrated[2].Category != "security" || migrated[2].ModelCode != "model-security-basic" {
		t.Fatalf("平台样例设备不应被修改，实际 = %s/%s", migrated[2].Category, migrated[2].ModelCode)
	}
	if migrated[3].Category != "sensor" || migrated[3].ModelCode != "custom-sensor-model" {
		t.Fatalf("HA 自定义传感器模型不应被兼容迁移覆盖，实际 = %s/%s", migrated[3].Category, migrated[3].ModelCode)
	}
	if err := db.First(&gateway, gateway.ID).Error; err != nil {
		t.Fatalf("查询网关语义迁移结果失败: %v", err)
	}
	if gateway.ProtocolSummary != "Home Assistant REST API" {
		t.Fatalf("HA 网关接入摘要 = %q，期望 Home Assistant REST API", gateway.ProtocolSummary)
	}
	customGateway := model.DeviceGateway{
		TenantCode:      "sample-room-a",
		Name:            "用户网关",
		GatewayCode:     "ha-custom-gateway",
		Status:          "active",
		Host:            "http://192.168.1.11",
		Port:            8123,
		ProtocolSummary: "用户维护的 HA 接入摘要",
		DriverType:      "home-assistant",
	}
	if err := db.Create(&customGateway).Error; err != nil {
		t.Fatalf("写入用户网关失败: %v", err)
	}
	if err := migrateHomeAssistantDeviceSemantics(db); err != nil {
		t.Fatalf("重复执行 HA 语义迁移失败: %v", err)
	}
	if err := db.First(&customGateway, customGateway.ID).Error; err != nil {
		t.Fatalf("查询用户网关失败: %v", err)
	}
	if customGateway.ProtocolSummary != "用户维护的 HA 接入摘要" {
		t.Fatalf("用户维护的 HA 网关摘要被兼容迁移覆盖，实际 = %q", customGateway.ProtocolSummary)
	}
}

func TestMigrateDeviceSourceKindOnlyBackfillsWhenColumnIsAdded(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开设备来源迁移测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Device{}, &model.TelemetryPoint{}); err != nil {
		t.Fatalf("迁移设备来源测试表失败: %v", err)
	}

	devices := []model.Device{
		{Name: "历史 HA 筒灯", ProductKey: "legacy-ha-light", Category: "light", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindSample},
		{Name: "历史平台样例", ProductKey: "legacy-sample", Category: "light", SourceType: "mqtt_core", SourceKind: model.DeviceSourceKindSample},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("写入历史设备来源测试数据失败: %v", err)
	}
	points := []model.TelemetryPoint{
		{DeviceID: devices[0].ID, DeviceName: devices[0].Name, ProductKey: devices[0].ProductKey, TenantCode: defaultTenantCode, SourceType: "home-assistant", IsSample: true, MetricType: "switch_state", ReportedAt: time.Now()},
		{DeviceID: devices[1].ID, DeviceName: devices[1].Name, ProductKey: devices[1].ProductKey, TenantCode: defaultTenantCode, SourceType: "status", IsSample: false, MetricType: "online", ReportedAt: time.Now()},
	}
	if err := db.Create(&points).Error; err != nil {
		t.Fatalf("写入历史时序来源测试数据失败: %v", err)
	}

	if err := migrateDeviceSourceKind(db, true); err != nil {
		t.Fatalf("首次回填设备来源性质失败: %v", err)
	}
	if err := db.Order("id asc").Find(&devices).Error; err != nil {
		t.Fatalf("查询设备来源迁移结果失败: %v", err)
	}
	if devices[0].SourceKind != model.DeviceSourceKindReal || devices[1].SourceKind != model.DeviceSourceKindSample {
		t.Fatalf("设备来源迁移结果 = %q/%q，期望 real/sample", devices[0].SourceKind, devices[1].SourceKind)
	}
	if err := db.Order("id asc").Find(&points).Error; err != nil {
		t.Fatalf("查询时序来源迁移结果失败: %v", err)
	}
	if points[0].IsSample || !points[1].IsSample {
		t.Fatalf("时序来源迁移结果 = %v/%v，期望 false/true", points[0].IsSample, points[1].IsSample)
	}

	// 已有字段后新增的真实 MQTT 设备不得在后续启动时被兼容逻辑覆盖。
	mqttDevice := model.Device{
		Name: "真实 MQTT 灯", ProductKey: "real-mqtt-light", Category: "light",
		SourceType: "mqtt-field", SourceKind: model.DeviceSourceKindReal,
	}
	if err := db.Create(&mqttDevice).Error; err != nil {
		t.Fatalf("写入真实 MQTT 设备失败: %v", err)
	}
	if err := migrateDeviceSourceKind(db, false); err != nil {
		t.Fatalf("重复执行设备来源迁移失败: %v", err)
	}
	if err := db.First(&mqttDevice, mqttDevice.ID).Error; err != nil {
		t.Fatalf("查询真实 MQTT 设备失败: %v", err)
	}
	if mqttDevice.SourceKind != model.DeviceSourceKindReal {
		t.Fatalf("真实 MQTT 设备来源被覆盖为 %q，期望 real", mqttDevice.SourceKind)
	}
}

func TestMigrateHomeAssistantTelemetrySemantics(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开 HA 遥测语义迁移测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.TelemetryPoint{}); err != nil {
		t.Fatalf("迁移 HA 遥测语义测试表失败: %v", err)
	}

	now := time.Now()
	points := []model.TelemetryPoint{
		{DeviceID: 1, DeviceName: "筒灯", ProductKey: "ha-light", TenantCode: defaultTenantCode, SourceType: "home-assistant", MetricType: "power", NumericValue: 1, StringValue: "开关状态", ReportedAt: now},
		{DeviceID: 1, DeviceName: "功率计", ProductKey: "ha-meter", TenantCode: defaultTenantCode, SourceType: "home-assistant", MetricType: "power", NumericValue: 18.5, StringValue: "功率", Unit: "W", ReportedAt: now},
		{DeviceID: 1, DeviceName: "平台设备", ProductKey: "sample-light", TenantCode: defaultTenantCode, SourceType: "operation", MetricType: "power", NumericValue: 1, StringValue: "开关状态", ReportedAt: now},
	}
	if err := db.Create(&points).Error; err != nil {
		t.Fatalf("写入 HA 遥测语义测试数据失败: %v", err)
	}
	if err := migrateHomeAssistantTelemetrySemantics(db); err != nil {
		t.Fatalf("修正 HA 遥测语义失败: %v", err)
	}

	var migrated []model.TelemetryPoint
	if err := db.Order("id asc").Find(&migrated).Error; err != nil {
		t.Fatalf("查询 HA 遥测语义迁移结果失败: %v", err)
	}
	if migrated[0].MetricType != "switch_state" || migrated[0].StringValue != "on" {
		t.Fatalf("HA 开关状态指标 = %q/%q，期望 switch_state/on", migrated[0].MetricType, migrated[0].StringValue)
	}
	if migrated[1].MetricType != "power" || migrated[2].MetricType != "power" {
		t.Fatalf("真实功率或非 HA 数据被误修改: %#v", migrated)
	}
	if err := migrateHomeAssistantTelemetrySemantics(db); err != nil {
		t.Fatalf("重复执行 HA 遥测语义迁移失败: %v", err)
	}
}

func TestMigrateSmartSceneDefinitionStatus(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开场景状态迁移测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.SmartScene{}); err != nil {
		t.Fatalf("迁移智慧家居场景表失败: %v", err)
	}

	scenes := []model.SmartScene{
		{TenantCode: "sample-room-a", Name: "空启用场景", SceneCode: "empty", Status: "enabled", TriggerType: "manual"},
		{TenantCode: "sample-room-a", Name: "有效启用场景", SceneCode: "configured", Status: "enabled", TriggerType: "manual", Actions: []model.SmartSceneAction{{DeviceKey: "device-1", Command: "turn_on"}}},
	}
	if err := db.Create(&scenes).Error; err != nil {
		t.Fatalf("写入场景状态迁移测试数据失败: %v", err)
	}
	if err := migrateSmartSceneDefinitionStatus(db); err != nil {
		t.Fatalf("修正智慧家居场景状态失败: %v", err)
	}

	var migrated []model.SmartScene
	if err := db.Order("id asc").Find(&migrated).Error; err != nil {
		t.Fatalf("查询场景状态迁移结果失败: %v", err)
	}
	if migrated[0].Status != "disabled" {
		t.Fatalf("空场景状态 = %q，期望 disabled", migrated[0].Status)
	}
	if migrated[1].Status != "enabled" {
		t.Fatalf("有效场景状态 = %q，期望 enabled", migrated[1].Status)
	}
}

func TestReconcileSmartSceneExecutionStatusUsesExecutionRecords(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开场景执行状态校准测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.SmartScene{}, &model.SmartSceneExecution{}); err != nil {
		t.Fatalf("迁移场景执行状态校准测试表失败: %v", err)
	}

	scene := model.SmartScene{
		TenantCode:   defaultTenantCode,
		Name:         "用户场景",
		SceneCode:    "user-scene",
		Status:       "disabled",
		TriggerType:  "manual",
		ExecuteCount: 99,
		LastResult:   "错误的固定结果",
	}
	if err := db.Create(&scene).Error; err != nil {
		t.Fatalf("写入场景执行状态校准测试场景失败: %v", err)
	}
	executions := []model.SmartSceneExecution{
		{TenantCode: defaultTenantCode, SceneID: scene.ID, SceneCode: scene.SceneCode, ResultStatus: "failed", ResultMessage: "第一次失败", CreatedAt: time.Now().Add(-time.Minute)},
		{TenantCode: defaultTenantCode, SceneID: scene.ID, SceneCode: scene.SceneCode, ResultStatus: "success", ResultMessage: "最近执行成功", CreatedAt: time.Now()},
	}
	if err := db.Create(&executions).Error; err != nil {
		t.Fatalf("写入场景执行状态校准测试记录失败: %v", err)
	}

	if err := reconcileSmartSceneExecutionStatus(db); err != nil {
		t.Fatalf("校准场景执行状态失败: %v", err)
	}
	if err := db.First(&scene, scene.ID).Error; err != nil {
		t.Fatalf("查询校准后的场景失败: %v", err)
	}
	if scene.ExecuteCount != 2 || scene.LastResult != "最近执行成功" || scene.LastExecutedAt == nil {
		t.Fatalf("场景执行状态 = 次数 %d / 结果 %q / 时间 %v，期望 2 / 最近执行成功 / 非空", scene.ExecuteCount, scene.LastResult, scene.LastExecutedAt)
	}
}

func TestSeedPoliciesScopesCollectionRuleExecution(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开权限测试数据库失败: %v", err)
	}

	enforcer, err := newEnforcer(db, "../../configs/rbac_model.conf")
	if err != nil {
		t.Fatalf("初始化权限执行器失败: %v", err)
	}
	if err := seedPolicies(enforcer); err != nil {
		t.Fatalf("写入默认权限策略失败: %v", err)
	}

	adminAllowed, err := enforcer.Enforce("baas.manage", "/api/v1/data/collection/rules/1/run", "POST")
	if err != nil {
		t.Fatalf("校验管理员采集执行权限失败: %v", err)
	}
	if !adminAllowed {
		t.Fatalf("管理员采集执行权限 = false，期望为 true")
	}

	developerAllowed, err := enforcer.Enforce("developer.resource.view", "/api/v1/data/collection/rules/1/run", "POST")
	if err != nil {
		t.Fatalf("校验开发者采集执行权限失败: %v", err)
	}
	if developerAllowed {
		t.Fatalf("开发者采集执行权限 = true，期望为 false")
	}
}

func TestSeedPoliciesAllowsSceneExecutionHistory(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开权限测试数据库失败: %v", err)
	}

	enforcer, err := newEnforcer(db, "../../configs/rbac_model.conf")
	if err != nil {
		t.Fatalf("初始化权限执行器失败: %v", err)
	}
	if err := seedPolicies(enforcer); err != nil {
		t.Fatalf("写入默认权限策略失败: %v", err)
	}

	for _, permissionCode := range []string{"scene.manage"} {
		allowed, enforceErr := enforcer.Enforce(permissionCode, "/api/v1/scenes/1/executions", "GET")
		if enforceErr != nil {
			t.Fatalf("校验%s场景执行记录权限失败: %v", permissionCode, enforceErr)
		}
		if !allowed {
			t.Fatalf("%s场景执行记录权限 = false，期望为 true", permissionCode)
		}
	}
}

func TestSeedPoliciesAllowsUserBatchImportByUserManagePermission(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开用户批量导入权限测试数据库失败: %v", err)
	}

	enforcer, err := newEnforcer(db, "../../configs/rbac_model.conf")
	if err != nil {
		t.Fatalf("初始化用户批量导入权限执行器失败: %v", err)
	}
	if err := seedPolicies(enforcer); err != nil {
		t.Fatalf("写入用户批量导入默认权限策略失败: %v", err)
	}

	allowed, err := enforcer.Enforce("user.manage", "/api/v1/users/import", "POST")
	if err != nil {
		t.Fatalf("校验用户批量导入权限失败: %v", err)
	}
	if !allowed {
		t.Errorf("user.manage 批量导入权限 = false，期望为 true")
	}

	denied, err := enforcer.Enforce("role.manage", "/api/v1/users/import", "POST")
	if err != nil {
		t.Fatalf("校验非用户管理权限失败: %v", err)
	}
	if denied {
		t.Errorf("role.manage 批量导入权限 = true，期望为 false")
	}
}

func TestMigrateLegacyDefaultRolePermissionsPreservesCustomizedRoles(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开角色权限迁移测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Role{}); err != nil {
		t.Fatalf("迁移角色权限测试表失败: %v", err)
	}

	const legacyPermissions = "tenant.manage,role.manage,user.manage,device.manage,baas.manage,device.access.manage,project.manage,release.manage,baas.manage,developer.resource.view,audit.view"
	roles := []model.Role{
		{TenantCode: "workspace-a", Code: "admin", Name: "管理员A", PermissionCodes: legacyPermissions},
		{TenantCode: "workspace-b", Code: "admin", Name: "管理员B", PermissionCodes: "device.view,audit.view"},
	}
	if err := db.Create(&roles).Error; err != nil {
		t.Fatalf("写入角色权限迁移数据失败: %v", err)
	}
	if err := migrateLegacyDefaultRolePermissions(db); err != nil {
		t.Fatalf("执行旧管理员权限迁移失败: %v", err)
	}

	if err := db.First(&roles[0], roles[0].ID).Error; err != nil {
		t.Fatalf("查询默认管理员迁移结果失败: %v", err)
	}
	if !strings.Contains(roles[0].PermissionCodes, "scene.manage") || strings.Count(roles[0].PermissionCodes, "baas.manage") != 1 {
		t.Errorf("默认管理员迁移后权限 = %q，期望包含 scene.manage 且 baas.manage 仅一项", roles[0].PermissionCodes)
	}
	if err := db.First(&roles[1], roles[1].ID).Error; err != nil {
		t.Fatalf("查询自定义管理员迁移结果失败: %v", err)
	}
	if roles[1].PermissionCodes != "device.view,audit.view" {
		t.Errorf("自定义管理员迁移后权限 = %q，期望保持 device.view,audit.view", roles[1].PermissionCodes)
	}
}

func TestAutoMigrateCreatesHighFrequencyQueryIndexes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开高频查询索引测试数据库失败: %v", err)
	}

	models := []any{
		&model.TelemetryPoint{},
		&model.Device{},
		&model.DeviceAccessPolicy{},
		&model.SmartSceneExecution{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatalf("迁移高频查询索引测试表失败: %v", err)
	}

	checks := []struct {
		model any
		name  string
	}{
		{model: &model.TelemetryPoint{}, name: "idx_telemetry_scope_reported"},
		{model: &model.Device{}, name: "idx_devices_tenant_source_id"},
		{model: &model.DeviceAccessPolicy{}, name: "idx_device_access_subject"},
		{model: &model.SmartSceneExecution{}, name: "idx_scene_execution_tenant_scene_created"},
	}
	for _, check := range checks {
		if !db.Migrator().HasIndex(check.model, check.name) {
			t.Errorf("缺少高频查询索引 %s", check.name)
		}
	}
}
