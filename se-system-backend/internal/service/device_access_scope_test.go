package service

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type deviceAccessScopeFixture struct {
	db          *gorm.DB
	service     *DeviceService
	userContext context.Context
	adminCtx    context.Context
	user        model.User
	devices     []model.Device
}

func setupDeviceAccessScopeFixture(t *testing.T) *deviceAccessScopeFixture {
	t.Helper()

	databaseName := t.Name() + "-" + uuid.NewString()
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(databaseName)+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupDeviceAccessScopeFixture() 打开数据库失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.Role{},
		&model.User{},
		&model.Device{},
		&model.DeviceAccessPolicy{},
		&model.AppProject{},
	); err != nil {
		t.Fatalf("setupDeviceAccessScopeFixture() 执行迁移失败: %v", err)
	}

	if err := db.Create(&model.Tenant{
		TenantCode:    defaultTenantCode,
		WorkspaceName: "实训工作空间",
		Status:        "active",
		IsCurrent:     true,
	}).Error; err != nil {
		t.Fatalf("setupDeviceAccessScopeFixture() 写入工作空间失败: %v", err)
	}
	roles := []model.Role{
		{TenantCode: defaultTenantCode, Code: "developer", Name: "开发者", PermissionCodes: "device.view,device.control,device.manage"},
		{TenantCode: defaultTenantCode, Code: "admin", Name: "管理员", PermissionCodes: "device.access.manage,device.manage"},
	}
	if err := db.Create(&roles).Error; err != nil {
		t.Fatalf("setupDeviceAccessScopeFixture() 写入角色失败: %v", err)
	}
	users := []model.User{
		{Username: "scope-developer", DisplayName: "范围开发者", PasswordHash: "hash", RoleCode: "developer", TenantCode: defaultTenantCode, Status: "active"},
		{Username: "scope-admin", DisplayName: "范围管理员", PasswordHash: "hash", RoleCode: "admin", TenantCode: defaultTenantCode, Status: "active"},
	}
	if err := db.Create(&users).Error; err != nil {
		t.Fatalf("setupDeviceAccessScopeFixture() 写入用户失败: %v", err)
	}
	devices := []model.Device{
		{
			Name:             "真实筒灯",
			ProductKey:       "pk-real-light-" + uuid.NewString(),
			Category:         "light",
			TenantCode:       defaultTenantCode,
			Status:           "online",
			SourceType:       "home-assistant",
			SourceKind:       model.DeviceSourceKindReal,
			ExternalDeviceID: "light.xiaomi_training_light",
		},
		{
			Name:       "平台样例主灯",
			ProductKey: "pk-sample-light-" + uuid.NewString(),
			Category:   "light",
			TenantCode: defaultTenantCode,
			Status:     "online",
			SourceType: "manual_console",
		},
	}
	// 使用非 Home Assistant 的受控现场驱动，验证真实来源与协议类型已经解耦。
	markTestControlledDevice(&devices[0])
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("setupDeviceAccessScopeFixture() 写入设备失败: %v", err)
	}

	deviceService := newTestControlledDeviceService(t, db)
	return &deviceAccessScopeFixture{
		db:      db,
		service: deviceService,
		user:    users[0],
		devices: devices,
		userContext: auth.WithClaims(context.Background(), &auth.Claims{
			UserID: users[0].ID, Username: users[0].Username, RoleCode: users[0].RoleCode,
		}),
		adminCtx: auth.WithClaims(context.Background(), &auth.Claims{
			UserID: users[1].ID, Username: users[1].Username, RoleCode: users[1].RoleCode,
		}),
	}
}

func (fixture *deviceAccessScopeFixture) grantUser(t *testing.T, level string, deviceIDs ...uint) {
	t.Helper()
	policy := model.DeviceAccessPolicy{
		TenantCode:  defaultTenantCode,
		TenantName:  "实训工作空间",
		TargetType:  "user",
		TargetID:    fixture.user.ID,
		TargetCode:  fixture.user.Username,
		TargetName:  fixture.user.DisplayName,
		AccessLevel: level,
		DeviceIDs:   joinUintIDs(deviceIDs),
		DeviceNames: "授权设备",
	}
	if err := fixture.db.Create(&policy).Error; err != nil {
		t.Fatalf("grantUser(%q, %v) 写入策略失败: %v", level, deviceIDs, err)
	}
}

