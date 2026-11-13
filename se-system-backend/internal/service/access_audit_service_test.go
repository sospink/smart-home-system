package service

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

type accessAuditFixture struct {
	db          *gorm.DB
	ctx         context.Context
	currentUser model.User
	otherUser   model.User
	currentApp  model.AppProject
	otherApp    model.AppProject
	currentDev  model.Device
	otherDev    model.Device
}

func setupAccessAuditFixture(t *testing.T) accessAuditFixture {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupAccessAuditFixture() 打开数据库失败: %v", err)
	}

	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.Role{},
		&model.User{},
		&model.Device{},
		&model.AppProject{},
		&model.DeviceAccessPolicy{},
		&model.AuditLog{},
	); err != nil {
		t.Fatalf("setupAccessAuditFixture() 执行迁移失败: %v", err)
	}

	if err := db.Create(&[]model.Tenant{
		{TenantCode: defaultTenantCode, Name: "样板间A", WorkspaceName: "样板间A工作空间", Status: "active", IsCurrent: true},
		{TenantCode: "sample-room-b", Name: "样板间B", WorkspaceName: "样板间B工作空间", Status: "active"},
	}).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 写入工作空间失败: %v", err)
	}

	if err := db.Create(&[]model.Role{
		{TenantCode: defaultTenantCode, Code: "admin", Name: "管理员", PermissionCodes: "tenant.manage,device.manage,device.access.manage,role.manage"},
		{TenantCode: defaultTenantCode, Code: "developer", Name: "开发者", PermissionCodes: "device.view"},
		{TenantCode: "sample-room-b", Code: "developer", Name: "其它开发者", PermissionCodes: "device.view"},
	}).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 写入角色失败: %v", err)
	}

	passwordHash, err := auth.HashPassword("change_me")
	if err != nil {
		t.Fatalf("setupAccessAuditFixture() 生成密码哈希失败: %v", err)
	}
	currentUser := model.User{Username: "admin-a", DisplayName: "管理员A", PasswordHash: passwordHash, RoleCode: "admin", TenantCode: defaultTenantCode, Status: "active"}
	otherUser := model.User{Username: "dev-b", DisplayName: "开发者B", PasswordHash: passwordHash, RoleCode: "developer", TenantCode: "sample-room-b", Status: "active"}
	disabledUser := model.User{Username: "disabled-a", DisplayName: "停用用户", PasswordHash: passwordHash, RoleCode: "developer", TenantCode: defaultTenantCode, Status: "disabled"}
	if err := db.Create(&[]model.User{currentUser, otherUser, disabledUser}).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 写入用户失败: %v", err)
	}
	if err := db.Where("username = ?", currentUser.Username).First(&currentUser).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 查询当前用户失败: %v", err)
	}
	if err := db.Where("username = ?", otherUser.Username).First(&otherUser).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 查询其它用户失败: %v", err)
	}

	currentDev := model.Device{Name: "客厅主灯", ProductKey: "pk-light-a", Category: "智能照明", TenantCode: defaultTenantCode, Status: "online"}
	otherDev := model.Device{Name: "其它工作空间灯", ProductKey: "pk-light-b", Category: "智能照明", TenantCode: "sample-room-b", Status: "online"}
	if err := db.Create(&[]model.Device{currentDev, otherDev}).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 写入设备失败: %v", err)
	}
	if err := db.Where("product_key = ?", currentDev.ProductKey).First(&currentDev).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 查询当前设备失败: %v", err)
	}
	if err := db.Where("product_key = ?", otherDev.ProductKey).First(&otherDev).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 查询其它设备失败: %v", err)
	}

	currentApp := model.AppProject{TenantCode: defaultTenantCode, Name: "照明工作台", ProjectCode: "lighting-workbench", TargetType: "Web", Status: "active", OwnerName: "管理员A"}
	otherApp := model.AppProject{TenantCode: "sample-room-b", Name: "其它工作台", ProjectCode: "other-workbench", TargetType: "Web", Status: "active", OwnerName: "开发者B"}
	if err := db.Create(&[]model.AppProject{currentApp, otherApp}).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 写入应用项目失败: %v", err)
	}
	if err := db.Where("project_code = ?", currentApp.ProjectCode).First(&currentApp).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 查询当前应用失败: %v", err)
	}
	if err := db.Where("project_code = ?", otherApp.ProjectCode).First(&otherApp).Error; err != nil {
		t.Fatalf("setupAccessAuditFixture() 查询其它应用失败: %v", err)
	}

	ctx := auth.WithClaims(context.Background(), &auth.Claims{
		UserID:   currentUser.ID,
		Username: currentUser.Username,
		RoleCode: currentUser.RoleCode,
		TokenUse: "access",
	})

	return accessAuditFixture{
		db:          db,
		ctx:         ctx,
		currentUser: currentUser,
		otherUser:   otherUser,
		currentApp:  currentApp,
		otherApp:    otherApp,
		currentDev:  currentDev,
		otherDev:    otherDev,
	}
}

