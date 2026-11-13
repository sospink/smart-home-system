package service

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupGoviewDataSourceTestService(t *testing.T) (*gorm.DB, *GoviewService, context.Context, model.User, model.GoviewProject) {
	t.Helper()

	databaseName := t.Name() + "-" + uuid.NewString()
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(databaseName)+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 打开数据库失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.Role{},
		&model.User{},
		&model.Device{},
		&model.DeviceAccessPolicy{},
		&model.TelemetryPoint{},
		&model.DataCollectionRule{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
		&model.GoviewProject{},
		&model.GoviewProjectData{},
		&model.GoviewFile{},
	); err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 执行迁移失败: %v", err)
	}

	if err := db.Create(&model.Tenant{
		TenantCode:    defaultTenantCode,
		WorkspaceName: "样板间A工作空间",
		Status:        "active",
		IsCurrent:     true,
	}).Error; err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 写入工作空间失败: %v", err)
	}
	if err := db.Create(&model.Tenant{
		TenantCode:    "sample-room-b",
		WorkspaceName: "样板间B工作空间",
		Status:        "active",
	}).Error; err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 写入其它工作空间失败: %v", err)
	}
	if err := db.Create(&model.Role{
		TenantCode:      defaultTenantCode,
		Code:            "admin",
		Name:            "管理员",
		PermissionCodes: "device.access.manage",
	}).Error; err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 写入角色失败: %v", err)
	}

	user := model.User{
		Username:     "admin",
		DisplayName:  "系统管理员",
		PasswordHash: "hash",
		RoleCode:     "admin",
		TenantCode:   defaultTenantCode,
		Status:       "active",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 写入用户失败: %v", err)
	}
	now := time.Now()
	devices := []model.Device{
		{
			Name:             "真实筒灯",
			ProductKey:       "pk-ha-light",
			Category:         "light",
			TenantCode:       defaultTenantCode,
			GroupName:        "实训区",
			Status:           "online",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ProtocolType:     "home_assistant",
			ExternalDeviceID: "light.training_light",
			LastSyncAt:       &now,
		},
		{
			Name:             "网关地址诊断",
			ProductKey:       "pk-ha-sensor",
			Category:         "security",
			TenantCode:       defaultTenantCode,
			GroupName:        "实训区",
			Status:           "online",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ProtocolType:     "home_assistant",
			ExternalDeviceID: "sensor.gateway_ip",
			LastSyncAt:       &now,
		},
		{
			Name:       "平台样例主灯",
			ProductKey: "pk-sample-light",
			Category:   "light",
			TenantCode: defaultTenantCode,
			GroupName:  "样板间",
			Status:     "online",
			SourceType: "zigbee_bridge",
		},
	}
	// 大屏测试以非 HA 现场执行器覆盖真实可控设备，防止来源判断退化为协议硬编码。
	markTestControlledDevice(&devices[0])
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 写入设备失败: %v", err)
	}
	if err := db.Create(&model.Device{
		Name:       "其它租户设备",
		ProductKey: "pk-other",
		Category:   "安防监控",
		TenantCode: "sample-room-b",
		GroupName:  "其它",
		Status:     "online",
	}).Error; err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 写入其它租户设备失败: %v", err)
	}
	if err := db.Create(&model.TelemetryPoint{
		DeviceID:     devices[0].ID,
		DeviceName:   devices[0].Name,
		ProductKey:   devices[0].ProductKey,
		TenantCode:   defaultTenantCode,
		SourceType:   "home-assistant",
		MetricType:   "temperature",
		NumericValue: 26.5,
		Unit:         "℃",
		ReportedAt:   time.Now(),
	}).Error; err != nil {
		t.Fatalf("setupGoviewDataSourceTestService() 写入时序数据失败: %v", err)
	}

	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret:     "test-secret",
		Issuer:     "smart-home-system-test",
		AccessTTL:  time.Hour,
		RefreshTTL: 2 * time.Hour,
	})
	authService := NewAuthService(db, nil, jwtManager)
	deviceService := newTestControlledDeviceService(t, db)
	dataService := NewDataService(db, nil, deviceService)
	service := NewGoviewService(db, nil, jwtManager, authService, deviceService, dataService)
	ctx := auth.WithClaims(context.Background(), &auth.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RoleCode: user.RoleCode,
		TokenUse: "access",
	})

	project, err := service.CreateProject(ctx, GoviewProjectCreateInput{
		ProjectName: "智慧家居数字大屏",
	}, user.ID)
	if err != nil {
		t.Fatalf("CreateProject() error = %v, want nil", err)
	}

	return db, service, ctx, user, *project
}

