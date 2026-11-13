package service

import (
	"context"
	"fmt"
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

func setupAmisTestService(t *testing.T) (*gorm.DB, *AmisService, context.Context, model.User, model.AppProject) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupAmisTestService() 打开数据库失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.Role{},
		&model.User{},
		&model.AppProject{},
		&model.AppProjectLowcodePage{},
		&model.AmisSSOTicket{},
		&model.Device{},
		&model.TelemetryPoint{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
		&model.DeviceAccessPolicy{},
	); err != nil {
		t.Fatalf("setupAmisTestService() 执行迁移失败: %v", err)
	}

	if err := db.Create(&model.Tenant{
		TenantCode:    defaultTenantCode,
		WorkspaceName: "样板间A工作空间",
		Status:        "active",
		IsCurrent:     true,
	}).Error; err != nil {
		t.Fatalf("setupAmisTestService() 写入默认工作空间失败: %v", err)
	}
	if err := db.Create(&model.Tenant{
		TenantCode:    "sample-room-b",
		WorkspaceName: "样板间B工作空间",
		Status:        "active",
	}).Error; err != nil {
		t.Fatalf("setupAmisTestService() 写入其它工作空间失败: %v", err)
	}
	if err := db.Create(&model.Role{
		TenantCode:      defaultTenantCode,
		Code:            "admin",
		Name:            "管理员",
		PermissionCodes: "app.manage,ide.manage,device.access.manage",
	}).Error; err != nil {
		t.Fatalf("setupAmisTestService() 写入角色失败: %v", err)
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
		t.Fatalf("setupAmisTestService() 写入用户失败: %v", err)
	}

	project := model.AppProject{
		TenantCode:     defaultTenantCode,
		Name:           "全屋灯光 H5",
		ProjectCode:    "lighting-h5",
		TargetType:     "H5",
		Status:         "draft",
		TemplateName:   "智能照明模板",
		OwnerName:      "系统管理员",
		LatestVersion:  "v1.0.0",
		ComponentCount: 1,
		ModuleCount:    1,
	}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("setupAmisTestService() 写入项目失败: %v", err)
	}

	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret:     "test-secret",
		Issuer:     "smart-home-system-test",
		AccessTTL:  time.Hour,
		RefreshTTL: 2 * time.Hour,
	})
	authService := NewAuthService(db, nil, jwtManager)
	deviceService := NewDeviceService(db, nil, nil)
	amisService := NewAmisService(db, nil, jwtManager, authService, deviceService)
	ctx := auth.WithClaims(context.Background(), &auth.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RoleCode: user.RoleCode,
		TokenUse: "access",
	})

	return db, amisService, ctx, user, project
}

func TestAmisSSOTicketDatabaseLifecycle(t *testing.T) {
	db, service, ctx, user, _ := setupAmisTestService(t)

	ticket, err := service.CreateSSOTicket(ctx, user.ID)
	if err != nil {
		t.Fatalf("CreateSSOTicket(%d) error = %v, want nil", user.ID, err)
	}
	if strings.TrimSpace(ticket) == "" {
		t.Fatalf("CreateSSOTicket(%d) = empty ticket, want non-empty", user.ID)
	}

	consumedUserID, err := service.ConsumeSSOTicket(ctx, ticket)
	if err != nil {
		t.Fatalf("ConsumeSSOTicket(%q) error = %v, want nil", ticket, err)
	}
	if consumedUserID != user.ID {
		t.Errorf("ConsumeSSOTicket(%q) user ID = %d, want %d", ticket, consumedUserID, user.ID)
	}

	if _, err := service.ConsumeSSOTicket(ctx, ticket); err == nil {
		t.Errorf("ConsumeSSOTicket(%q) second call error = nil, want used-ticket error", ticket)
	}

	expired := model.AmisSSOTicket{
		Ticket:    "expired-ticket",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-time.Minute),
	}
	if err := db.Create(&expired).Error; err != nil {
		t.Fatalf("Create(expired ticket) error = %v, want nil", err)
	}
	if _, err := service.ConsumeSSOTicket(ctx, expired.Ticket); err == nil {
		t.Errorf("ConsumeSSOTicket(%q) error = nil, want expired-ticket error", expired.Ticket)
	}
}

func TestAmisLoginByUserIDRejectsDisabledUser(t *testing.T) {
	db, service, ctx, user, _ := setupAmisTestService(t)
	if err := db.Model(&model.User{}).Where("id = ?", user.ID).Update("status", "disabled").Error; err != nil {
		t.Fatalf("Update(User.status) error = %v, want nil", err)
	}

	if _, err := service.LoginByUserID(ctx, user.ID); err == nil {
		t.Errorf("LoginByUserID(%d) error = nil, want disabled-user error", user.ID)
	}
}