func TestTenantRoleAndDeviceAccessServicesEnforceWorkspaceScope(t *testing.T) {
	fixture := setupAccessAuditFixture(t)
	tenantService := NewTenantService(fixture.db, nil)
	roleService := NewRoleService(fixture.db, nil)
	deviceAccessService := NewDeviceAccessService(fixture.db, nil)

	tenants, err := tenantService.ListTenants(fixture.ctx, TenantListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTenants() error = %v, want nil", err)
	}
	if tenants.Total != 2 {
		t.Fatalf("ListTenants().Total = %d, want 2", tenants.Total)
	}
	var hasCurrent bool
	for _, tenant := range tenants.Items {
		if tenant.TenantCode == defaultTenantCode && tenant.IsCurrent {
			hasCurrent = true
		}
	}
	if !hasCurrent {
		t.Fatalf("ListTenants() did not mark current workspace")
	}

	role, err := roleService.CreateRole(fixture.ctx, RoleInput{
		Code:            "operator",
		Name:            "运维人员",
		PermissionCodes: []string{"device.view", "device.view", "device.manage"},
	})
	if err != nil {
		t.Fatalf("CreateRole() error = %v, want nil", err)
	}
	if role.TenantCode != defaultTenantCode || role.PermissionCount != 2 {
		t.Fatalf("CreateRole() tenant/permission count = %q/%d, want %q/2", role.TenantCode, role.PermissionCount, defaultTenantCode)
	}
	if _, err := roleService.UpdateRole(fixture.ctx, role.ID, RoleInput{
		Code:            "renamed-operator",
		Name:            "改名角色",
		PermissionCodes: []string{"audit.view"},
	}); err == nil {
		t.Fatalf("UpdateRole(%d, changed code) error = nil, want immutable code error", role.ID)
	}
	updatedRole, err := roleService.UpdateRole(fixture.ctx, role.ID, RoleInput{
		Code:            "operator",
		Name:            "运维管理员",
		PermissionCodes: []string{"audit.view"},
	})
	if err != nil {
		t.Fatalf("UpdateRole(%d, valid profile) error = %v, want nil", role.ID, err)
	}
	if updatedRole.Code != "operator" || updatedRole.Name != "运维管理员" || updatedRole.PermissionCount != 1 {
		t.Errorf("UpdateRole(%d, valid profile) = %q/%q/%d, want operator/运维管理员/1", role.ID, updatedRole.Code, updatedRole.Name, updatedRole.PermissionCount)
	}
	var otherTenantRole model.Role
	if err := fixture.db.Where("tenant_code = ?", "sample-room-b").First(&otherTenantRole).Error; err != nil {
		t.Fatalf("First(other tenant role) error = %v, want nil", err)
	}
	if _, err := roleService.UpdateRole(fixture.ctx, otherTenantRole.ID, RoleInput{
		Code:            "developer",
		Name:            "非法更新",
		PermissionCodes: []string{"device.manage"},
	}); !IsAccessError(err) {
		t.Fatalf("UpdateRole(other tenant) error = %T %[1]v, want AccessError", err)
	}

	policy, err := deviceAccessService.CreatePolicy(fixture.ctx, DeviceAccessPolicyInput{
		TargetType:  "user",
		TargetID:    fixture.currentUser.ID,
		AccessLevel: "control",
		DeviceIDs:   []uint{fixture.currentDev.ID},
		CreatedBy:   "自动化测试",
	})
	if err != nil {
		t.Fatalf("CreatePolicy(current user/device) error = %v, want nil", err)
	}
	if policy.TenantCode != defaultTenantCode || policy.DeviceCount != 1 {
		t.Fatalf("CreatePolicy() tenant/device count = %q/%d, want %q/1", policy.TenantCode, policy.DeviceCount, defaultTenantCode)
	}
	if _, err := deviceAccessService.CreatePolicy(fixture.ctx, DeviceAccessPolicyInput{
		TenantCode:  "sample-room-b",
		TargetType:  "user",
		TargetID:    fixture.currentUser.ID,
		AccessLevel: "view",
		DeviceIDs:   []uint{fixture.currentDev.ID},
	}); !IsAccessError(err) {
		t.Fatalf("CreatePolicy(other tenant request) error = %T %[1]v, want AccessError", err)
	}
	if _, err := deviceAccessService.CreatePolicy(fixture.ctx, DeviceAccessPolicyInput{
		TargetType:  "user",
		TargetID:    fixture.otherUser.ID,
		AccessLevel: "view",
		DeviceIDs:   []uint{fixture.currentDev.ID},
	}); !IsAccessError(err) {
		t.Fatalf("CreatePolicy(other tenant user) error = %T %[1]v, want AccessError", err)
	}
	if _, err := deviceAccessService.CreatePolicy(fixture.ctx, DeviceAccessPolicyInput{
		TargetType:  "project",
		TargetID:    fixture.otherApp.ID,
		AccessLevel: "view",
		DeviceIDs:   []uint{fixture.currentDev.ID},
	}); !IsAccessError(err) {
		t.Fatalf("CreatePolicy(other tenant project) error = %T %[1]v, want AccessError", err)
	}
	if _, err := deviceAccessService.CreatePolicy(fixture.ctx, DeviceAccessPolicyInput{
		TargetType:  "project",
		TargetID:    fixture.currentApp.ID,
		AccessLevel: "view",
		DeviceIDs:   []uint{fixture.otherDev.ID},
	}); err == nil {
		t.Fatalf("CreatePolicy(other tenant device) error = nil, want error")
	}

	list, err := deviceAccessService.ListPolicies(fixture.ctx, DeviceAccessPolicyQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListPolicies() error = %v, want nil", err)
	}
	if list.Total != 1 {
		t.Fatalf("ListPolicies().Total = %d, want 1", list.Total)
	}
	if list.Summary.UserPolicyCount != 1 || list.Summary.ProjectPolicyCount != 0 || list.Summary.UniqueDeviceCount != 1 {
		t.Fatalf("ListPolicies().Summary = %+v, want user/project/device 1/0/1", list.Summary)
	}
}

