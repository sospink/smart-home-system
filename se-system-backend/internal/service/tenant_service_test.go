package service

import (
	"context"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTenantServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupTenantServiceTestDB() 打开数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Tenant{}, &model.Role{}, &model.User{}); err != nil {
		t.Fatalf("setupTenantServiceTestDB() 执行迁移失败: %v", err)
	}

	return db
}

func tenantTestInput(tenantCode string) TenantInput {
	return TenantInput{
		TenantCode:    tenantCode,
		Name:          "研发项目组",
		WorkspaceName: "研发工作空间",
		Status:        "active",
		OwnerName:     "系统管理员",
		MemberCount:   1,
		ProjectCount:  0,
		Description:   "用于工作空间闭环测试",
	}
}

func TestCreateTenantCreatesDefaultRoles(t *testing.T) {
	db := setupTenantServiceTestDB(t)
	service := NewTenantService(db, nil)

	created, err := service.CreateTenant(context.Background(), tenantTestInput("Research_Room"))
	if err != nil {
		t.Fatalf("CreateTenant(%q) error = %v, want nil", "Research_Room", err)
	}
	if created.TenantCode != "research-room" {
		t.Errorf("CreateTenant(%q).TenantCode = %q, want %q", "Research_Room", created.TenantCode, "research-room")
	}

	var roles []model.Role
	if err := db.Where("tenant_code = ?", created.TenantCode).Order("code asc").Find(&roles).Error; err != nil {
		t.Fatalf("Find(default roles) error = %v, want nil", err)
	}
	if len(roles) != 2 {
		t.Fatalf("Find(default roles) count = %d, want 2", len(roles))
	}

	wantPermissions := map[string][]string{
		"admin": {
			"tenant.manage",
			"role.manage",
			"user.manage",
			"device.manage",
			"scene.manage",
			"baas.manage",
			"device.access.manage",
			"project.manage",
			"release.manage",
			"developer.resource.view",
			"audit.view",
		},
		"developer": {
			"project.manage",
			"release.manage",
			"developer.resource.view",
			"device.view",
			"scene.manage",
			"device.access.view",
			"tenant.view",
		},
	}
	wantNames := map[string]string{"admin": "管理员", "developer": "开发者"}
	for _, role := range roles {
		if role.Name != wantNames[role.Code] {
			t.Errorf("CreateTenant() role %q name = %q, want %q", role.Code, role.Name, wantNames[role.Code])
		}
		gotPermissions := strings.Split(role.PermissionCodes, ",")
		if !reflect.DeepEqual(gotPermissions, wantPermissions[role.Code]) {
			t.Errorf("CreateTenant() role %q permissions = %v, want %v", role.Code, gotPermissions, wantPermissions[role.Code])
		}
	}
}

func TestCreateTenantRollsBackWhenDefaultRoleCreationFails(t *testing.T) {
	db := setupTenantServiceTestDB(t)
	service := NewTenantService(db, nil)
	const tenantCode = "occupied-role-room"

	if err := db.Create(&model.Role{TenantCode: tenantCode, Code: "admin", Name: "冲突角色"}).Error; err != nil {
		t.Fatalf("Create(conflicting role) error = %v, want nil", err)
	}
	if _, err := service.CreateTenant(context.Background(), tenantTestInput(tenantCode)); err == nil {
		t.Fatalf("CreateTenant(%q) error = nil, want role creation error", tenantCode)
	}

	var tenantCount int64
	if err := db.Model(&model.Tenant{}).Where("tenant_code = ?", tenantCode).Count(&tenantCount).Error; err != nil {
		t.Fatalf("Count(rolled back tenant) error = %v, want nil", err)
	}
	if tenantCount != 0 {
		t.Errorf("Count(rolled back tenant) = %d, want 0", tenantCount)
	}
}