func TestGoviewDataSourceCatalogContainsPlatformSources(t *testing.T) {
	_, service, ctx, _, _ := setupGoviewDataSourceTestService(t)

	catalog, err := service.ListDataSources(ctx)
	if err != nil {
		t.Fatalf("ListDataSources() error = %v, want nil", err)
	}
	if catalog.Total < 8 {
		t.Fatalf("ListDataSources() total = %d, want >= 8", catalog.Total)
	}
	if !catalog.AdvancedExternalAllow {
		t.Errorf("ListDataSources().AdvancedExternalAllow = false, want true for admin")
	}
}

// TestGoviewBuildSessionResultRejectsDisabledUser 验证已打开的 GoView 旧令牌在账号停用后立即失效。
func TestGoviewBuildSessionResultRejectsDisabledUser(t *testing.T) {
	db, service, ctx, user, _ := setupGoviewDataSourceTestService(t)
	session, err := service.LoginByUserID(ctx, user.ID)
	if err != nil {
		t.Fatalf("LoginByUserID(%d) error = %v, want nil", user.ID, err)
	}
	if err := db.Model(&model.User{}).Where("id = ?", user.ID).Update("status", "disabled").Error; err != nil {
		t.Fatalf("Update(User.status) error = %v, want nil", err)
	}

	if _, err := service.BuildSessionResult(ctx, session.Token.TokenValue); err == nil {
		t.Errorf("BuildSessionResult() error = nil, want disabled-user error")
	}
}

func TestGoviewCreateProjectWithTemplateSeedsCanvas(t *testing.T) {
	db, service, ctx, user, _ := setupGoviewDataSourceTestService(t)

	tests := []struct {
		name         string
		templateCode string
		title        string
	}{
		{name: "全屋运行总览", templateCode: goviewTemplateWholeHomeOverview, title: "全屋智能运行总览"},
		{name: "环境与能耗看板", templateCode: goviewTemplateEnvironmentEnergy, title: "环境与能耗智慧看板"},
		{name: "安防与场景联动", templateCode: goviewTemplateSecurityScene, title: "安防与场景联动指挥屏"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, err := service.CreateProject(ctx, GoviewProjectCreateInput{
				ProjectName:  tt.name,
				TemplateCode: tt.templateCode,
			}, user.ID)
			if err != nil {
				t.Fatalf("CreateProject() error = %v, want nil", err)
			}

			var projectData model.GoviewProjectData
			if err := db.Where("project_id = ?", project.ID).First(&projectData).Error; err != nil {
				t.Fatalf("查询 GoView 模板画布失败: %v", err)
			}
			if projectData.Content == "" {
				t.Fatalf("GoviewProjectData.Content is empty, want seeded template")
			}

			var storage struct {
				ComponentList []struct {
					Key    string `json:"key"`
					Option struct {
						Dataset any `json:"dataset"`
					} `json:"option"`
					Request struct {
						PlatformDataSource struct {
							Enabled    bool           `json:"enabled"`
							SourceCode string         `json:"sourceCode"`
							Params     map[string]any `json:"params"`
						} `json:"platformDataSource"`
					} `json:"request"`
					Styles *struct {
						Animations []string `json:"animations"`
					} `json:"styles"`
					Status map[string]any `json:"status"`
					Events map[string]any `json:"events"`
				} `json:"componentList"`
			}
			if err := json.Unmarshal([]byte(projectData.Content), &storage); err != nil {
				t.Fatalf("解析 GoView 模板画布 JSON 失败: %v", err)
			}
			if len(storage.ComponentList) != 11 {
				t.Fatalf("componentList length = %d, want 11", len(storage.ComponentList))
			}

			requiredStaticComponents := map[string]bool{
				"TextGradient": false,
				"Decorates05":  false,
				"Border11":     false,
			}
			var boundSourceCount int
			for _, component := range storage.ComponentList {
				if component.Styles == nil || component.Styles.Animations == nil || component.Status == nil || component.Events == nil {
					t.Fatalf("模板组件缺少 GoView 标准运行字段: %+v", component)
				}
				if _, ok := requiredStaticComponents[component.Key]; ok {
					requiredStaticComponents[component.Key] = true
					if component.Key == "TextGradient" && component.Option.Dataset != tt.title {
						t.Fatalf("标题组件 dataset = %q, want %q", component.Option.Dataset, tt.title)
					}
				}
				if component.Request.PlatformDataSource.Enabled {
					boundSourceCount++
					if component.Request.PlatformDataSource.SourceCode == "" {
						t.Fatalf("模板组件 sourceCode is empty, want platform source: %+v", component)
					}
					if component.Request.PlatformDataSource.Params["sourceScope"] != "real" {
						t.Fatalf("模板组件 sourceScope = %v, want real", component.Request.PlatformDataSource.Params["sourceScope"])
					}
				}
			}
			for key, exists := range requiredStaticComponents {
				if !exists {
					t.Fatalf("模板缺少静态组件 %s", key)
				}
			}
			if boundSourceCount != 8 {
				t.Fatalf("boundSourceCount = %d, want 8", boundSourceCount)
			}
		})
	}
}