func TestDeviceServiceFiltersRealAndSampleSources(t *testing.T) {
	fixture := setupAccessAuditFixture(t)
	deviceService := NewDeviceService(fixture.db, nil, nil)

	realDevice := model.Device{
		Name:             "真实筒灯",
		ProductKey:       "ha-real-light",
		Category:         "light",
		TenantCode:       defaultTenantCode,
		Status:           "online",
		GatewayCode:      "ha-training-room-a",
		ProtocolType:     "home_assistant",
		SourceType:       "home-assistant",
		SourceKind:       model.DeviceSourceKindReal,
		ExternalDeviceID: "light.real_downlight",
	}
	sampleDevice := model.Device{
		Name:         "平台协议验证灯",
		ProductKey:   "sample-protocol-light",
		Category:     "light",
		TenantCode:   defaultTenantCode,
		Status:       "online",
		GatewayCode:  "gateway-room-a-main",
		ProtocolType: "mqtt",
		SourceType:   "mqtt-core_adapter",
	}
	if err := fixture.db.Create(&[]model.Device{realDevice, sampleDevice}).Error; err != nil {
		t.Fatalf("写入来源筛选测试设备失败: %v", err)
	}

	realResult, err := deviceService.ListDevices(fixture.ctx, DeviceListQuery{
		Page:        1,
		PageSize:    20,
		SourceScope: "real",
	})
	if err != nil {
		t.Fatalf("ListDevices(real) error = %v, want nil", err)
	}
	if realResult.Total != 1 || realResult.Items[0].SourceType != "home-assistant" {
		t.Fatalf("ListDevices(real) = total %d source %q, want 1/home-assistant", realResult.Total, realResult.Items[0].SourceType)
	}

	sampleResult, err := deviceService.ListDevices(fixture.ctx, DeviceListQuery{
		Page:        1,
		PageSize:    20,
		SourceScope: "sample",
	})
	if err != nil {
		t.Fatalf("ListDevices(sample) error = %v, want nil", err)
	}
	if sampleResult.Total != 2 {
		t.Fatalf("ListDevices(sample).Total = %d, want 2", sampleResult.Total)
	}
	for _, item := range sampleResult.Items {
		if item.SourceType == "home-assistant" {
			t.Fatalf("ListDevices(sample) returned real device %q", item.Name)
		}
	}

	gatewayResult, err := deviceService.ListDevices(fixture.ctx, DeviceListQuery{
		Page:        1,
		PageSize:    20,
		SourceScope: "real",
		GatewayCode: "ha-training-room-a",
	})
	if err != nil {
		t.Fatalf("ListDevices(real gateway) error = %v, want nil", err)
	}
	if gatewayResult.Total != 1 || gatewayResult.Items[0].GatewayCode != "ha-training-room-a" {
		t.Fatalf("ListDevices(real gateway) = total %d gateway %q, want 1/ha-training-room-a", gatewayResult.Total, gatewayResult.Items[0].GatewayCode)
	}
}