func TestDeviceAccessScopeWithoutPolicyReturnsEmptyList(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)

	result, err := fixture.service.ListDevices(fixture.userContext, DeviceListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListDevices(no policy) error = %v, want nil", err)
	}
	if result.Total != 0 || len(result.Items) != 0 {
		t.Fatalf("ListDevices(no policy) = total %d items %d, want 0/0", result.Total, len(result.Items))
	}
}

func TestDeviceAccessScopeViewCanReadButCannotControlOrManage(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	fixture.grantUser(t, deviceAccessLevelView, fixture.devices[0].ID)

	result, err := fixture.service.ListDevices(fixture.userContext, DeviceListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListDevices(view) error = %v, want nil", err)
	}
	if result.Total != 1 || result.Items[0].ID != fixture.devices[0].ID {
		t.Fatalf("ListDevices(view) = %+v, want only real light %d", result.Items, fixture.devices[0].ID)
	}
	if result.Items[0].ControlAvailable {
		t.Errorf("ListDevices(view) control_available = true, want false without control access")
	}
	if result.Items[0].ControlAvailable {
		t.Errorf("ListDevices(view) control_available = true, want false without control access")
	}
	if _, err := fixture.service.GetDevice(fixture.userContext, fixture.devices[0].ID); err != nil {
		t.Fatalf("GetDevice(view allowed) error = %v, want nil", err)
	}
	if _, err := fixture.service.GetDevice(fixture.userContext, fixture.devices[1].ID); !IsAccessError(err) {
		t.Fatalf("GetDevice(view denied) error = %T %[1]v, want AccessError", err)
	}
	if _, err := fixture.service.ControlDevice(fixture.userContext, fixture.devices[0].ID, DeviceControlInput{Command: "turn_off"}); !IsAccessError(err) {
		t.Fatalf("ControlDevice(view) error = %T %[1]v, want AccessError", err)
	}
	if _, err := fixture.service.UpdateDevice(fixture.userContext, fixture.devices[1].ID, DeviceInput{Name: "非法更新"}); !IsAccessError(err) {
		t.Fatalf("UpdateDevice(view) error = %T %[1]v, want AccessError", err)
	}
}

func TestDeviceAccessScopeControlCannotTreatSampleRecordAsHardware(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	fixture.grantUser(t, deviceAccessLevelControl, fixture.devices[1].ID)

	_, err := fixture.service.ControlDevice(fixture.userContext, fixture.devices[1].ID, DeviceControlInput{Command: "turn_off"})
	if err == nil || !strings.Contains(err.Error(), "未完整绑定网关") {
		t.Fatalf("ControlDevice(sample record) error = %v, want non-hardware diagnosis", err)
	}
	var unchanged model.Device
	if err := fixture.db.First(&unchanged, fixture.devices[1].ID).Error; err != nil {
		t.Fatalf("First(sample device) error = %v, want nil", err)
	}
	if unchanged.Status != "online" {
		t.Errorf("sample device status = %q, want unchanged online", unchanged.Status)
	}
	if _, err := fixture.service.UpdateDevice(fixture.userContext, fixture.devices[1].ID, DeviceInput{Name: "非法更新"}); !IsAccessError(err) {
		t.Fatalf("UpdateDevice(control) error = %T %[1]v, want AccessError", err)
	}
	if _, err := fixture.service.ControlDevice(fixture.userContext, fixture.devices[0].ID, DeviceControlInput{Command: "turn_off"}); !IsAccessError(err) {
		t.Fatalf("ControlDevice(ungranted real light) error = %T %[1]v, want AccessError", err)
	}
}