func TestSanitizeGoviewPlatformDatasetsKeepsStaticContent(t *testing.T) {
	content := `{
		"componentList":[
			{"key":"TextGradient","option":{"dataset":"全屋智能运行总览"},"request":{"platformDataSource":{"enabled":false,"sourceCode":""}}},
			{"key":"SecurityAlertPulsePanel","option":{"dataset":[{"label":"模拟告警","value":3}]},"request":{"platformDataSource":{"enabled":true,"sourceCode":"alert-events"}}},
			{"key":"EnvironmentTrendLine","option":{"dataset":{"dimensions":["时间","温度"],"source":[["08:00",26.5]]}},"request":{"platformDataSource":{"enabled":true,"sourceCode":"environment-trend"}}}
		]
	}`

	sanitized, changed := sanitizeGoviewPlatformDatasets(content)
	if !changed {
		t.Fatal("sanitizeGoviewPlatformDatasets() changed = false, want true")
	}

	var storage struct {
		ComponentList []struct {
			Key    string         `json:"key"`
			Option map[string]any `json:"option"`
		} `json:"componentList"`
	}
	if err := json.Unmarshal([]byte(sanitized), &storage); err != nil {
		t.Fatalf("解析清理后的 GoView 画布失败: %v", err)
	}
	if storage.ComponentList[0].Option["dataset"] != "全屋智能运行总览" {
		t.Fatalf("静态标题 dataset = %v, want 全屋智能运行总览", storage.ComponentList[0].Option["dataset"])
	}
	if dataset := storage.ComponentList[1].Option["dataset"].([]any); len(dataset) != 0 {
		t.Fatalf("告警 dataset length = %d, want 0", len(dataset))
	}
	trendDataset := storage.ComponentList[2].Option["dataset"].(map[string]any)
	if source := trendDataset["source"].([]any); len(source) != 0 {
		t.Fatalf("环境趋势 source length = %d, want 0", len(source))
	}
}

func TestGoviewListProjectsIncludesCanvasStatus(t *testing.T) {
	db, service, ctx, user, project := setupGoviewDataSourceTestService(t)
	if err := db.Create(&model.GoviewProjectData{
		ID:           "list-canvas-status",
		ProjectID:    project.ID,
		Content:      `{"componentList":[]}`,
		CreateUserID: user.ID,
	}).Error; err != nil {
		t.Fatalf("写入 GoView 画布失败: %v", err)
	}

	emptyProject, err := service.CreateProject(ctx, GoviewProjectCreateInput{ProjectName: "空画布"}, user.ID)
	if err != nil {
		t.Fatalf("CreateProject(empty) error = %v, want nil", err)
	}

	result, err := service.ListProjects(ctx, GoviewProjectListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListProjects() error = %v, want nil", err)
	}
	statusByID := make(map[string]bool, len(result.List))
	for _, item := range result.List {
		statusByID[item.ID] = item.HasContent
	}
	if !statusByID[project.ID] {
		t.Fatalf("ListProjects()[%s].HasContent = false, want true", project.ID)
	}
	if statusByID[emptyProject.ID] {
		t.Fatalf("ListProjects()[%s].HasContent = true, want false", emptyProject.ID)
	}
}