func TestDeviceServiceProtectsHomeAssistantDiscoveredDevices(t *testing.T) {
	fixture := setupAccessAuditFixture(t)
	deviceService := NewDeviceService(fixture.db, nil, nil)
	realDevice := model.Device{
		Name:             "真实筒灯",
		ProductKey:       "ha-protected-light",
		Category:         "light",
		TenantCode:       defaultTenantCode,
		Status:           "online",
		GatewayCode:      "ha-training-room-a",
		ProtocolType:     "home_assistant",
		SourceType:       "home-assistant",
		SourceKind:       model.DeviceSourceKindReal,
		ExternalDeviceID: "light.protected_downlight",
	}
	if err := fixture.db.Create(&realDevice).Error; err != nil {
		t.Fatalf("写入 Home Assistant 测试设备失败: %v", err)
	}

	if _, err := deviceService.UpdateDevice(fixture.ctx, realDevice.ID, DeviceInput{
		Name:       "不应修改",
		ProductKey: realDevice.ProductKey,
		Category:   realDevice.Category,
		Status:     realDevice.Status,
	}); err == nil || !strings.Contains(err.Error(), "不能在设备列表中直接编辑") {
		t.Fatalf("UpdateDevice(Home Assistant) error = %v, want protected error", err)
	}
	if err := deviceService.DeleteDevice(fixture.ctx, realDevice.ID); err == nil || !strings.Contains(err.Error(), "不能直接删除") {
		t.Fatalf("DeleteDevice(Home Assistant) error = %v, want protected error", err)
	}

	updated, err := deviceService.UpdateDevice(fixture.ctx, fixture.currentDev.ID, DeviceInput{
		Name:       "客厅主灯已更新",
		ProductKey: fixture.currentDev.ProductKey,
		Category:   fixture.currentDev.Category,
		Status:     fixture.currentDev.Status,
	})
	if err != nil || updated.Name != "客厅主灯已更新" {
		t.Fatalf("UpdateDevice(platform) = %#v, %v, want updated device", updated, err)
	}
	if err := deviceService.DeleteDevice(fixture.ctx, fixture.currentDev.ID); err != nil {
		t.Fatalf("DeleteDevice(platform) error = %v, want nil", err)
	}
}

