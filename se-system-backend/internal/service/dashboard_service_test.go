package service

import (
	"context"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"
)

func TestDashboardSummaryUsesFullTenantDataAndDeviceAccessScope(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	now := time.Now()
	if err := fixture.db.Model(&model.Device{}).
		Where("id = ?", fixture.devices[0].ID).
		Update("last_sync_at", now).Error; err != nil {
		t.Fatalf("更新首页真实设备同步时间失败: %v", err)
	}

	projects := []model.AppProject{
		{TenantCode: defaultTenantCode, Name: "应用一", ProjectCode: "dashboard-project-one", TargetType: "Web", Status: "published", OwnerName: "测试"},
		{TenantCode: defaultTenantCode, Name: "应用二", ProjectCode: "dashboard-project-two", TargetType: "H5", Status: "draft", OwnerName: "测试"},
		{TenantCode: "sample-room-b", Name: "其它应用", ProjectCode: "dashboard-project-other", TargetType: "Web", Status: "published", OwnerName: "测试"},
	}
	if err := fixture.db.Create(&projects).Error; err != nil {
		t.Fatalf("写入首页应用项目测试数据失败: %v", err)
	}
	if err := fixture.db.Create(&model.User{
		Username: "dashboard-disabled-user", DisplayName: "停用账号", PasswordHash: "hash",
		RoleCode: "developer", TenantCode: defaultTenantCode, Status: "disabled",
	}).Error; err != nil {
		t.Fatalf("写入首页用户测试数据失败: %v", err)
	}
	if err := fixture.db.Create(&model.Device{
		Name: "只读诊断实体", ProductKey: "dashboard-readonly-sensor", Category: "sensor",
		TenantCode: defaultTenantCode, Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal,
		ExternalDeviceID: "sensor.dashboard_diagnostic", LastSyncAt: &now,
	}).Error; err != nil {
		t.Fatalf("写入首页只读实体测试数据失败: %v", err)
	}

	service := NewDashboardService(fixture.db, nil, fixture.service)
	fixture.grantUser(t, deviceAccessLevelView, fixture.devices[0].ID)
	summary, err := service.GetSummary(fixture.userContext)
	if err != nil {
		t.Fatalf("GetSummary() error = %v, want nil", err)
	}
	if summary.Devices.RealHardwareCount != 1 || summary.Devices.OnlineRealHardwareCount != 1 || summary.Devices.ReadOnlyEntityCount != 0 {
		t.Fatalf("GetSummary().Devices = %+v, want 1/1/0", summary.Devices)
	}
	if summary.Devices.OnlineStatusSource != "snapshot" {
		t.Errorf("GetSummary().Devices.OnlineStatusSource = %q, want snapshot", summary.Devices.OnlineStatusSource)
	}
	if !summary.Devices.SnapshotFresh || summary.Devices.SnapshotAgeSeconds > 2 {
		t.Errorf("GetSummary().Devices snapshot = fresh:%v age:%d, want fresh recent snapshot", summary.Devices.SnapshotFresh, summary.Devices.SnapshotAgeSeconds)
	}
	if !summary.Devices.AccessRestricted {
		t.Fatal("GetSummary().Devices.AccessRestricted = false, want true")
	}
	if summary.Projects.Total != 2 || summary.Projects.PublishedCount != 1 || summary.Projects.DraftCount != 1 || summary.Projects.H5Count != 1 || summary.Projects.WebCount != 1 {
		t.Fatalf("GetSummary().Projects = %+v, want tenant-scoped 2 projects", summary.Projects)
	}
	if summary.Users.Total != 3 || summary.Users.ActiveCount != 2 {
		t.Fatalf("GetSummary().Users = %+v, want 3 total / 2 active", summary.Users)
	}

	adminSummary, err := service.GetSummary(fixture.adminCtx)
	if err != nil {
		t.Fatalf("GetSummary(admin) error = %v, want nil", err)
	}
	if adminSummary.Devices.RealHardwareCount != 1 || adminSummary.Devices.ReadOnlyEntityCount != 1 {
		t.Fatalf("GetSummary(admin).Devices = %+v, want 1 real / 1 read-only", adminSummary.Devices)
	}
	if adminSummary.Devices.OnlineStatusSource != "snapshot" {
		t.Errorf("GetSummary(admin).Devices.OnlineStatusSource = %q, want snapshot", adminSummary.Devices.OnlineStatusSource)
	}
	if adminSummary.Devices.AccessRestricted {
		t.Fatal("GetSummary(admin).Devices.AccessRestricted = true, want false")
	}
}

func TestDashboardSummaryMarksExpiredSnapshotAsHistorical(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	staleAt := time.Now().Add(-deviceStatusSnapshotFreshWindow - time.Minute)
	if err := fixture.db.Model(&model.Device{}).
		Where("id = ?", fixture.devices[0].ID).
		Update("last_sync_at", staleAt).Error; err != nil {
		t.Fatalf("更新首页过期快照时间失败: %v", err)
	}

	service := NewDashboardService(fixture.db, nil, fixture.service)
	summary, err := service.GetSummary(fixture.adminCtx)
	if err != nil {
		t.Fatalf("GetSummary(expired snapshot) error = %v, want nil", err)
	}
	if summary.Devices.SnapshotFresh || summary.Devices.SnapshotAgeSeconds < 360 {
		t.Fatalf("GetSummary(expired snapshot).Devices = %+v, want historical snapshot", summary.Devices)
	}
}

func TestDashboardSummaryWithoutDevicePolicyReturnsBusinessCountsAndEmptyDevices(t *testing.T) {
	fixture := setupDeviceAccessScopeFixture(t)
	service := NewDashboardService(fixture.db, nil, fixture.service)
	ctx := auth.WithClaims(context.Background(), &auth.Claims{
		UserID: fixture.user.ID, Username: fixture.user.Username, RoleCode: fixture.user.RoleCode,
	})

	summary, err := service.GetSummary(ctx)
	if err != nil {
		t.Fatalf("GetSummary(no policy) error = %v, want nil", err)
	}
	if summary.Devices.RealHardwareCount != 0 || summary.Devices.ReadOnlyEntityCount != 0 {
		t.Fatalf("GetSummary(no policy).Devices = %+v, want empty", summary.Devices)
	}
	if !summary.Devices.AccessRestricted {
		t.Fatal("GetSummary(no policy).Devices.AccessRestricted = false, want true")
	}
	if summary.Users.Total == 0 {
		t.Fatal("GetSummary(no policy).Users.Total = 0, want business summary available")
	}
}