func TestGoviewDeleteProjectKeepsAuditRecordAndRemovesCanvas(t *testing.T) {
	db, service, ctx, user, project := setupGoviewDataSourceTestService(t)
	tempDir := t.TempDir()
	indexFilePath := filepath.Join(tempDir, "delete-preview.png")
	if err := os.WriteFile(indexFilePath, []byte("preview"), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error = %v, want nil", indexFilePath, err)
	}
	indexFile := model.GoviewFile{
		ID: "delete-preview-record", FileName: "delete-preview.png", VirtualKey: "delete-preview.png",
		RelativePath: "static/uploads/goview/delete-preview.png", AbsolutePath: indexFilePath,
	}
	if err := db.Create(&indexFile).Error; err != nil {
		t.Fatalf("Create(GoviewFile) error = %v, want nil", err)
	}
	if err := db.Model(&model.GoviewProject{}).Where("id = ?", project.ID).
		Update("index_image", "http://example.test/static/uploads/goview/delete-preview.png").Error; err != nil {
		t.Fatalf("Update(GoviewProject.index_image) error = %v, want nil", err)
	}
	project.IndexImage = "http://example.test/static/uploads/goview/delete-preview.png"
	if err := db.Create(&model.GoviewProjectData{
		ID:           "delete-canvas-fixture",
		ProjectID:    project.ID,
		Content:      `{"componentList":[{"key":"TextCommon"}]}`,
		CreateUserID: user.ID,
	}).Error; err != nil {
		t.Fatalf("Create(GoviewProjectData) error = %v, want nil", err)
	}

	deletedProject, err := service.DeleteProject(ctx, project.ID, user.ID)
	if err != nil {
		t.Fatalf("DeleteProject(%q) error = %v, want nil", project.ID, err)
	}
	if deletedProject.IsDelete != 1 {
		t.Errorf("DeleteProject(%q).IsDelete = %d, want 1", project.ID, deletedProject.IsDelete)
	}

	var storedProject model.GoviewProject
	if err := db.Where("id = ?", project.ID).First(&storedProject).Error; err != nil {
		t.Fatalf("First(GoviewProject %q) error = %v, want retained audit record", project.ID, err)
	}
	if storedProject.IsDelete != 1 {
		t.Errorf("GoviewProject(%q).IsDelete = %d, want 1", project.ID, storedProject.IsDelete)
	}
	var canvasCount int64
	if err := db.Model(&model.GoviewProjectData{}).Where("project_id = ?", project.ID).Count(&canvasCount).Error; err != nil {
		t.Fatalf("Count(GoviewProjectData %q) error = %v, want nil", project.ID, err)
	}
	if canvasCount != 0 {
		t.Errorf("Count(GoviewProjectData %q) = %d, want 0", project.ID, canvasCount)
	}
	var fileCount int64
	if err := db.Model(&model.GoviewFile{}).Where("id = ?", indexFile.ID).Count(&fileCount).Error; err != nil {
		t.Fatalf("Count(GoviewFile %q) error = %v, want nil", indexFile.ID, err)
	}
	if fileCount != 0 {
		t.Errorf("Count(GoviewFile %q) = %d, want 0", indexFile.ID, fileCount)
	}
	if _, err := os.Stat(indexFilePath); !os.IsNotExist(err) {
		t.Errorf("Stat(%q) error = %v, want not exist", indexFilePath, err)
	}
}