func TestUserAndAuditServicesCoverBoundaryEvidence(t *testing.T) {
	fixture := setupAccessAuditFixture(t)
	userService := NewUserService(fixture.db, nil)

	if err := userService.ResetPassword(fixture.ctx, fixture.currentUser.ID, "short"); err == nil {
		t.Fatalf("ResetPassword(weak password) error = nil, want non-nil")
	}
	if _, err := userService.UpdateStatus(fixture.ctx, fixture.currentUser.ID, "disabled"); !IsAccessError(err) {
		t.Fatalf("UpdateStatus(current user, disabled) error = %T %[1]v, want AccessError", err)
	}
	if err := userService.DeleteUser(fixture.ctx, fixture.currentUser.ID); !IsAccessError(err) {
		t.Fatalf("DeleteUser(current user) error = %T %[1]v, want AccessError", err)
	}
	var currentUserCount int64
	if err := fixture.db.Model(&model.User{}).
		Where("id = ? AND status = ?", fixture.currentUser.ID, "active").
		Count(&currentUserCount).Error; err != nil {
		t.Fatalf("Count(current active user after rejected self operations) error = %v, want nil", err)
	}
	if currentUserCount != 1 {
		t.Errorf("Count(current active user after rejected self operations) = %d, want 1", currentUserCount)
	}
	if _, err := userService.UpdateStatus(fixture.ctx, fixture.otherUser.ID, "disabled"); !IsAccessError(err) {
		t.Fatalf("UpdateStatus(other tenant user) error = %T %[1]v, want AccessError", err)
	}

	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret:     "test-secret",
		Issuer:     "smart-home-system-test",
		AccessTTL:  time.Hour,
		RefreshTTL: 2 * time.Hour,
	})
	authService := NewAuthService(fixture.db, nil, jwtManager)
	if _, _, err := authService.Login(context.Background(), "disabled-a", "change_me"); err == nil {
		t.Fatalf("Login(disabled user) error = nil, want non-nil")
	}

	auditService := NewAuditService(fixture.db, nil)
	baseTime := time.Date(2026, time.July, 30, 8, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	inputs := []AuditLogInput{
		{UserID: fixture.currentUser.ID, Username: fixture.currentUser.Username, RoleCode: "admin", Action: "查询GoView平台数据源", Resource: "智慧家居数字大屏", Method: "POST", Path: "/api/goview/datasources/query", StatusCode: 200, Detail: "sourceCode=devices-status-overview"},
		{UserID: fixture.currentUser.ID, Username: fixture.currentUser.Username, RoleCode: "admin", Action: "导出数据", Resource: "数据导出", Method: "GET", Path: "/api/v1/data/export", StatusCode: 200, Detail: "format=csv"},
		{UserID: fixture.currentUser.ID, Username: fixture.currentUser.Username, RoleCode: "admin", Action: "保存角色", Resource: "角色权限管理", Method: "PUT", Path: "/api/v1/roles/:id", StatusCode: 403, Detail: "拒绝跨租户角色更新"},
	}
	for index, input := range inputs {
		if err := auditService.CreateLog(fixture.ctx, input); err != nil {
			t.Fatalf("CreateLog(%s) error = %v, want nil", input.Action, err)
		}
		if err := fixture.db.Model(&model.AuditLog{}).
			Where("action = ?", input.Action).
			Update("created_at", baseTime.Add(time.Duration(index+1)*time.Hour)).Error; err != nil {
			t.Fatalf("Update(AuditLog %s created_at) error = %v, want nil", input.Action, err)
		}
	}
	if err := fixture.db.Create(&model.AuditLog{
		TenantCode: "sample-room-b",
		Username:   fixture.otherUser.Username,
		RoleCode:   "developer",
		Action:     "其它工作空间操作",
		Resource:   "其它资源",
		Method:     "GET",
		Path:       "/api/v1/other",
		StatusCode: 200,
		CreatedAt:  baseTime.Add(4 * time.Hour),
	}).Error; err != nil {
		t.Fatalf("Create(other tenant audit log) error = %v, want nil", err)
	}

	logs, err := auditService.ListLogs(fixture.ctx, 2)
	if err != nil {
		t.Fatalf("ListLogs() error = %v, want nil", err)
	}
	if len(logs) != 2 {
		t.Fatalf("ListLogs(limit 2) length = %d, want 2", len(logs))
	}
	if logs[0].Action != "保存角色" || logs[0].StatusCode != 403 {
		t.Fatalf("ListLogs()[0] = action %q status %d, want latest 保存角色/403", logs[0].Action, logs[0].StatusCode)
	}
	if logs[1].Resource != "数据导出" {
		t.Fatalf("ListLogs()[1].Resource = %q, want 数据导出", logs[1].Resource)
	}

	result, err := auditService.QueryLogs(fixture.ctx, AuditLogQuery{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("QueryLogs(page 1) error = %v, want nil", err)
	}
	if result.Total != 3 || result.SuccessCount != 2 || result.FailedCount != 1 {
		t.Fatalf("QueryLogs(page 1) stats = total %d success %d failed %d, want 3/2/1", result.Total, result.SuccessCount, result.FailedCount)
	}
	if len(result.Items) != 2 || result.Items[0].Action != "保存角色" || result.Items[1].Action != "导出数据" {
		t.Fatalf("QueryLogs(page 1).Items = %#v, want 保存角色 then 导出数据", result.Items)
	}
	for _, action := range result.ActionOptions {
		if action == "其它工作空间操作" {
			t.Fatal("QueryLogs().ActionOptions leaked another workspace action")
		}
	}

	pageTwo, err := auditService.QueryLogs(fixture.ctx, AuditLogQuery{Page: 2, PageSize: 2})
	if err != nil || len(pageTwo.Items) != 1 || pageTwo.Items[0].Action != "查询GoView平台数据源" {
		t.Fatalf("QueryLogs(page 2) = %#v, %v, want one 查询GoView平台数据源", pageTwo, err)
	}

	filteredCases := []struct {
		name       string
		query      AuditLogQuery
		wantAction string
	}{
		{name: "关键字", query: AuditLogQuery{Keyword: "data/export"}, wantAction: "导出数据"},
		{name: "用户", query: AuditLogQuery{Username: "admin-a", Action: "保存角色"}, wantAction: "保存角色"},
		{name: "资源", query: AuditLogQuery{Resource: "智慧家居"}, wantAction: "查询GoView平台数据源"},
		{name: "失败结果", query: AuditLogQuery{Result: "failed"}, wantAction: "保存角色"},
		{
			name: "时间范围",
			query: AuditLogQuery{
				StartAt: baseTime.Add(90 * time.Minute).Format(time.RFC3339),
				EndAt:   baseTime.Add(150 * time.Minute).Format(time.RFC3339),
			},
			wantAction: "导出数据",
		},
	}
	for _, testCase := range filteredCases {
		t.Run("审计筛选_"+testCase.name, func(t *testing.T) {
			filtered, filterErr := auditService.QueryLogs(fixture.ctx, testCase.query)
			if filterErr != nil {
				t.Fatalf("QueryLogs(%s) error = %v, want nil", testCase.name, filterErr)
			}
			if filtered.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].Action != testCase.wantAction {
				t.Fatalf("QueryLogs(%s) = %#v, want one %s", testCase.name, filtered, testCase.wantAction)
			}
		})
	}

	if _, err := auditService.QueryLogs(fixture.ctx, AuditLogQuery{TenantCode: "sample-room-b"}); !IsAccessError(err) {
		t.Fatalf("QueryLogs(other tenant) error = %T %[1]v, want AccessError", err)
	}
	if _, err := auditService.QueryLogs(fixture.ctx, AuditLogQuery{StartAt: "not-a-time"}); err == nil {
		t.Fatal("QueryLogs(invalid time) error = nil, want non-nil")
	}
	if _, err := auditService.QueryLogs(fixture.ctx, AuditLogQuery{
		StartAt: baseTime.Add(time.Hour).Format(time.RFC3339),
		EndAt:   baseTime.Format(time.RFC3339),
	}); err == nil {
		t.Fatal("QueryLogs(reversed range) error = nil, want non-nil")
	}
}