func TestListTenantsRestrictsViewOnlyUserToCurrentWorkspace(t *testing.T) {
	db := setupTenantServiceTestDB(t)
	service := NewTenantService(db, nil)

	currentTenant, err := service.CreateTenant(context.Background(), tenantTestInput("current-room"))
	if err != nil {
		t.Fatalf("创建当前工作空间失败: %v", err)
	}
	if _, err := service.CreateTenant(context.Background(), tenantTestInput("other-room")); err != nil {
		t.Fatalf("创建其它工作空间失败: %v", err)
	}
	user := model.User{
		Username:     "tenant-viewer",
		DisplayName:  "工作空间查看者",
		PasswordHash: "test",
		RoleCode:     "developer",
		TenantCode:   currentTenant.TenantCode,
		Status:       "active",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("写入只读用户失败: %v", err)
	}
	requestContext := auth.WithClaims(context.Background(), &auth.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RoleCode: user.RoleCode,
		TokenUse: "access",
	})

	result, err := service.ListTenants(requestContext, TenantListQuery{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("ListTenants(view only) error = %v, want nil", err)
	}
	if result.Total != 1 || len(result.Items) != 1 {
		t.Fatalf("ListTenants(view only) total/items = %d/%d, want 1/1", result.Total, len(result.Items))
	}
	if result.Items[0].TenantCode != currentTenant.TenantCode || !result.Items[0].IsCurrent {
		t.Fatalf("ListTenants(view only) item = %+v, want current workspace only", result.Items[0])
	}
}

func TestUpdateTenantRejectsCodeChangeAndAllowsProfileUpdate(t *testing.T) {
	db := setupTenantServiceTestDB(t)
	service := NewTenantService(db, nil)
	created, err := service.CreateTenant(context.Background(), tenantTestInput("stable-room"))
	if err != nil {
		t.Fatalf("CreateTenant(%q) error = %v, want nil", "stable-room", err)
	}

	changedCodeInput := tenantTestInput("renamed-room")
	changedCodeInput.Name = "不应保存的名称"
	if _, err := service.UpdateTenant(context.Background(), created.ID, changedCodeInput); err == nil {
		t.Fatalf("UpdateTenant(%d, changed code) error = nil, want immutable code error", created.ID)
	}
	var unchanged model.Tenant
	if err := db.First(&unchanged, created.ID).Error; err != nil {
		t.Fatalf("First(tenant after rejected update) error = %v, want nil", err)
	}
	if unchanged.TenantCode != "stable-room" || unchanged.Name != "研发项目组" {
		t.Errorf("UpdateTenant(%d, changed code) persisted tenant = %q/%q, want %q/%q", created.ID, unchanged.TenantCode, unchanged.Name, "stable-room", "研发项目组")
	}

	validInput := tenantTestInput("STABLE_ROOM")
	validInput.Name = "更新后的项目组"
	validInput.WorkspaceName = "更新后的工作空间"
	validInput.Status = "disabled"
	updated, err := service.UpdateTenant(context.Background(), created.ID, validInput)
	if err != nil {
		t.Fatalf("UpdateTenant(%d, valid profile) error = %v, want nil", created.ID, err)
	}
	if updated.TenantCode != "stable-room" || updated.Name != validInput.Name || updated.Status != "disabled" {
		t.Errorf("UpdateTenant(%d, valid profile) = %q/%q/%q, want %q/%q/%q", created.ID, updated.TenantCode, updated.Name, updated.Status, "stable-room", validInput.Name, "disabled")
	}
}

func TestSwitchTenantRejectsMissingRoleWithoutChangingUserWorkspace(t *testing.T) {
	db := setupTenantServiceTestDB(t)
	tenantService := NewTenantService(db, nil)
	sourceTenant, err := tenantService.CreateTenant(context.Background(), tenantTestInput("source-room"))
	if err != nil {
		t.Fatalf("创建来源工作空间失败: %v", err)
	}
	targetTenant, err := tenantService.CreateTenant(context.Background(), tenantTestInput("target-room"))
	if err != nil {
		t.Fatalf("创建目标工作空间失败: %v", err)
	}

	user := model.User{
		Username:     "workspace-operator",
		DisplayName:  "工作空间操作员",
		PasswordHash: "test",
		RoleCode:     "operator",
		TenantCode:   sourceTenant.TenantCode,
		Status:       "active",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("写入工作空间切换测试用户失败: %v", err)
	}
	requestContext := auth.WithClaims(context.Background(), &auth.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RoleCode: user.RoleCode,
		TokenUse: "access",
	})

	if _, err := tenantService.SwitchTenant(requestContext, targetTenant.ID); err == nil || !IsAccessError(err) {
		t.Fatalf("切换到缺少当前角色的工作空间错误 = %v，期望权限错误", err)
	}
	var unchangedUser model.User
	if err := db.First(&unchangedUser, user.ID).Error; err != nil {
		t.Fatalf("查询拒绝切换后的用户失败: %v", err)
	}
	if unchangedUser.TenantCode != sourceTenant.TenantCode {
		t.Errorf("拒绝切换后用户默认工作空间 = %q，期望 %q", unchangedUser.TenantCode, sourceTenant.TenantCode)
	}
}