func TestGoviewEditProjectReplacesAndRemovesOldIndexImage(t *testing.T) {
	db, service, ctx, user, project := setupGoviewDataSourceTestService(t)
	tempDir := t.TempDir()
	oldFilePath := filepath.Join(tempDir, "old-preview.png")
	if err := os.WriteFile(oldFilePath, []byte("old-preview"), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) error = %v, want nil", oldFilePath, err)
	}
	oldFile := model.GoviewFile{
		ID: "old-preview-record", FileName: "old-preview.png", VirtualKey: "old-preview.png",
		RelativePath: "static/uploads/goview/old-preview.png", AbsolutePath: oldFilePath,
	}
	if err := db.Create(&oldFile).Error; err != nil {
		t.Fatalf("Create(GoviewFile) error = %v, want nil", err)
	}
	if err := db.Model(&model.GoviewProject{}).Where("id = ?", project.ID).
		Update("index_image", "http://example.test/static/uploads/goview/old-preview.png").Error; err != nil {
		t.Fatalf("Update(GoviewProject.index_image) error = %v, want nil", err)
	}
	nextIndexImage := "http://example.test/static/uploads/goview/new-preview.png"
	updated, err := service.EditProject(ctx, GoviewProjectEditInput{
		ID: project.ID, IndexImage: &nextIndexImage,
	}, user.ID)
	if err != nil {
		t.Fatalf("EditProject(%q) error = %v, want nil", project.ID, err)
	}
	if updated.IndexImage != nextIndexImage {
		t.Errorf("EditProject(%q).IndexImage = %q, want %q", project.ID, updated.IndexImage, nextIndexImage)
	}
	var oldFileCount int64
	if err := db.Model(&model.GoviewFile{}).Where("id = ?", oldFile.ID).Count(&oldFileCount).Error; err != nil {
		t.Fatalf("Count(GoviewFile %q) error = %v, want nil", oldFile.ID, err)
	}
	if oldFileCount != 0 {
		t.Errorf("Count(GoviewFile %q) = %d, want 0", oldFile.ID, oldFileCount)
	}
	if _, err := os.Stat(oldFilePath); !os.IsNotExist(err) {
		t.Errorf("Stat(%q) error = %v, want not exist", oldFilePath, err)
	}
}

func TestGoviewPublishedDataSourceRejectsUnknownSource(t *testing.T) {
	db, service, _, _, project := setupGoviewDataSourceTestService(t)
	if err := db.Model(&model.GoviewProject{}).
		Where("id = ?", project.ID).
		Update("state", goviewProjectStatePublished).Error; err != nil {
		t.Fatalf("Update(GoviewProject.state) error = %v, want nil", err)
	}

	_, err := service.QueryDataSource(context.Background(), GoviewDataSourceQueryInput{
		ProjectID:  project.ID,
		SourceCode: "external-http",
		Mode:       "published",
	})
	if err == nil {
		t.Fatalf("QueryDataSource(unknown source) error = nil, want non-nil")
	}
}

func TestGoviewPublishedDataSourceReadonlyPathWorksWithoutLogin(t *testing.T) {
	db, service, _, _, project := setupGoviewDataSourceTestService(t)
	if err := db.Model(&model.GoviewProject{}).
		Where("id = ?", project.ID).
		Update("state", goviewProjectStatePublished).Error; err != nil {
		t.Fatalf("Update(GoviewProject.state) error = %v, want nil", err)
	}

	for _, sourceCode := range []string{"devices-status-overview", "timeseries-query", "collection-logs"} {
		t.Run(sourceCode, func(t *testing.T) {
			result, err := service.QueryDataSource(context.Background(), GoviewDataSourceQueryInput{
				ProjectID:  project.ID,
				SourceCode: sourceCode,
				Mode:       "published",
				Params: map[string]any{
					"page":     1,
					"pageSize": 10,
				},
			})
			if err != nil {
				t.Fatalf("QueryDataSource(%s published) error = %v, want nil", sourceCode, err)
			}
			if result.Meta["sourceCode"] != sourceCode {
				t.Fatalf("QueryDataSource(%s).Meta[sourceCode] = %q", sourceCode, result.Meta["sourceCode"])
			}
			if result.Dataset == nil {
				t.Fatalf("QueryDataSource(%s).Dataset is nil, want readonly dataset", sourceCode)
			}
			if result.Meta["publicReadonly"] != true {
				t.Fatalf("QueryDataSource(%s).Meta[publicReadonly] = %v, want true", sourceCode, result.Meta["publicReadonly"])
			}
		})
	}
}

func TestGoviewDataSourceQueryUsesProjectTenant(t *testing.T) {
	_, service, ctx, _, project := setupGoviewDataSourceTestService(t)

	result, err := service.QueryDataSource(ctx, GoviewDataSourceQueryInput{
		ProjectID:  project.ID,
		SourceCode: "devices-list",
		Mode:       "edit",
		Params: map[string]any{
			"page":     1,
			"pageSize": 20,
		},
	})
	if err != nil {
		t.Fatalf("QueryDataSource(devices-list) error = %v, want nil", err)
	}

	devices, ok := result.Dataset.(*DeviceListResult)
	if !ok {
		t.Fatalf("QueryDataSource(devices-list).Dataset = %T, want *DeviceListResult", result.Dataset)
	}
	if devices.Total != 2 {
		t.Fatalf("QueryDataSource(devices-list).Total = %d, want 2 real entities", devices.Total)
	}
	for _, device := range devices.Items {
		if device.TenantCode != defaultTenantCode || !device.IsRealSource() {
			t.Errorf("QueryDataSource(devices-list) leaked non-real or other tenant device: %+v", device)
		}
	}
}