func TestDeviceAccessScopeManageCanUpdateAndDeleteSelectedDevice(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	fixture.grantUser(t, deviceAccessLevelManage, fixture.devices[1].ID)

	updated, err := fixture.service.UpdateDevice(fixture.userContext, fixture.devices[1].ID, DeviceInput{
		Name: "平台样例主灯更新", ProductKey: fixture.devices[1].ProductKey, Category: "light", Status: "online",
	})
	if err != nil {
		t.Fatalf("UpdateDevice(manage) error = %v, want nil", err)
	}
	if updated.Name != "平台样例主灯更新" {
		t.Errorf("UpdateDevice(manage).Name = %q, want 平台样例主灯更新", updated.Name)
	}
	if err := fixture.service.DeleteDevice(fixture.userContext, fixture.devices[1].ID); err != nil {
		t.Fatalf("DeleteDevice(manage) error = %v, want nil", err)
	}
}

func TestDeviceAccessScopeAdministratorCanReadAllDevices(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)

	result, err := fixture.service.ListDevices(fixture.adminCtx, DeviceListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListDevices(admin) error = %v, want nil", err)
	}
	if result.Total != 2 {
		t.Fatalf("ListDevices(admin).Total = %d, want 2", result.Total)
	}
}

func TestDeviceAccessScopeProjectReturnsOnlySelectedDevice(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	project := model.AppProject{
		TenantCode: defaultTenantCode, Name: "真实照明应用", ProjectCode: "real-light-app", Status: "published", OwnerName: "测试用户",
	}
	if err := fixture.db.Create(&project).Error; err != nil {
		t.Fatalf("Create(AppProject) error = %v, want nil", err)
	}
	if err := fixture.db.Create(&model.DeviceAccessPolicy{
		TenantCode: defaultTenantCode, TenantName: "实训工作空间", TargetType: "project", TargetID: project.ID,
		TargetCode: project.ProjectCode, TargetName: project.Name, AccessLevel: deviceAccessLevelView,
		DeviceIDs: joinUintIDs([]uint{fixture.devices[0].ID}), DeviceNames: fixture.devices[0].Name,
	}).Error; err != nil {
		t.Fatalf("Create(project policy) error = %v, want nil", err)
	}

	result, err := fixture.service.ListDevicesForProject(context.Background(), project.ID, DeviceListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListDevicesForProject(%d) error = %v, want nil", project.ID, err)
	}
	if result.Total != 1 || result.Items[0].ID != fixture.devices[0].ID {
		t.Fatalf("ListDevicesForProject(%d) = %+v, want only device %d", project.ID, result.Items, fixture.devices[0].ID)
	}
}

func TestDeviceAccessScopeProjectOverridesAdministratorClaims(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	project := model.AppProject{
		TenantCode: defaultTenantCode, Name: "受限照明应用", ProjectCode: "restricted-light-app", Status: "draft", OwnerName: "管理员",
	}
	if err := fixture.db.Create(&project).Error; err != nil {
		t.Fatalf("Create(AppProject) error = %v, want nil", err)
	}
	if err := fixture.db.Create(&model.DeviceAccessPolicy{
		TenantCode: defaultTenantCode, TenantName: "实训工作空间", TargetType: "project", TargetID: project.ID,
		TargetCode: project.ProjectCode, TargetName: project.Name, AccessLevel: deviceAccessLevelView,
		DeviceIDs: joinUintIDs([]uint{fixture.devices[0].ID}), DeviceNames: fixture.devices[0].Name,
	}).Error; err != nil {
		t.Fatalf("Create(project policy) error = %v, want nil", err)
	}

	projectContext := withProjectDeviceAccess(fixture.adminCtx, project.ID)
	result, err := fixture.service.ListDevices(projectContext, DeviceListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListDevices(project admin context) error = %v, want nil", err)
	}
	if result.Total != 1 || len(result.Items) != 1 || result.Items[0].ID != fixture.devices[0].ID {
		t.Fatalf("ListDevices(project admin context) = %+v, want only device %d", result.Items, fixture.devices[0].ID)
	}
}