func TestUserServiceBatchImportDeveloperUsers(t *testing.T) {
	fixture := setupAccessAuditFixture(t)
	userService := NewUserService(fixture.db, nil)

	result, err := userService.BatchImportDeveloperUsers(fixture.ctx, []CreateUserInput{
		{
			Username:    "developer-import-01",
			DisplayName: "导入开发者一",
			Email:       "developer-import-01@example.com",
			Password:    "Import@2026",
			RoleCode:    "developer",
		},
		{
			Username:    "developer-import-02",
			DisplayName: "导入开发者二",
			Email:       "developer-import-02@example.com",
			Password:    "Import@2026",
		},
	})
	if err != nil {
		t.Fatalf("BatchImportDeveloperUsers(valid inputs) error = %v, want nil", err)
	}
	if result.CreatedCount != 2 || len(result.Items) != 2 {
		t.Fatalf("BatchImportDeveloperUsers(valid inputs) count/items = %d/%d, want 2/2", result.CreatedCount, len(result.Items))
	}
	for _, item := range result.Items {
		if item.ID == 0 || item.RoleCode != "developer" || item.TenantCode != defaultTenantCode || item.Status != "active" {
			t.Errorf("BatchImportDeveloperUsers(valid inputs) item = %#v, want persisted active developer in %q", item, defaultTenantCode)
		}
		if item.CreatedAt == "" || item.UpdatedAt == "" {
			t.Errorf("BatchImportDeveloperUsers(valid inputs) timestamps = %q/%q, want non-empty", item.CreatedAt, item.UpdatedAt)
		}
	}

	list, err := userService.ListUsers(fixture.ctx, UserListQuery{
		Page:     1,
		PageSize: 20,
		RoleCode: "developer",
	})
	if err != nil {
		t.Fatalf("ListUsers(developer filter) error = %v, want nil", err)
	}
	if list.Total != 3 || list.ActiveCount != 2 || list.DisabledCount != 1 {
		t.Errorf("ListUsers(developer filter) total/active/disabled = %d/%d/%d, want 3/2/1", list.Total, list.ActiveCount, list.DisabledCount)
	}
}