// TestAmisBuildSessionResultRejectsDisabledUser 验证已打开的 Amis 旧令牌在账号停用后立即失效。
func TestAmisBuildSessionResultRejectsDisabledUser(t *testing.T) {
	db, service, ctx, user, _ := setupAmisTestService(t)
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

func TestAmisProjectPageSaveUpdatesStatisticsAndBindings(t *testing.T) {
	db, service, ctx, _, project := setupAmisTestService(t)
	schemaJSON := `{"type":"page","title":"灯光控制","body":[{"type":"form","title":"灯光表单","api":{"method":"post","url":"/api/v1/devices/1/control"},"onEvent":{"submitSucc":{"actions":[{"actionType":"toast"}]}}},{"type":"smart-dashboard-metric-card","label":"在线设备","apiBinding":"/api/v1/devices"}]}`

	result, err := service.SaveProjectPage(ctx, AmisProjectPageSaveInput{
		ProjectID:  project.ID,
		SchemaJSON: schemaJSON,
		UpdatedBy:  "测试用户",
	})
	if err != nil {
		t.Fatalf("SaveProjectPage(%d) error = %v, want nil", project.ID, err)
	}
	if result.ComponentCount < 3 {
		t.Errorf("SaveProjectPage(%d).ComponentCount = %d, want >= 3", project.ID, result.ComponentCount)
	}
	if len(result.APIBindings) != 2 {
		t.Errorf("SaveProjectPage(%d).APIBindings length = %d, want 2", project.ID, len(result.APIBindings))
	}
	if len(result.LogicBindings) == 0 {
		t.Errorf("SaveProjectPage(%d).LogicBindings length = 0, want > 0", project.ID)
	}

	var savedProject model.AppProject
	if err := db.First(&savedProject, project.ID).Error; err != nil {
		t.Fatalf("First(AppProject, %d) error = %v, want nil", project.ID, err)
	}
	if savedProject.ComponentCount != result.ComponentCount {
		t.Errorf("AppProject.ComponentCount = %d, want %d", savedProject.ComponentCount, result.ComponentCount)
	}

	if _, err := service.SaveProjectPage(ctx, AmisProjectPageSaveInput{
		ProjectID:  project.ID,
		SchemaJSON: `{"type":"page"`,
		UpdatedBy:  "测试用户",
	}); err == nil {
		t.Errorf("SaveProjectPage(%d, invalid JSON) error = nil, want JSON error", project.ID)
	}
}

func TestAmisProjectPageRejectsCrossTenantProject(t *testing.T) {
	db, service, ctx, _, _ := setupAmisTestService(t)
	otherProject := model.AppProject{
		TenantCode:    "sample-room-b",
		Name:          "其它工作空间项目",
		ProjectCode:   "other-h5",
		TargetType:    "H5",
		Status:        "draft",
		OwnerName:     "系统管理员",
		LatestVersion: "v1.0.0",
	}
	if err := db.Create(&otherProject).Error; err != nil {
		t.Fatalf("Create(other tenant project) error = %v, want nil", err)
	}

	if _, err := service.GetProjectPage(ctx, otherProject.ID); !IsAccessError(err) {
		t.Errorf("GetProjectPage(%d) error = %T %[1]v, want AccessError", otherProject.ID, err)
	}
}

func TestAmisProjectPageNormalizesOnlyLegacyOnlineEntityMetric(t *testing.T) {
	db, service, ctx, _, project := setupAmisTestService(t)
	schemaJSON := `{"type":"page","body":[{"type":"smart-dashboard-metric-card","label":"在线设备","value":"${runtime.online_device_count}","unit":"条"},{"type":"smart-dashboard-metric-card","label":"在线设备","value":128,"unit":"台"}]}`
	page := model.AppProjectLowcodePage{
		ProjectID: project.ID, TenantCode: defaultTenantCode, SchemaJSON: schemaJSON, UpdatedBy: "测试用户",
	}
	if err := db.Create(&page).Error; err != nil {
		t.Fatalf("Create(AppProjectLowcodePage) error = %v, want nil", err)
	}
	originalUpdatedAt := page.UpdatedAt

	result, err := service.GetProjectPage(ctx, project.ID)
	if err != nil {
		t.Fatalf("GetProjectPage(%d) error = %v, want nil", project.ID, err)
	}
	if !strings.Contains(result.SchemaJSON, `"label":"${runtime.online_metric_label}","level":"${runtime.online_metric_level}","type":"smart-dashboard-metric-card","unit":"条","value":"${runtime.online_device_count}"`) {
		t.Errorf("GetProjectPage(%d).SchemaJSON did not normalize the legacy runtime metric: %s", project.ID, result.SchemaJSON)
	}
	if !strings.Contains(result.SchemaJSON, `"label":"在线设备","type":"smart-dashboard-metric-card","unit":"台","value":128`) {
		t.Errorf("GetProjectPage(%d).SchemaJSON changed a user-defined metric: %s", project.ID, result.SchemaJSON)
	}

	var savedPage model.AppProjectLowcodePage
	if err := db.First(&savedPage, page.ID).Error; err != nil {
		t.Fatalf("First(AppProjectLowcodePage, %d) error = %v, want nil", page.ID, err)
	}
	if savedPage.SchemaJSON != result.SchemaJSON {
		t.Errorf("saved SchemaJSON was not migrated, got %s", savedPage.SchemaJSON)
	}
	if !savedPage.UpdatedAt.Equal(originalUpdatedAt) {
		t.Errorf("compatibility migration changed UpdatedAt from %v to %v", originalUpdatedAt, savedPage.UpdatedAt)
	}
}

func TestProjectListWithoutTargetFilterIncludesWebAndH5(t *testing.T) {
	db, amisService, ctx, _, _ := setupAmisTestService(t)
	projectService := NewProjectService(db, nil, amisService)
	if _, err := projectService.CreateProject(ctx, ProjectInput{
		Name:        "移动端项目",
		ProjectCode: "mobile-project",
		TargetType:  "H5",
		Status:      "draft",
	}); err != nil {
		t.Fatalf("创建 H5 项目测试数据失败: %v", err)
	}
	if _, err := projectService.CreateProject(ctx, ProjectInput{
		Name:        "桌面端项目",
		ProjectCode: "web-project",
		TargetType:  "Web",
		Status:      "draft",
	}); err != nil {
		t.Fatalf("创建 Web 项目测试数据失败: %v", err)
	}

	allProjects, err := projectService.ListProjects(ctx, ProjectListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("查询全部应用项目失败: %v", err)
	}
	if allProjects.Total != 3 {
		t.Errorf("空目标类型筛选返回项目数 = %d，期望同时包含 Web 与 H5 共 3 个", allProjects.Total)
	}

	h5Projects, err := projectService.ListProjects(ctx, ProjectListQuery{Page: 1, PageSize: 20, TargetType: "H5"})
	if err != nil {
		t.Fatalf("查询 H5 应用项目失败: %v", err)
	}
	if h5Projects.Total != 2 || len(h5Projects.Items) != 2 {
		t.Errorf("H5 目标类型筛选结果不正确: %#v", h5Projects)
		return
	}
	for _, project := range h5Projects.Items {
		if project.TargetType != "H5" {
			t.Errorf("H5 筛选混入了其它目标类型项目: %#v", project)
		}
	}
}

// TestProjectCapacitySupportsAtLeastTwentyPerUser 验证同一用户在当前工作空间可创建不少于 20 个应用项目。
func TestProjectCapacitySupportsAtLeastTwentyPerUser(t *testing.T) {
	db, amisService, ctx, _, _ := setupAmisTestService(t)
	projectService := NewProjectService(db, nil, amisService)

	// 使用同一登录上下文依次创建 20 个项目，覆盖 Web 与 H5 两种合同目标端。
	for index := 1; index <= 20; index++ {
		targetType := "Web"
		if index%2 == 0 {
			targetType = "H5"
		}
		if _, err := projectService.CreateProject(ctx, ProjectInput{
			Name:        fmt.Sprintf("容量验证项目 %02d", index),
			ProjectCode: fmt.Sprintf("capacity-project-%02d", index),
			TargetType:  targetType,
		}); err != nil {
			t.Fatalf("创建第 %d 个容量验证项目失败: %v", index, err)
		}
	}

	// 测试基线已有 1 个项目，因此查询结果应完整返回 21 条当前工作空间记录。
	projects, err := projectService.ListProjects(ctx, ProjectListQuery{Page: 1, PageSize: 100})
	if err != nil {
		t.Fatalf("查询容量验证项目失败: %v", err)
	}
	if projects.Total != 21 || len(projects.Items) != 21 {
		t.Fatalf("容量验证项目总数/当前页数量 = %d/%d，期望 21/21", projects.Total, len(projects.Items))
	}
}

func TestProjectCreateUsesActualDefaultLowCodeSchemaStatistics(t *testing.T) {
	db, amisService, ctx, _, _ := setupAmisTestService(t)
	projectService := NewProjectService(db, nil, amisService)

	created, err := projectService.CreateProject(ctx, ProjectInput{
		Name:           "低代码统计一致性项目",
		ProjectCode:    "lowcode-statistics-consistency",
		TargetType:     "Web",
		Status:         "draft",
		ModuleCount:    10,
		ComponentCount: 32,
		OwnerName:      "测试用户",
	})
	if err != nil {
		t.Fatalf("CreateProject() error = %v, want nil", err)
	}

	page, err := amisService.GetProjectPage(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetProjectPage(%d) error = %v, want nil", created.ID, err)
	}
	if created.ComponentCount != page.ComponentCount || created.ModuleCount != page.ModuleCount {
		t.Errorf(
			"CreateProject() statistics = %d/%d, default page = %d/%d, want equal",
			created.ComponentCount,
			created.ModuleCount,
			page.ComponentCount,
			page.ModuleCount,
		)
	}
	if created.ComponentCount == 32 && created.ModuleCount == 10 {
		t.Errorf("CreateProject() retained wizard estimates 32/10, want actual default Schema statistics")
	}
}

func TestProjectLifecycleFieldsOnlyChangeThroughBusinessServices(t *testing.T) {
	db, amisService, ctx, _, _ := setupAmisTestService(t)
	projectService := NewProjectService(db, nil, amisService)

	created, err := projectService.CreateProject(ctx, ProjectInput{
		Name:           "生命周期可信边界项目",
		ProjectCode:    "trusted-project-lifecycle",
		TargetType:     "H5",
		Status:         "published",
		ModuleCount:    88,
		ComponentCount: 99,
		Domain:         "https://forged.example.test",
		LatestVersion:  "v9.9.9",
	})
	if err != nil {
		t.Fatalf("CreateProject() error = %v, want nil", err)
	}
	if created.Status != "draft" || created.Domain != "" || created.LatestVersion != "v1.0.0" {
		t.Errorf("CreateProject() lifecycle = %q / %q / %q, want draft / empty / v1.0.0", created.Status, created.Domain, created.LatestVersion)
	}
	if created.ModuleCount == 88 || created.ComponentCount == 99 {
		t.Errorf("CreateProject() retained forged statistics = %d / %d", created.ModuleCount, created.ComponentCount)
	}

	publishedAt := time.Now().UTC().Truncate(time.Second)
	if err := db.Model(&model.AppProject{}).
		Where("id = ?", created.ID).
		Updates(map[string]any{
			"status":            "published",
			"domain":            "http://example.test/h5/real-release",
			"latest_version":    "v1.2.3",
			"last_published_at": publishedAt,
			"module_count":      7,
			"component_count":   18,
		}).Error; err != nil {
		t.Fatalf("Updates(AppProject lifecycle) error = %v, want nil", err)
	}

	updated, err := projectService.UpdateProject(ctx, created.ID, ProjectInput{
		Name:           "生命周期可信边界项目已编辑",
		ProjectCode:    created.ProjectCode,
		TargetType:     created.TargetType,
		Status:         "archived",
		ModuleCount:    1,
		ComponentCount: 2,
		Domain:         "https://forged-again.example.test",
		LatestVersion:  "v0.0.1",
		OwnerName:      created.OwnerName,
		Description:    "只更新基础资料",
		EntryPath:      created.EntryPath,
	})
	if err != nil {
		t.Fatalf("UpdateProject() error = %v, want nil", err)
	}
	if updated.Status != "published" || updated.Domain != "http://example.test/h5/real-release" || updated.LatestVersion != "v1.2.3" {
		t.Errorf("UpdateProject() overwrote lifecycle = %q / %q / %q", updated.Status, updated.Domain, updated.LatestVersion)
	}
	if updated.ModuleCount != 7 || updated.ComponentCount != 18 || updated.LastPublishedAt == nil {
		t.Errorf("UpdateProject() overwrote system statistics or publish time = %#v", updated)
	}
}

func TestProjectBundleImportRollsBackWholeBatchOnConflict(t *testing.T) {
	db, amisService, ctx, _, _ := setupAmisTestService(t)
	projectService := NewProjectService(db, nil, amisService)

	_, err := projectService.ImportProjectBundles(ctx, []ProjectImportInput{
		{
			ProjectInput: ProjectInput{
				Name:        "应整体回滚的首个项目",
				ProjectCode: "transaction-import-first",
				TargetType:  "H5",
			},
			LowCodePage: &AmisProjectImportPayload{
				SchemaJSON: `{"type":"page","title":"批量导入事务测试"}`,
			},
		},
		{
			ProjectInput: ProjectInput{
				Name:        "编码冲突项目",
				ProjectCode: "lighting-h5",
				TargetType:  "H5",
			},
		},
	})
	if err == nil {
		t.Fatal("ImportProjectBundles() error = nil, want duplicate project code error")
	}

	// 第二条项目冲突时，第一条项目及其低代码页面均不得残留。
	var projectCount int64
	if err := db.Model(&model.AppProject{}).
		Where("project_code = ?", "transaction-import-first").
		Count(&projectCount).Error; err != nil {
		t.Fatalf("Count(AppProject) error = %v, want nil", err)
	}
	if projectCount != 0 {
		t.Errorf("ImportProjectBundles() retained %d project records, want 0", projectCount)
	}

	var pageCount int64
	if err := db.Model(&model.AppProjectLowcodePage{}).
		Where("schema_json LIKE ?", "%批量导入事务测试%").
		Count(&pageCount).Error; err != nil {
		t.Fatalf("Count(AppProjectLowcodePage) error = %v, want nil", err)
	}
	if pageCount != 0 {
		t.Errorf("ImportProjectBundles() retained %d low-code page records, want 0", pageCount)
	}
}

func TestProjectCodeIsUniqueWithinCurrentWorkspace(t *testing.T) {
	db, amisService, ctx, _, existingProject := setupAmisTestService(t)
	projectService := NewProjectService(db, nil, amisService)

	if _, err := projectService.CreateProject(ctx, ProjectInput{
		Name:        "同空间重复编码项目",
		ProjectCode: existingProject.ProjectCode,
		TargetType:  "Web",
	}); err == nil {
		t.Fatalf("CreateProject(%q in current workspace) error = nil, want duplicate code error", existingProject.ProjectCode)
	}

	otherWorkspaceContext := withInternalTenant(ctx, "sample-room-b")
	created, err := projectService.CreateProject(otherWorkspaceContext, ProjectInput{
		Name:        "其它工作空间同编码项目",
		ProjectCode: existingProject.ProjectCode,
		TargetType:  "H5",
	})
	if err != nil {
		t.Fatalf("CreateProject(%q in another workspace) error = %v, want nil", existingProject.ProjectCode, err)
	}
	if created.TenantCode != "sample-room-b" {
		t.Errorf("CreateProject(%q).TenantCode = %q, want %q", existingProject.ProjectCode, created.TenantCode, "sample-room-b")
	}
}

func TestAmisDashboardRuntimeEmptyWorkspaceUsesRealZeroValues(t *testing.T) {
	_, service, ctx, _, _ := setupAmisTestService(t)

	runtime, err := service.GetDashboardRuntime(ctx)
	if err != nil {
		t.Fatalf("GetDashboardRuntime() error = %v, want nil", err)
	}

	if runtime.OnlineDeviceCount != 0 || runtime.RealEntityCount != 0 || runtime.RealPowerValue != 0 || runtime.ActiveAlertCount != 0 {
		t.Errorf(
			"GetDashboardRuntime() counts = online:%d real:%d power:%v alert:%d, want all zero",
			runtime.OnlineDeviceCount,
			runtime.RealEntityCount,
			runtime.RealPowerValue,
			runtime.ActiveAlertCount,
		)
	}
	if len(runtime.TrendValues) != 0 || len(runtime.RoomItems) != 0 || len(runtime.AlertItems) != 0 || len(runtime.SceneActions) != 0 {
		t.Errorf(
			"GetDashboardRuntime() list lengths = trend:%d rooms:%d alerts:%d scenes:%d, want all zero",
			len(runtime.TrendValues),
			len(runtime.RoomItems),
			len(runtime.AlertItems),
			len(runtime.SceneActions),
		)
	}
	if runtime.Status != "暂无真实接入" {
		t.Errorf("GetDashboardRuntime().Status = %q, want %q", runtime.Status, "暂无真实接入")
	}
	if runtime.StatusSource != "snapshot" {
		t.Errorf("GetDashboardRuntime().StatusSource = %q, want snapshot", runtime.StatusSource)
	}
}

func TestAmisDashboardRuntimeHonorsUserDeviceAccessScope(t *testing.T) {
	db, service, _, _, _ := setupAmisTestService(t)
	if err := db.Create(&model.Role{
		TenantCode:      defaultTenantCode,
		Code:            "runtime-developer",
		Name:            "运行态开发者",
		PermissionCodes: "ide.manage,device.view",
	}).Error; err != nil {
		t.Fatalf("Create(runtime developer role) error = %v, want nil", err)
	}
	user := model.User{
		Username:     "runtime-developer",
		DisplayName:  "运行态开发者",
		PasswordHash: "hash",
		RoleCode:     "runtime-developer",
		TenantCode:   defaultTenantCode,
		Status:       "active",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("Create(runtime developer user) error = %v, want nil", err)
	}
	ctx := auth.WithClaims(context.Background(), &auth.Claims{
		UserID: user.ID, Username: user.Username, RoleCode: user.RoleCode, TokenUse: "access",
	})
	now := time.Now()
	devices := []model.Device{
		{TenantCode: defaultTenantCode, Name: "授权筒灯", ProductKey: "authorized-ha-light", Category: "light", Status: "online", GroupName: "授权区域", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal, ExternalDeviceID: "light.authorized", LastSyncAt: &now},
		{TenantCode: defaultTenantCode, Name: "未授权诊断实体", ProductKey: "unauthorized-ha-sensor", Category: "sensor", Status: "offline", GroupName: "未授权区域", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal, ExternalDeviceID: "sensor.unauthorized", LastSyncAt: &now},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(runtime devices) error = %v, want nil", err)
	}
	telemetry := []model.TelemetryPoint{
		{DeviceID: devices[0].ID, DeviceName: devices[0].Name, ProductKey: devices[0].ProductKey, TenantCode: defaultTenantCode, SourceType: "home-assistant", MetricType: "power", NumericValue: 8.5, Unit: "W", ReportedAt: now},
		{DeviceID: devices[1].ID, DeviceName: devices[1].Name, ProductKey: devices[1].ProductKey, TenantCode: defaultTenantCode, SourceType: "home-assistant", MetricType: "power", NumericValue: 99, Unit: "W", ReportedAt: now.Add(time.Second)},
	}
	if err := db.Create(&telemetry).Error; err != nil {
		t.Fatalf("Create(runtime telemetry) error = %v, want nil", err)
	}

	emptyRuntime, err := service.GetDashboardRuntime(ctx)
	if err != nil {
		t.Fatalf("GetDashboardRuntime(no policy) error = %v, want nil", err)
	}
	if emptyRuntime.Status != "暂无授权设备" || emptyRuntime.RealEntityCount != 0 || emptyRuntime.RealTelemetryCount != 0 {
		t.Fatalf("GetDashboardRuntime(no policy) = status %q entities %d telemetry %d, want restricted empty state", emptyRuntime.Status, emptyRuntime.RealEntityCount, emptyRuntime.RealTelemetryCount)
	}

	if err := db.Create(&model.DeviceAccessPolicy{
		TenantCode: defaultTenantCode, TenantName: "实训工作空间", TargetType: "user", TargetID: user.ID,
		TargetCode: user.Username, TargetName: user.DisplayName, AccessLevel: deviceAccessLevelView,
		DeviceIDs: joinUintIDs([]uint{devices[0].ID}), DeviceNames: devices[0].Name,
	}).Error; err != nil {
		t.Fatalf("Create(runtime user policy) error = %v, want nil", err)
	}
	authorizedRuntime, err := service.GetDashboardRuntime(ctx)
	if err != nil {
		t.Fatalf("GetDashboardRuntime(view policy) error = %v, want nil", err)
	}
	if authorizedRuntime.RealEntityCount != 1 || authorizedRuntime.RealControllableCount != 1 || authorizedRuntime.RealTelemetryCount != 1 || authorizedRuntime.RealPowerValue != 8.5 {
		t.Fatalf(
			"GetDashboardRuntime(view policy) = entities %d controllable %d telemetry %d power %v, want 1/1/1/8.5",
			authorizedRuntime.RealEntityCount,
			authorizedRuntime.RealControllableCount,
			authorizedRuntime.RealTelemetryCount,
			authorizedRuntime.RealPowerValue,
		)
	}
	if strings.Contains(strings.Join(authorizedRuntime.RoomItems, "\n"), "未授权区域") || authorizedRuntime.ActiveAlertCount != 0 {
		t.Errorf("GetDashboardRuntime(view policy) exposes unauthorized state: rooms=%v alerts=%v", authorizedRuntime.RoomItems, authorizedRuntime.AlertItems)
	}
}

func TestAmisDashboardRuntimeSeparatesRealDataAndTenantScope(t *testing.T) {
	db, service, ctx, _, _ := setupAmisTestService(t)
	now := time.Now()
	devices := []model.Device{
		{
			TenantCode:       defaultTenantCode,
			Name:             "真实筒灯",
			ProductKey:       "ha-light-real",
			Category:         "light",
			Status:           "online",
			GroupName:        "实训空间",
			GatewayCode:      "ha-training-room-a",
			ProtocolType:     "home_assistant",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "light.real_training_light",
			LastSyncAt:       &now,
		},
		{
			TenantCode:       defaultTenantCode,
			Name:             "网关诊断实体",
			ProductKey:       "ha-sensor-real",
			Category:         "sensor",
			Status:           "offline",
			GroupName:        "实训空间",
			GatewayCode:      "ha-training-room-a",
			ProtocolType:     "home_assistant",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "sensor.real_gateway_ip",
			LastSyncAt:       &now,
		},
		{
			TenantCode:   defaultTenantCode,
			Name:         "平台样例灯",
			ProductKey:   "sample-light",
			Category:     "light",
			Status:       "online",
			GatewayCode:  "gateway-room-a-main",
			ProtocolType: "zigbee",
			SourceType:   "zigbee_bridge",
		},
		{
			TenantCode:       "sample-room-b",
			Name:             "其它工作空间真实灯",
			ProductKey:       "other-real-light",
			Category:         "light",
			Status:           "online",
			GatewayCode:      "ha-other-room",
			ProtocolType:     "home_assistant",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "light.other_room_light",
			LastSyncAt:       &now,
		},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(devices) error = %v, want nil", err)
	}

	telemetry := []model.TelemetryPoint{
		{
			DeviceID:     devices[0].ID,
			DeviceName:   devices[0].Name,
			ProductKey:   devices[0].ProductKey,
			TenantCode:   defaultTenantCode,
			SourceType:   "home-assistant",
			MetricType:   "power",
			NumericValue: 12.5,
			Unit:         "W",
			ReportedAt:   now,
		},
		{
			DeviceID:     devices[2].ID,
			DeviceName:   devices[2].Name,
			ProductKey:   devices[2].ProductKey,
			TenantCode:   defaultTenantCode,
			SourceType:   "device_report",
			MetricType:   "power",
			NumericValue: 999,
			Unit:         "W",
			ReportedAt:   now.Add(time.Second),
		},
		{
			DeviceID:     devices[3].ID,
			DeviceName:   devices[3].Name,
			ProductKey:   devices[3].ProductKey,
			TenantCode:   "sample-room-b",
			SourceType:   "home-assistant",
			MetricType:   "power",
			NumericValue: 888,
			Unit:         "W",
			ReportedAt:   now.Add(2 * time.Second),
		},
	}
	if err := db.Create(&telemetry).Error; err != nil {
		t.Fatalf("Create(telemetry) error = %v, want nil", err)
	}

	scenes := []model.SmartScene{
		{
			TenantCode:    defaultTenantCode,
			Name:          "回家模式",
			SceneCode:     "home-mode",
			Status:        "enabled",
			TriggerType:   "manual",
			ActionSummary: "打开真实筒灯",
			ExecuteCount:  2,
		},
		{
			TenantCode:    defaultTenantCode,
			Name:          "已停用样例",
			SceneCode:     "disabled-mode",
			Status:        "disabled",
			TriggerType:   "manual",
			ActionSummary: "不应展示",
		},
		{
			TenantCode:    "sample-room-b",
			Name:          "其它工作空间场景",
			SceneCode:     "other-mode",
			Status:        "enabled",
			TriggerType:   "manual",
			ActionSummary: "不应跨租户展示",
		},
	}
	if err := db.Create(&scenes).Error; err != nil {
		t.Fatalf("Create(scenes) error = %v, want nil", err)
	}
	if err := db.Create(&model.SmartSceneExecution{
		TenantCode:    defaultTenantCode,
		SceneID:       scenes[0].ID,
		SceneCode:     scenes[0].SceneCode,
		TriggerSource: "manual",
		ResultStatus:  "success",
		ResultMessage: "场景已完成真实执行记录写入",
		ActionResults: []model.SmartSceneActionResult{
			{
				DeviceKey: devices[0].ProductKey,
				Command:   "turn_on",
				Status:    "success",
				Message:   "真实筒灯已开启",
			},
		},
		ExecutedBy: "测试用户",
		DurationMS: 12,
		CreatedAt:  now,
	}).Error; err != nil {
		t.Fatalf("Create(SmartSceneExecution) error = %v, want nil", err)
	}

	runtime, err := service.GetDashboardRuntime(ctx)
	if err != nil {
		t.Fatalf("GetDashboardRuntime() error = %v, want nil", err)
	}

	if runtime.OnlineDeviceCount != 1 {
		t.Errorf("GetDashboardRuntime().OnlineDeviceCount = %d, want 1", runtime.OnlineDeviceCount)
	}
	if runtime.OnlineDeviceTrend != "2 条真实接入实体，其中 1 条最近同步为在线" {
		t.Errorf("GetDashboardRuntime().OnlineDeviceTrend = %q, want real entity summary", runtime.OnlineDeviceTrend)
	}
	if runtime.StatusSource != "snapshot" || !strings.Contains(runtime.SyncText, "快照") {
		t.Errorf("GetDashboardRuntime() status source/text = %q/%q, want snapshot semantics", runtime.StatusSource, runtime.SyncText)
	}
	if !runtime.SnapshotFresh || runtime.SnapshotAgeSeconds > 2 {
		t.Errorf("GetDashboardRuntime() snapshot = fresh:%v age:%d, want fresh", runtime.SnapshotFresh, runtime.SnapshotAgeSeconds)
	}
	if runtime.RealEntityCount != 2 || runtime.RealControllableCount != 1 || runtime.RealReadOnlyCount != 1 {
		t.Errorf(
			"GetDashboardRuntime() real counts = entities:%d controllable:%d readonly:%d, want 2/1/1",
			runtime.RealEntityCount,
			runtime.RealControllableCount,
			runtime.RealReadOnlyCount,
		)
	}
	if runtime.RealPowerValue != 12.5 || runtime.RealTelemetryCount != 1 {
		t.Errorf(
			"GetDashboardRuntime() telemetry = power:%v count:%d, want 12.5/1",
			runtime.RealPowerValue,
			runtime.RealTelemetryCount,
		)
	}
	if runtime.ActiveAlertCount != 1 || len(runtime.AlertItems) != 1 || !strings.Contains(runtime.AlertItems[0], "网关诊断实体") {
		t.Errorf(
			"GetDashboardRuntime() alerts = count:%d items:%v, want one real offline entity",
			runtime.ActiveAlertCount,
			runtime.AlertItems,
		)
	}
	if len(runtime.RoomItems) != 1 || !strings.Contains(runtime.RoomItems[0], "2 条实体 · 1 条最近同步在线") {
		t.Errorf("GetDashboardRuntime().RoomItems = %v, want one real-room summary", runtime.RoomItems)
	}
	if len(runtime.SceneActions) != 1 ||
		!strings.Contains(runtime.SceneActions[0], "回家模式") ||
		!strings.Contains(runtime.SceneActions[0], "真实执行记录") {
		t.Errorf("GetDashboardRuntime().SceneActions = %v, want only current enabled scene", runtime.SceneActions)
	}
}

func TestAmisDashboardRuntimeDowngradesExpiredSnapshot(t *testing.T) {
	db, service, ctx, _, _ := setupAmisTestService(t)
	staleAt := time.Now().Add(-deviceStatusSnapshotFreshWindow - time.Minute)
	device := model.Device{
		TenantCode: defaultTenantCode, Name: "历史离线诊断实体", ProductKey: "stale-ha-sensor",
		Category: "sensor", Status: "offline", GroupName: "实训空间", SourceType: "home-assistant",
		SourceKind: model.DeviceSourceKindReal, ExternalDeviceID: "sensor.stale_diagnostic", LastSyncAt: &staleAt,
	}
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("写入过期快照设备失败: %v", err)
	}

	runtime, err := service.GetDashboardRuntime(ctx)
	if err != nil {
		t.Fatalf("GetDashboardRuntime(expired snapshot) error = %v, want nil", err)
	}
	if runtime.SnapshotFresh || runtime.Status != "历史状态快照" || runtime.ActiveAlertCount != 0 {
		t.Fatalf("GetDashboardRuntime(expired snapshot) = %+v, want historical state without active alerts", runtime)
	}
	if runtime.SnapshotExceptionCount != 1 || runtime.OnlineMetricLevel != "muted" || runtime.AlertMetricLabel != "历史异常" {
		t.Fatalf("GetDashboardRuntime(expired snapshot) metrics = exceptions:%d onlineLevel:%q alertLabel:%q", runtime.SnapshotExceptionCount, runtime.OnlineMetricLevel, runtime.AlertMetricLabel)
	}
	if !strings.Contains(strings.Join(runtime.AlertItems, "\n"), "历史快照记录") || !strings.Contains(strings.Join(runtime.RoomItems, "\n"), "当前状态未知") {
		t.Fatalf("GetDashboardRuntime(expired snapshot) history labels missing: alerts=%v rooms=%v", runtime.AlertItems, runtime.RoomItems)
	}
}