func TestGoviewPublishedDataSourceRequiresPublishedProject(t *testing.T) {
	_, service, _, _, project := setupGoviewDataSourceTestService(t)

	_, err := service.QueryDataSource(context.Background(), GoviewDataSourceQueryInput{
		ProjectID:  project.ID,
		SourceCode: "devices-list",
		Mode:       "published",
	})
	if !IsAccessError(err) {
		t.Fatalf("QueryDataSource(unpublished published mode) error = %T %[1]v, want AccessError", err)
	}
}

func TestGoviewPublishedDataSourceCanReadReadonlySource(t *testing.T) {
	db, service, _, _, project := setupGoviewDataSourceTestService(t)
	if err := db.Model(&model.GoviewProject{}).
		Where("id = ?", project.ID).
		Update("state", goviewProjectStatePublished).Error; err != nil {
		t.Fatalf("Update(GoviewProject.state) error = %v, want nil", err)
	}

	result, err := service.QueryDataSource(context.Background(), GoviewDataSourceQueryInput{
		ProjectID:  project.ID,
		SourceCode: "devices-status-overview",
		Mode:       "published",
	})
	if err != nil {
		t.Fatalf("QueryDataSource(published devices-status-overview) error = %v, want nil", err)
	}
	overview, ok := result.Dataset.(map[string]any)
	if !ok {
		t.Fatalf("QueryDataSource(published).Dataset = %T, want map[string]any", result.Dataset)
	}
	if overview["online"] != 2 || overview["total"] != int64(2) {
		t.Errorf("QueryDataSource(published) online/total = %v/%v, want 2/2", overview["online"], overview["total"])
	}
	if overview["real_controllable_total"] != 1 || overview["real_readonly_total"] != 1 {
		t.Errorf(
			"QueryDataSource(published) controllable/readonly = %v/%v, want 1/1",
			overview["real_controllable_total"],
			overview["real_readonly_total"],
		)
	}
	if overview["status_source"] != "snapshot" {
		t.Errorf("QueryDataSource(published).status_source = %v, want snapshot", overview["status_source"])
	}
	if overview["snapshot_fresh"] != true {
		t.Errorf("QueryDataSource(published).snapshot_fresh = %v, want true", overview["snapshot_fresh"])
	}
}

func TestGoviewDeviceStatusOverviewMarksExpiredSnapshot(t *testing.T) {
	db, service, ctx, _, project := setupGoviewDataSourceTestService(t)
	staleAt := time.Now().Add(-deviceStatusSnapshotFreshWindow - time.Minute)
	if err := db.Model(&model.Device{}).
		Where("tenant_code = ? AND source_kind = ?", defaultTenantCode, model.DeviceSourceKindReal).
		Update("last_sync_at", staleAt).Error; err != nil {
		t.Fatalf("更新 GoView 过期快照时间失败: %v", err)
	}

	result, err := service.QueryDataSource(ctx, GoviewDataSourceQueryInput{
		ProjectID: project.ID, SourceCode: "devices-status-overview", Mode: goviewDataSourceModeEdit,
	})
	if err != nil {
		t.Fatalf("QueryDataSource(expired devices-status-overview) error = %v, want nil", err)
	}
	overview := result.Dataset.(map[string]any)
	if overview["snapshot_fresh"] != false || overview["snapshot_age_seconds"].(int64) < 360 {
		t.Fatalf("QueryDataSource(expired).Dataset = %+v, want historical snapshot", overview)
	}
}