func TestUserServiceBatchImportRejectsInvalidBatchWithoutWriting(t *testing.T) {
	tests := []struct {
		name       string
		buildInput func() []CreateUserInput
		wantAccess bool
	}{
		{
			name: "管理员角色",
			buildInput: func() []CreateUserInput {
				return []CreateUserInput{{Username: "invalid-admin", DisplayName: "非法管理员", Password: "Import@2026", RoleCode: "admin"}}
			},
		},
		{
			name: "批内账号忽略大小写重复",
			buildInput: func() []CreateUserInput {
				return []CreateUserInput{
					{Username: "duplicate-user", DisplayName: "重复用户一", Password: "Import@2026"},
					{Username: "DUPLICATE-USER", DisplayName: "重复用户二", Password: "Import@2026"},
				}
			},
		},
		{
			name: "库内账号忽略大小写重复",
			buildInput: func() []CreateUserInput {
				return []CreateUserInput{{Username: "ADMIN-A", DisplayName: "重复管理员", Password: "Import@2026"}}
			},
		},
		{
			name: "非法邮箱",
			buildInput: func() []CreateUserInput {
				return []CreateUserInput{{Username: "invalid-email", DisplayName: "邮箱非法", Email: "not-an-email", Password: "Import@2026"}}
			},
		},
		{
			name: "弱密码",
			buildInput: func() []CreateUserInput {
				return []CreateUserInput{{Username: "weak-password", DisplayName: "弱密码用户", Password: "short"}}
			},
		},
		{
			name: "跨工作空间",
			buildInput: func() []CreateUserInput {
				return []CreateUserInput{{Username: "cross-workspace", DisplayName: "跨空间用户", Password: "Import@2026", TenantCode: "sample-room-b"}}
			},
			wantAccess: true,
		},
		{
			name: "后一行非法",
			buildInput: func() []CreateUserInput {
				return []CreateUserInput{
					{Username: "rollback-valid", DisplayName: "不应落库用户", Password: "Import@2026"},
					{Username: "rollback-invalid", DisplayName: "密码非法用户", Password: "short"},
				}
			},
		},
		{
			name: "超过单批上限",
			buildInput: func() []CreateUserInput {
				inputs := make([]CreateUserInput, 101)
				return inputs
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := setupAccessAuditFixture(t)
			userService := NewUserService(fixture.db, nil)
			var beforeCount int64
			if err := fixture.db.Model(&model.User{}).Count(&beforeCount).Error; err != nil {
				t.Fatalf("Count(users before import) error = %v, want nil", err)
			}

			_, err := userService.BatchImportDeveloperUsers(fixture.ctx, test.buildInput())
			if err == nil {
				t.Fatalf("BatchImportDeveloperUsers(%s) error = nil, want non-nil", test.name)
			}
			if test.wantAccess && !IsAccessError(err) {
				t.Errorf("BatchImportDeveloperUsers(%s) error = %T %[2]v, want AccessError", test.name, err)
			}

			var afterCount int64
			if err := fixture.db.Model(&model.User{}).Count(&afterCount).Error; err != nil {
				t.Fatalf("Count(users after import) error = %v, want nil", err)
			}
			if afterCount != beforeCount {
				t.Errorf("BatchImportDeveloperUsers(%s) user count = %d, want unchanged %d", test.name, afterCount, beforeCount)
			}
			if test.name == "后一行非法" {
				var rollbackCount int64
				if err := fixture.db.Model(&model.User{}).Where("username = ?", "rollback-valid").Count(&rollbackCount).Error; err != nil {
					t.Fatalf("Count(rollback-valid) error = %v, want nil", err)
				}
				if rollbackCount != 0 {
					t.Errorf("BatchImportDeveloperUsers(%s) rollback-valid count = %d, want 0", test.name, rollbackCount)
				}
			}
		})
	}
}