func TestNormalizeLegacyAmisSchemaMigratesOnlyKnownSnapshotMetrics(t *testing.T) {
	schema := `{"body":[
		{"type":"smart-dashboard-metric-card","label":"最近同步在线","value":"${runtime.online_device_count}","level":"success"},
		{"type":"smart-dashboard-metric-card","label":"待处理告警","value":"${runtime.active_alert_count}","level":"warning"},
		{"type":"smart-dashboard-metric-card","label":"待处理告警","value":"${custom.alert_count}","level":"danger"}
	]}`

	normalized, changed, err := normalizeLegacyAmisSchema(schema)
	if err != nil || !changed {
		t.Fatalf("normalizeLegacyAmisSchema() = changed:%v error:%v, want migrated", changed, err)
	}
	if !strings.Contains(normalized, "${runtime.online_metric_label}") ||
		!strings.Contains(normalized, "${runtime.snapshot_exception_count}") ||
		!strings.Contains(normalized, "${custom.alert_count}") {
		t.Fatalf("normalizeLegacyAmisSchema() = %s, want dynamic defaults and untouched custom metric", normalized)
	}
}

func TestAmisDashboardRuntimeFiltersSceneExecutionsByRealDeviceSource(t *testing.T) {
	db, service, ctx, _, _ := setupAmisTestService(t)
	now := time.Now()
	devices := []model.Device{
		{
			TenantCode:       defaultTenantCode,
			Name:             "真实筒灯",
			ProductKey:       "ha-real-light",
			Category:         "light",
			Status:           "online",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "light.real_light",
		},
		{
			TenantCode: defaultTenantCode,
			Name:       "平台样例灯",
			ProductKey: "sample-light",
			Category:   "light",
			Status:     "online",
			SourceType: "zigbee_bridge",
		},
		{
			TenantCode:       "sample-room-b",
			Name:             "其它工作空间真实灯",
			ProductKey:       "other-real-light",
			Category:         "light",
			Status:           "online",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "light.other_real_light",
		},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("写入设备测试数据失败: %v", err)
	}

	scenes := []model.SmartScene{
		{
			TenantCode:  defaultTenantCode,
			Name:        "真实照明场景",
			SceneCode:   "real-light-scene",
			Status:      "enabled",
			TriggerType: "manual",
		},
		{
			TenantCode:  defaultTenantCode,
			Name:        "平台样例场景",
			SceneCode:   "sample-light-scene",
			Status:      "enabled",
			TriggerType: "manual",
		},
		{
			TenantCode:  defaultTenantCode,
			Name:        "待删除真实场景",
			SceneCode:   "deleted-real-scene",
			Status:      "enabled",
			TriggerType: "manual",
		},
		{
			TenantCode:  "sample-room-b",
			Name:        "其它工作空间场景",
			SceneCode:   "other-real-scene",
			Status:      "enabled",
			TriggerType: "manual",
		},
	}
	if err := db.Create(&scenes).Error; err != nil {
		t.Fatalf("写入场景测试数据失败: %v", err)
	}

	executions := []model.SmartSceneExecution{
		{
			TenantCode:    defaultTenantCode,
			SceneID:       scenes[0].ID,
			SceneCode:     scenes[0].SceneCode,
			TriggerSource: "manual",
			ResultStatus:  "success",
			ResultMessage: "真实设备执行成功",
			ActionResults: []model.SmartSceneActionResult{{DeviceKey: devices[0].ProductKey, Command: "turn_on", Status: "success"}},
			CreatedAt:     now.Add(-3 * time.Minute),
		},
		{
			TenantCode:    defaultTenantCode,
			SceneID:       scenes[1].ID,
			SceneCode:     scenes[1].SceneCode,
			TriggerSource: "manual",
			ResultStatus:  "success",
			ResultMessage: "平台样例执行不应展示",
			ActionResults: []model.SmartSceneActionResult{{DeviceKey: devices[1].ProductKey, Command: "turn_on", Status: "success"}},
			CreatedAt:     now.Add(-2 * time.Minute),
		},
		{
			TenantCode:    "sample-room-b",
			SceneID:       scenes[3].ID,
			SceneCode:     scenes[3].SceneCode,
			TriggerSource: "manual",
			ResultStatus:  "success",
			ResultMessage: "其它工作空间执行不应展示",
			ActionResults: []model.SmartSceneActionResult{{DeviceKey: devices[2].ProductKey, Command: "turn_on", Status: "success"}},
			CreatedAt:     now.Add(-time.Minute),
		},
		{
			TenantCode:    defaultTenantCode,
			SceneID:       scenes[2].ID,
			SceneCode:     scenes[2].SceneCode,
			TriggerSource: "manual",
			ResultStatus:  "success",
			ResultMessage: "已删除场景的真实执行仍应保留",
			ActionResults: []model.SmartSceneActionResult{{DeviceKey: devices[0].ExternalDeviceID, Command: "turn_off", Status: "success"}},
			CreatedAt:     now,
		},
	}
	if err := db.Create(&executions).Error; err != nil {
		t.Fatalf("写入场景执行测试数据失败: %v", err)
	}
	if err := db.Delete(&scenes[2]).Error; err != nil {
		t.Fatalf("删除场景测试数据失败: %v", err)
	}

	runtime, err := service.GetDashboardRuntime(ctx)
	if err != nil {
		t.Fatalf("查询低代码真实运行数据失败: %v", err)
	}
	if len(runtime.SceneActions) != 2 {
		t.Fatalf("真实场景执行记录数量 = %d，期望 2，实际内容: %v", len(runtime.SceneActions), runtime.SceneActions)
	}
	joinedActions := strings.Join(runtime.SceneActions, "\n")
	if !strings.Contains(joinedActions, "真实照明场景") || !strings.Contains(joinedActions, "deleted-real-scene") {
		t.Errorf("真实场景及已删除场景历史未完整保留: %v", runtime.SceneActions)
	}
	if strings.Contains(joinedActions, "平台样例") || strings.Contains(joinedActions, "其它工作空间") {
		t.Errorf("真实运行数据混入平台样例或其它工作空间记录: %v", runtime.SceneActions)
	}
}