func TestGoviewSceneLinkageHonorsPublishedOwnerDeviceScope(t *testing.T) {
	db, service, _, _, _ := setupGoviewDataSourceTestService(t)
	if err := db.Create(&model.Role{
		TenantCode:      defaultTenantCode,
		Code:            "screen-developer",
		Name:            "大屏开发者",
		PermissionCodes: "screen.manage,device.view",
	}).Error; err != nil {
		t.Fatalf("Create(screen developer role) error = %v, want nil", err)
	}
	owner := model.User{
		Username:     "screen-developer",
		DisplayName:  "大屏开发者",
		PasswordHash: "hash",
		RoleCode:     "screen-developer",
		TenantCode:   defaultTenantCode,
		Status:       "active",
	}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatalf("Create(screen developer user) error = %v, want nil", err)
	}
	ownerContext := auth.WithClaims(context.Background(), &auth.Claims{
		UserID: owner.ID, Username: owner.Username, RoleCode: owner.RoleCode, TokenUse: "access",
	})
	project, err := service.CreateProject(ownerContext, GoviewProjectCreateInput{ProjectName: "受限设备大屏"}, owner.ID)
	if err != nil {
		t.Fatalf("CreateProject(restricted owner) error = %v, want nil", err)
	}
	if err := db.Model(&model.GoviewProject{}).Where("id = ?", project.ID).Update("state", goviewProjectStatePublished).Error; err != nil {
		t.Fatalf("Update(GoviewProject.state) error = %v, want nil", err)
	}
	var devices []model.Device
	if err := db.Where("tenant_code = ? AND source_kind = ?", defaultTenantCode, model.DeviceSourceKindReal).Order("id asc").Find(&devices).Error; err != nil {
		t.Fatalf("Find(real devices) error = %v, want nil", err)
	}
	if len(devices) < 2 {
		t.Fatalf("Find(real devices) length = %d, want at least 2", len(devices))
	}
	if err := db.Create(&model.DeviceAccessPolicy{
		TenantCode: defaultTenantCode, TenantName: "样板间A工作空间", TargetType: "user", TargetID: owner.ID,
		TargetCode: owner.Username, TargetName: owner.DisplayName, AccessLevel: deviceAccessLevelView,
		DeviceIDs: joinUintIDs([]uint{devices[0].ID}), DeviceNames: devices[0].Name,
	}).Error; err != nil {
		t.Fatalf("Create(screen owner policy) error = %v, want nil", err)
	}
	scenes := []model.SmartScene{
		{TenantCode: defaultTenantCode, Name: "授权筒灯场景", SceneCode: "authorized-light-scene", Status: "enabled"},
		{TenantCode: defaultTenantCode, Name: "未授权诊断场景", SceneCode: "unauthorized-sensor-scene", Status: "enabled"},
		{TenantCode: defaultTenantCode, Name: "混合设备场景", SceneCode: "mixed-device-scene", Status: "enabled"},
	}
	if err := db.Create(&scenes).Error; err != nil {
		t.Fatalf("Create(scene fixtures) error = %v, want nil", err)
	}
	now := time.Now()
	executions := []model.SmartSceneExecution{
		{TenantCode: defaultTenantCode, SceneID: scenes[0].ID, SceneCode: scenes[0].SceneCode, ResultStatus: "success", ResultMessage: "授权设备执行成功", ActionResults: []model.SmartSceneActionResult{{DeviceKey: devices[0].ProductKey, Status: "success"}}, CreatedAt: now.Add(-2 * time.Minute)},
		{TenantCode: defaultTenantCode, SceneID: scenes[1].ID, SceneCode: scenes[1].SceneCode, ResultStatus: "success", ResultMessage: "未授权设备执行成功", ActionResults: []model.SmartSceneActionResult{{DeviceKey: devices[1].ProductKey, Status: "success"}}, CreatedAt: now.Add(-time.Minute)},
		{TenantCode: defaultTenantCode, SceneID: scenes[2].ID, SceneCode: scenes[2].SceneCode, ResultStatus: "success", ResultMessage: "混合设备执行成功", ActionResults: []model.SmartSceneActionResult{{DeviceKey: devices[0].ProductKey, Status: "success"}, {DeviceKey: devices[1].ProductKey, Status: "success"}}, CreatedAt: now},
	}
	if err := db.Create(&executions).Error; err != nil {
		t.Fatalf("Create(scene execution fixtures) error = %v, want nil", err)
	}

	result, err := service.QueryDataSource(context.Background(), GoviewDataSourceQueryInput{
		ProjectID: project.ID, SourceCode: "scene-linkage", Mode: goviewDataSourceModePublished,
	})
	if err != nil {
		t.Fatalf("QueryDataSource(scene-linkage published) error = %v, want nil", err)
	}
	dataset, ok := result.Dataset.(map[string]any)
	if !ok {
		t.Fatalf("QueryDataSource(scene-linkage).Dataset = %T, want map[string]any", result.Dataset)
	}
	items, ok := dataset["items"].([]goviewSceneLinkageItem)
	if !ok {
		t.Fatalf("QueryDataSource(scene-linkage).items = %T, want []goviewSceneLinkageItem", dataset["items"])
	}
	if len(items) != 1 || items[0].SceneName != scenes[0].Name {
		t.Fatalf("QueryDataSource(scene-linkage).items = %+v, want only %q", items, scenes[0].Name)
	}
}

func TestGoviewProjectAccessRespectsPublishStateAndWorkspace(t *testing.T) {
	db, service, ctx, user, project := setupGoviewDataSourceTestService(t)

	if _, err := service.GetProjectData(context.Background(), project.ID); !IsAccessError(err) {
		t.Fatalf("GetProjectData(unpublished anonymous) error = %T %[1]v, want AccessError", err)
	}
	if _, err := service.GetProjectData(ctx, project.ID); err != nil {
		t.Fatalf("GetProjectData(unpublished owner) error = %v, want nil", err)
	}

	otherTenantProject := model.GoviewProject{
		ID:           "other-tenant-project",
		ProjectName:  "其它工作空间设计稿",
		TenantCode:   "sample-room-b",
		State:        -1,
		CreateUserID: user.ID,
	}
	if err := db.Create(&otherTenantProject).Error; err != nil {
		t.Fatalf("Create(other tenant project) error = %v, want nil", err)
	}
	if _, err := service.GetProjectData(ctx, otherTenantProject.ID); !IsAccessError(err) {
		t.Fatalf("GetProjectData(other tenant) error = %T %[1]v, want AccessError", err)
	}
	name := "越权修改"
	if _, err := service.EditProject(ctx, GoviewProjectEditInput{
		ID:          otherTenantProject.ID,
		ProjectName: &name,
	}, user.ID); !IsAccessError(err) {
		t.Fatalf("EditProject(other tenant) error = %T %[1]v, want AccessError", err)
	}

	projects, err := service.ListProjects(ctx, GoviewProjectListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListProjects() error = %v, want nil", err)
	}
	for _, item := range projects.List {
		if item.TenantCode != defaultTenantCode {
			t.Fatalf("ListProjects() leaked tenant %q", item.TenantCode)
		}
	}

	if err := db.Model(&model.GoviewProject{}).
		Where("id = ?", project.ID).
		Update("state", goviewProjectStatePublished).Error; err != nil {
		t.Fatalf("Update(GoviewProject.state) error = %v, want nil", err)
	}
	if _, err := service.GetProjectData(context.Background(), project.ID); err != nil {
		t.Fatalf("GetProjectData(published anonymous) error = %v, want nil", err)
	}
}

func TestGoviewEnvironmentTrendDefaultsToHomeAssistantTelemetry(t *testing.T) {
	db, service, ctx, _, project := setupGoviewDataSourceTestService(t)
	if err := db.Create(&model.TelemetryPoint{
		DeviceID:     999,
		DeviceName:   "平台样例传感器",
		ProductKey:   "pk-sample-sensor",
		TenantCode:   defaultTenantCode,
		SourceType:   "sensor",
		MetricType:   "temperature",
		NumericValue: 99,
		Unit:         "°C",
		ReportedAt:   time.Now(),
	}).Error; err != nil {
		t.Fatalf("Create(sample telemetry) error = %v, want nil", err)
	}

	result, err := service.QueryDataSource(ctx, GoviewDataSourceQueryInput{
		ProjectID:  project.ID,
		SourceCode: "environment-trend",
		Mode:       "edit",
	})
	if err != nil {
		t.Fatalf("QueryDataSource(environment-trend) error = %v, want nil", err)
	}
	analytics, ok := result.Dataset.(*DataAnalyticsResult)
	if !ok {
		t.Fatalf("QueryDataSource(environment-trend).Dataset = %T, want *DataAnalyticsResult", result.Dataset)
	}
	if analytics.Summary.Count != 1 || analytics.Summary.LatestValue != 26.5 {
		t.Fatalf(
			"QueryDataSource(environment-trend) count/latest = %d/%.1f, want 1/26.5",
			analytics.Summary.Count,
			analytics.Summary.LatestValue,
		)
	}
}
