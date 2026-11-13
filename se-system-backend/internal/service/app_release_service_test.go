package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestQuickPublishCreatesSnapshotAndPublishedH5UsesSnapshot(t *testing.T) {
	db := setupAppReleaseTestDB(t)
	ctx := context.Background()

	project := model.AppProject{
		TenantCode:    "sample-room-a",
		Name:          "客厅照明看板",
		ProjectCode:   "lighting-dashboard",
		TargetType:    "H5",
		Status:        "draft",
		OwnerName:     "系统管理员",
		LatestVersion: "v1.0.0",
	}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("Create(AppProject) error = %v, want nil", err)
	}

	oldSchema := `{"type":"page","body":[{"type":"tpl","tpl":"旧版本页面"}]}`
	if err := db.Create(&model.AppProjectLowcodePage{
		ProjectID:  project.ID,
		TenantCode: project.TenantCode,
		SchemaJSON: oldSchema,
		UpdatedBy:  "系统管理员",
	}).Error; err != nil {
		t.Fatalf("Create(AppProjectLowcodePage) error = %v, want nil", err)
	}

	releases := NewAppReleaseService(db, nil, "http://example.test/")
	result, err := releases.QuickPublish(ctx, QuickPublishInput{
		ProjectID:   project.ID,
		Version:     "v1.0.1",
		Environment: "production",
		Summary:     "发布闭环测试",
		PublishedBy: "测试人员",
	})
	if err != nil {
		t.Fatalf("QuickPublish(%d) error = %v, want nil", project.ID, err)
	}
	if !strings.HasPrefix(result.AccessURL, "http://example.test/h5/") {
		t.Errorf("QuickPublish(%d).AccessURL = %q, want prefix %q", project.ID, result.AccessURL, "http://example.test/h5/")
	}
	if result.ReleaseCode == "" {
		t.Errorf("QuickPublish(%d).ReleaseCode = %q, want non-empty", project.ID, result.ReleaseCode)
	}
	if result.Package.PreviewURL != result.AccessURL || result.Package.QRContent != result.AccessURL {
		t.Errorf("QuickPublish(%d).Package preview = %q / %q, want %q", project.ID, result.Package.PreviewURL, result.Package.QRContent, result.AccessURL)
	}

	var version model.AppProjectVersion
	if err := db.First(&version, result.Version.ID).Error; err != nil {
		t.Fatalf("First(AppProjectVersion, %d) error = %v, want nil", result.Version.ID, err)
	}
	snapshot, err := parseProjectVersionSnapshot(version.Snapshot)
	if err != nil {
		t.Fatalf("parseProjectVersionSnapshot(%q) error = %v, want nil", version.Snapshot, err)
	}
	if snapshot.LowCodePage == nil {
		t.Fatalf("parseProjectVersionSnapshot(%q).LowCodePage = nil, want snapshot", version.Snapshot)
	}
	assertJSONEquivalent(t, "QuickPublish().Snapshot.LowCodePage.SchemaJSON", snapshot.LowCodePage.SchemaJSON, oldSchema)

	newSchema := `{"type":"page","body":[{"type":"tpl","tpl":"编辑后的新页面"}]}`
	if err := db.Model(&model.AppProjectLowcodePage{}).
		Where("project_id = ?", project.ID).
		Update("schema_json", newSchema).Error; err != nil {
		t.Fatalf("Update(AppProjectLowcodePage.schema_json) error = %v, want nil", err)
	}

	publishedPage, err := releases.GetPublishedH5Page(ctx, result.ReleaseCode)
	if err != nil {
		t.Fatalf("GetPublishedH5Page(%q) error = %v, want nil", result.ReleaseCode, err)
	}
	tpl := readFirstBodyTpl(t, publishedPage.SchemaJSON)
	if tpl != "旧版本页面" {
		t.Errorf("GetPublishedH5Page(%q) tpl = %q, want %q", result.ReleaseCode, tpl, "旧版本页面")
	}

	var publishedProject model.AppProject
	if err := db.First(&publishedProject, project.ID).Error; err != nil {
		t.Fatalf("First(AppProject, %d) error = %v, want nil", project.ID, err)
	}
	if publishedProject.Status != "published" {
		t.Errorf("AppProject.Status = %q, want %q", publishedProject.Status, "published")
	}
	if publishedProject.LatestVersion != "v1.0.1" {
		t.Errorf("AppProject.LatestVersion = %q, want %q", publishedProject.LatestVersion, "v1.0.1")
	}
}

func TestQuickPublishFreezesTenantRuntimeWithoutChangingEditorSchema(t *testing.T) {
	db := setupAppReleaseTestDB(t)
	ctx := setupAppManagementUserContext(t, db, "sample-room-a", "runtime-publisher", true)
	_ = setupAppManagementUserContext(t, db, "sample-room-b", "other-tenant-user", false)

	project := model.AppProject{
		TenantCode:    "sample-room-a",
		Name:          "真实运行看板",
		ProjectCode:   "runtime-dashboard",
		TargetType:    "H5",
		Status:        "draft",
		OwnerName:     "测试人员",
		LatestVersion: "v1.0.0",
	}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("Create(AppProject) error = %v, want nil", err)
	}

	editorSchema := `{"type":"page","body":[{"type":"service","name":"smart-home-runtime-service","api":{"method":"get","url":"/api/amis/runtime/dashboard"},"interval":10000,"silentPolling":true,"showErrorMsg":true,"messages":{"fetchFailed":"加载失败"},"body":[{"type":"smart-dashboard-hero","status":"${runtime.status}","syncText":"${runtime.sync_text}"},{"type":"smart-dashboard-metric-card","label":"在线设备","value":"${runtime.online_device_count}","trend":"当前 ${runtime.real_entity_count} 条真实实体"},{"type":"smart-dashboard-metric-card","label":"实时功率","value":"${runtime.real_power_value}","unit":"${runtime.real_power_unit}"},{"type":"smart-dashboard-room-panel","apiBinding":"/api/amis/runtime/dashboard","items":"${runtime.room_items}"},{"type":"smart-dashboard-scene-panel","actions":"${runtime.scene_actions}"}]}]}`
	if err := db.Create(&model.AppProjectLowcodePage{
		ProjectID:  project.ID,
		TenantCode: project.TenantCode,
		SchemaJSON: editorSchema,
		UpdatedBy:  "测试人员",
	}).Error; err != nil {
		t.Fatalf("Create(AppProjectLowcodePage) error = %v, want nil", err)
	}

	now := time.Now()
	devices := []model.Device{
		{Name: "平台在线记录", ProductKey: "sample-online", Category: "light", TenantCode: "sample-room-a", Status: "online", SourceType: "manual_console"},
		{Name: "测试筒灯", ProductKey: "ha-light", Category: "light", TenantCode: "sample-room-a", GroupName: "客厅", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal, ExternalDeviceID: "light.test", LastSyncAt: &now},
		{Name: "只读诊断", ProductKey: "ha-sensor", Category: "sensor", TenantCode: "sample-room-a", GroupName: "客厅", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal, ExternalDeviceID: "sensor.test", LastSyncAt: &now},
		{Name: "跨租户设备", ProductKey: "other-ha-light", Category: "light", TenantCode: "sample-room-b", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal, ExternalDeviceID: "light.other", LastSyncAt: &now},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Device fixtures) error = %v, want nil", err)
	}
	if err := db.Create(&[]model.TelemetryPoint{
		{DeviceID: devices[1].ID, DeviceName: devices[1].Name, ProductKey: devices[1].ProductKey, TenantCode: "sample-room-a", SourceType: "home-assistant", MetricType: "power", NumericValue: 12.5, Unit: "W", ReportedAt: now},
		{DeviceID: devices[2].ID, DeviceName: devices[2].Name, ProductKey: devices[2].ProductKey, TenantCode: "sample-room-a", SourceType: "home-assistant", MetricType: "power", NumericValue: 99, Unit: "W", ReportedAt: now.Add(time.Second)},
	}).Error; err != nil {
		t.Fatalf("Create(TelemetryPoint) error = %v, want nil", err)
	}
	if err := db.Create(&model.DeviceAccessPolicy{
		TenantCode: "sample-room-a", TenantName: "样板间A", TargetType: "project", TargetID: project.ID,
		TargetCode: project.ProjectCode, TargetName: project.Name, AccessLevel: deviceAccessLevelView,
		DeviceIDs: joinUintIDs([]uint{devices[1].ID}), DeviceNames: devices[1].Name,
	}).Error; err != nil {
		t.Fatalf("Create(project device policy) error = %v, want nil", err)
	}
	scenes := []model.SmartScene{
		{TenantCode: "sample-room-a", Name: "回家模式", SceneCode: "home-a", Status: "enabled", ActionSummary: "开启筒灯"},
		{TenantCode: "sample-room-b", Name: "跨租户场景", SceneCode: "home-b", Status: "enabled", ActionSummary: "不应发布"},
	}
	if err := db.Create(&scenes).Error; err != nil {
		t.Fatalf("Create(SmartScene fixtures) error = %v, want nil", err)
	}
	if err := db.Create(&model.SmartSceneExecution{
		TenantCode:    "sample-room-a",
		SceneID:       scenes[0].ID,
		SceneCode:     scenes[0].SceneCode,
		TriggerSource: "manual",
		ResultStatus:  "success",
		ResultMessage: "测试场景执行成功",
		ActionResults: []model.SmartSceneActionResult{{
			DeviceKey: devices[1].ProductKey,
			Command:   "turn_on",
			Status:    "success",
			Message:   "真实筒灯已开启",
		}},
		ExecutedBy: "测试人员",
		DurationMS: 10,
		CreatedAt:  now,
	}).Error; err != nil {
		t.Fatalf("Create(SmartSceneExecution fixture) error = %v, want nil", err)
	}

	releases := NewAppReleaseService(db, nil, "http://example.test", NewDeviceService(db, nil, nil))
	result, err := releases.QuickPublish(ctx, QuickPublishInput{
		ProjectID:   project.ID,
		Version:     "v1.0.1",
		Environment: "production",
		PublishedBy: "测试人员",
	})
	if err != nil {
		t.Fatalf("QuickPublish(%d) error = %v, want nil", project.ID, err)
	}

	var version model.AppProjectVersion
	if err := db.First(&version, result.Version.ID).Error; err != nil {
		t.Fatalf("First(AppProjectVersion, %d) error = %v, want nil", result.Version.ID, err)
	}
	snapshot, err := parseProjectVersionSnapshot(version.Snapshot)
	if err != nil {
		t.Fatalf("parseProjectVersionSnapshot(%q) error = %v, want nil", version.Snapshot, err)
	}
	if snapshot.LowCodePage == nil {
		t.Fatalf("parseProjectVersionSnapshot(%q).LowCodePage = nil, want snapshot", version.Snapshot)
	}
	frozenSchema := snapshot.LowCodePage.SchemaJSON
	for _, forbidden := range []string{"${runtime.", "/api/amis/runtime/dashboard", `"type":"service"`, `"interval":`, "跨租户场景", "平台在线记录"} {
		if strings.Contains(frozenSchema, forbidden) {
			t.Errorf("QuickPublish(%d) frozen schema contains %q: %s", project.ID, forbidden, frozenSchema)
		}
	}
	for _, expected := range []string{`"value":1`, `"items":["客厅|1 条实体 · 1 条最近同步在线|最近同步全部在线"]`, "回家模式", "12.5"} {
		if !strings.Contains(frozenSchema, expected) {
			t.Errorf("QuickPublish(%d) frozen schema does not contain %q: %s", project.ID, expected, frozenSchema)
		}
	}

	var editorPage model.AppProjectLowcodePage
	if err := db.Where("project_id = ?", project.ID).First(&editorPage).Error; err != nil {
		t.Fatalf("First(AppProjectLowcodePage, projectID=%d) error = %v, want nil", project.ID, err)
	}
	if editorPage.SchemaJSON != editorSchema {
		t.Errorf("QuickPublish(%d) editor schema = %q, want unchanged %q", project.ID, editorPage.SchemaJSON, editorSchema)
	}

	publishedPage, err := releases.GetPublishedH5Page(ctx, result.ReleaseCode)
	if err != nil {
		t.Fatalf("GetPublishedH5Page(%q) error = %v, want nil", result.ReleaseCode, err)
	}
	for _, forbidden := range []string{"${runtime.", "/api/", `"type":"service"`, "跨租户场景"} {
		if strings.Contains(publishedPage.SchemaJSON, forbidden) {
			t.Errorf("GetPublishedH5Page(%q) schema contains %q: %s", result.ReleaseCode, forbidden, publishedPage.SchemaJSON)
		}
	}
	for _, expected := range []string{"回家模式", "当前 1 条真实实体", "客厅"} {
		if !strings.Contains(publishedPage.SchemaJSON, expected) {
			t.Errorf("GetPublishedH5Page(%q) schema does not contain %q: %s", result.ReleaseCode, expected, publishedPage.SchemaJSON)
		}
	}
}

func TestFreezeAmisRuntimeSchemaResolvesStandaloneBoundWidget(t *testing.T) {
	schemaJSON := `{"type":"page","toolbar":[{"type":"smart-device-stat","title":"在线设备","value":0,"unit":"台","trend":"待绑定数据源","apiBinding":"/api/amis/runtime/dashboard"}]}`
	runtime := &AmisDashboardRuntimeResult{
		Status:                  "最近同步状态正常",
		OnlineControllableCount: 1,
		RealControllableCount:   1,
		RealReadOnlyCount:       1,
		RealEntityTrend:         "1 台可控硬件，1 条只读实体",
	}

	frozenSchema, err := freezeAmisRuntimeSchema(schemaJSON, runtime)
	if err != nil {
		t.Fatalf("固化独立智能家居物料失败: %v", err)
	}
	for _, expected := range []string{`"value":1`, `"trend":"1 台可控硬件，1 条只读实体"`, `"status":"最近同步状态正常"`} {
		if !strings.Contains(frozenSchema, expected) {
			t.Errorf("固化后的独立物料缺少 %q: %s", expected, frozenSchema)
		}
	}
	if strings.Contains(frozenSchema, "/api/amis/runtime/dashboard") {
		t.Errorf("固化后的独立物料仍暴露编辑态数据地址: %s", frozenSchema)
	}
}

func TestCreatePackageScopesByTenantAndIncrementsDownloadCount(t *testing.T) {
	db := setupAppReleaseTestDB(t)
	ctxA := setupAppManagementUserContext(t, db, "sample-room-a", "tenant-a-user", true)
	ctxB := setupAppManagementUserContext(t, db, "sample-room-b", "tenant-b-user", false)
	project, version := createVersionedProjectFixture(t, db, "sample-room-a", "lighting-package-test", `{"type":"page","body":[{"type":"tpl","tpl":"打包页面"}]}`)

	packages := NewAppPackageService(db, nil)
	if _, err := packages.CreatePackage(ctxB, AppPackageInput{
		ProjectID: project.ID,
		VersionID: &version.ID,
	}); err == nil {
		t.Fatalf("CreatePackage(ctxB, projectID=%d) error = nil, want tenant scope error", project.ID)
	}

	appPackage, err := packages.CreatePackage(ctxA, AppPackageInput{
		ProjectID:  project.ID,
		VersionID:  &version.ID,
		TargetType: "H5",
		CreatedBy:  "伪造创建人",
		Summary:    "真实打包闭环测试",
	})
	if err != nil {
		t.Fatalf("CreatePackage(ctxA, projectID=%d) error = %v, want nil", project.ID, err)
	}
	if appPackage.TenantCode != "sample-room-a" {
		t.Errorf("CreatePackage().TenantCode = %q, want sample-room-a", appPackage.TenantCode)
	}
	if appPackage.CreatedBy != "tenant-a-user" {
		t.Errorf("CreatePackage().CreatedBy = %q, want trusted login user", appPackage.CreatedBy)
	}
	if appPackage.PreviewURL != "" || appPackage.QRContent != "" {
		t.Errorf("CreatePackage().preview = %q / %q, want empty before publish", appPackage.PreviewURL, appPackage.QRContent)
	}

	content, fileName, err := packages.DownloadPackage(ctxA, appPackage.PackageCode)
	if err != nil {
		t.Fatalf("DownloadPackage(%q) error = %v, want nil", appPackage.PackageCode, err)
	}
	if fileName != appPackage.ArtifactName {
		t.Errorf("DownloadPackage(%q) fileName = %q, want %q", appPackage.PackageCode, fileName, appPackage.ArtifactName)
	}
	assertZipContainsFiles(t, content, []string{"manifest.json", "project-snapshot.json", "README.txt"})

	var storedPackage model.AppPackage
	if err := db.First(&storedPackage, appPackage.ID).Error; err != nil {
		t.Fatalf("First(AppPackage, %d) error = %v, want nil", appPackage.ID, err)
	}
	if storedPackage.DownloadCount != 1 {
		t.Errorf("AppPackage.DownloadCount = %d, want 1", storedPackage.DownloadCount)
	}

	if _, _, err := packages.DownloadPackage(ctxB, appPackage.PackageCode); err == nil {
		t.Fatalf("DownloadPackage(ctxB, %q) error = nil, want tenant scope error", appPackage.PackageCode)
	}
	if err := db.Model(&model.AppPackage{}).Where("id = ?", appPackage.ID).Update("status", "failed").Error; err != nil {
		t.Fatalf("Update(AppPackage.status) error = %v, want nil", err)
	}
	if _, _, err := packages.DownloadPackage(ctxA, appPackage.PackageCode); err == nil || !strings.Contains(err.Error(), "尚未成功") {
		t.Fatalf("DownloadPackage(failed) error = %v, want unsuccessful status error", err)
	}
}

func TestCreateReleaseRequiresPackageAndPublishedH5UsesPackageVersionSnapshot(t *testing.T) {
	db := setupAppReleaseTestDB(t)
	ctx := setupAppManagementUserContext(t, db, "sample-room-a", "release-user", true)
	project, version := createVersionedProjectFixture(t, db, "sample-room-a", "release-snapshot-test", `{"type":"page","body":[{"type":"tpl","tpl":"发布快照页面"}]}`)

	releases := NewAppReleaseService(db, nil, "http://example.test")
	if _, err := releases.CreateRelease(ctx, AppReleaseInput{ProjectID: project.ID}); err == nil {
		t.Fatalf("CreateRelease(projectID=%d) error = nil, want missing package error", project.ID)
	}

	appPackage := model.AppPackage{
		TenantCode:    project.TenantCode,
		ProjectID:     project.ID,
		VersionID:     &version.ID,
		PackageCode:   "pkg-release-snapshot-test",
		PackageName:   "release-snapshot-test-v1.0.0-h5",
		SourceVersion: version.VersionCode,
		TargetType:    "H5",
		Status:        "success",
		ArtifactName:  "release-snapshot-test-v1.0.0-h5.zip",
		ArtifactURL:   "/api/v1/packages/pkg-release-snapshot-test/download",
		PreviewURL:    "http://example.test/h5/preview",
		QRContent:     "http://example.test/h5/preview",
		TriggerType:   "manual",
		CreatedBy:     "测试人员",
	}
	if err := db.Create(&appPackage).Error; err != nil {
		t.Fatalf("Create(AppPackage) error = %v, want nil", err)
	}
	if err := db.Model(&model.AppPackage{}).Where("id = ?", appPackage.ID).Update("status", "failed").Error; err != nil {
		t.Fatalf("Update(AppPackage.status=failed) error = %v, want nil", err)
	}
	if _, err := releases.CreateRelease(ctx, AppReleaseInput{ProjectID: project.ID, PackageID: &appPackage.ID}); err == nil || !strings.Contains(err.Error(), "尚未成功") {
		t.Fatalf("CreateRelease(failed package) error = %v, want unsuccessful package error", err)
	}
	if err := db.Model(&model.AppPackage{}).Where("id = ?", appPackage.ID).Update("status", "success").Error; err != nil {
		t.Fatalf("Update(AppPackage.status=success) error = %v, want nil", err)
	}
	if err := db.Model(&model.AppProjectLowcodePage{}).
		Where("tenant_code = ? AND project_id = ?", project.TenantCode, project.ID).
		Update("schema_json", `{"type":"page","body":[{"type":"tpl","tpl":"编辑态新页面"}]}`).Error; err != nil {
		t.Fatalf("Update(AppProjectLowcodePage.schema_json) error = %v, want nil", err)
	}

	release, err := releases.CreateRelease(ctx, AppReleaseInput{
		ProjectID:     project.ID,
		PackageID:     &appPackage.ID,
		PublishTarget: "cloud",
		Environment:   "生产环境",
		PublishedBy:   "伪造发布人",
	})
	if err != nil {
		t.Fatalf("CreateRelease(projectID=%d) error = %v, want nil", project.ID, err)
	}
	if release.TenantCode != project.TenantCode {
		t.Errorf("CreateRelease().TenantCode = %q, want %q", release.TenantCode, project.TenantCode)
	}
	if release.PublishedBy != "release-user" {
		t.Errorf("CreateRelease().PublishedBy = %q, want trusted login user", release.PublishedBy)
	}
	if !strings.Contains(release.AccessURL, "/h5/"+release.ReleaseCode) {
		t.Errorf("CreateRelease().AccessURL = %q, want /h5/%s", release.AccessURL, release.ReleaseCode)
	}
	var publishedPackage model.AppPackage
	if err := db.First(&publishedPackage, appPackage.ID).Error; err != nil {
		t.Fatalf("First(AppPackage, %d) error = %v, want nil", appPackage.ID, err)
	}
	if publishedPackage.PreviewURL != release.AccessURL || publishedPackage.QRContent != release.AccessURL {
		t.Errorf("CreateRelease().package preview = %q / %q, want %q", publishedPackage.PreviewURL, publishedPackage.QRContent, release.AccessURL)
	}

	publishedPage, err := releases.GetPublishedH5Page(ctx, release.ReleaseCode)
	if err != nil {
		t.Fatalf("GetPublishedH5Page(%q) error = %v, want nil", release.ReleaseCode, err)
	}
	if tpl := readFirstBodyTpl(t, publishedPage.SchemaJSON); tpl != "发布快照页面" {
		t.Errorf("GetPublishedH5Page(%q) tpl = %q, want 发布快照页面", release.ReleaseCode, tpl)
	}
}

func TestListReleasesWithoutTargetFilterIncludesCloudAndLocal(t *testing.T) {
	db := setupAppReleaseTestDB(t)
	ctx := setupAppManagementUserContext(t, db, "sample-room-a", "release-list-user", true)
	project, _ := createVersionedProjectFixture(t, db, "sample-room-a", "release-filter-test", `{"type":"page","body":[]}`)

	releases := []model.AppRelease{
		{
			TenantCode: project.TenantCode, ProjectID: project.ID, ReleaseCode: "rel-filter-cloud",
			ReleaseName: "云端发布", PublishTarget: "cloud", Environment: "生产环境", Status: "success",
			SourceVersion: "v1.0.0", AccessURL: "http://example.test/h5/rel-filter-cloud",
			Domain: "http://example.test/h5/rel-filter-cloud", ShareURL: "http://example.test/h5/rel-filter-cloud?from=share", PublishedBy: "测试人员",
		},
		{
			TenantCode: project.TenantCode, ProjectID: project.ID, ReleaseCode: "rel-filter-local",
			ReleaseName: "本地发布", PublishTarget: "local", Environment: "本地边缘节点", Status: "success",
			SourceVersion: "v1.0.0", AccessURL: "http://example.test/h5/rel-filter-local",
			Domain: "http://example.test/h5/rel-filter-local", ShareURL: "http://example.test/h5/rel-filter-local?from=share", PublishedBy: "测试人员",
		},
	}
	if err := db.Create(&releases).Error; err != nil {
		t.Fatalf("Create(AppRelease list) error = %v, want nil", err)
	}

	service := NewAppReleaseService(db, nil, "http://example.test")
	all, err := service.ListReleases(ctx, AppReleaseListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListReleases(empty target) error = %v, want nil", err)
	}
	if all.Total != 2 {
		t.Errorf("ListReleases(empty target).Total = %d, want 2", all.Total)
	}

	local, err := service.ListReleases(ctx, AppReleaseListQuery{Page: 1, PageSize: 20, PublishTarget: "local"})
	if err != nil {
		t.Fatalf("ListReleases(local) error = %v, want nil", err)
	}
	if local.Total != 1 || len(local.Items) != 1 || local.Items[0].PublishTarget != "local" {
		t.Errorf("ListReleases(local) = %#v, want one local release", local)
	}
}

func TestGetPublishedH5PageRejectsReleaseWithoutSnapshotSchema(t *testing.T) {
	db := setupAppReleaseTestDB(t)
	ctx := context.Background()

	project := model.AppProject{
		TenantCode:    "sample-room-a",
		Name:          "环境监测看板",
		ProjectCode:   "environment-dashboard",
		TargetType:    "H5",
		Status:        "published",
		OwnerName:     "系统管理员",
		LatestVersion: "v1.0.0",
	}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("Create(AppProject) error = %v, want nil", err)
	}

	currentSchema := `{"type":"page","body":[{"type":"tpl","tpl":"旧快照兼容页面"}]}`
	if err := db.Create(&model.AppProjectLowcodePage{
		ProjectID:  project.ID,
		TenantCode: project.TenantCode,
		SchemaJSON: currentSchema,
		UpdatedBy:  "系统管理员",
	}).Error; err != nil {
		t.Fatalf("Create(AppProjectLowcodePage) error = %v, want nil", err)
	}

	version := model.AppProjectVersion{
		ProjectID:   project.ID,
		VersionCode: "v1.0.0",
		VersionName: "旧版本快照",
		ChangeLog:   "旧版本未包含低代码页面",
		TriggerType: "manual",
		CreatedBy:   "系统管理员",
		Snapshot:    `{"name":"环境监测看板","project_code":"environment-dashboard"}`,
	}
	if err := db.Create(&version).Error; err != nil {
		t.Fatalf("Create(AppProjectVersion) error = %v, want nil", err)
	}

	appPackage := model.AppPackage{
		ProjectID:     project.ID,
		VersionID:     &version.ID,
		PackageCode:   "pkg-environment-dashboard-test",
		PackageName:   "environment-dashboard-v1.0.0-h5",
		SourceVersion: "v1.0.0",
		TargetType:    "H5",
		Status:        "success",
		ArtifactName:  "environment-dashboard-v1.0.0-h5.zip",
		ArtifactURL:   "/api/v1/packages/pkg-environment-dashboard-test/download",
		PreviewURL:    "http://example.test/h5/rel-environment-dashboard-test",
		QRContent:     "http://example.test/h5/rel-environment-dashboard-test",
		TriggerType:   "manual",
		CreatedBy:     "系统管理员",
	}
	if err := db.Create(&appPackage).Error; err != nil {
		t.Fatalf("Create(AppPackage) error = %v, want nil", err)
	}

	release := model.AppRelease{
		ProjectID:     project.ID,
		PackageID:     &appPackage.ID,
		ReleaseCode:   "rel-environment-dashboard-test",
		ReleaseName:   "environment-dashboard-v1.0.0-cloud",
		PublishTarget: "cloud",
		Environment:   "production",
		Status:        "success",
		SourceVersion: "v1.0.0",
		PackageName:   appPackage.PackageName,
		AccessURL:     "http://example.test/h5/rel-environment-dashboard-test",
		Domain:        "http://example.test",
		ShareURL:      "http://example.test/h5/rel-environment-dashboard-test?from=share",
		PublishedBy:   "系统管理员",
	}
	if err := db.Create(&release).Error; err != nil {
		t.Fatalf("Create(AppRelease) error = %v, want nil", err)
	}

	releases := NewAppReleaseService(db, nil, "http://example.test")
	_, err := releases.GetPublishedH5Page(ctx, release.ReleaseCode)
	if err == nil {
		t.Fatalf("GetPublishedH5Page(%q) error = nil, want snapshot schema error", release.ReleaseCode)
	}
	if !strings.Contains(err.Error(), "发布快照未包含低代码 Schema") {
		t.Errorf("GetPublishedH5Page(%q) error = %v, want snapshot schema error", release.ReleaseCode, err)
	}
}

func TestDefaultSchemaIsSmartDashboard(t *testing.T) {
	service := &AmisService{}
	schemaJSON := service.defaultSchemaJSON(&model.AppProject{Name: "全屋智能看板"})

	var schema map[string]any
	if err := json.Unmarshal([]byte(schemaJSON), &schema); err != nil {
		t.Fatalf("json.Unmarshal(defaultSchemaJSON) error = %v, want nil", err)
	}
	if schema["className"] != "smart-dashboard-page" {
		t.Errorf("defaultSchemaJSON className = %v, want smart-dashboard-page", schema["className"])
	}

	if !strings.Contains(schemaJSON, "smart-dashboard") {
		t.Errorf("defaultSchemaJSON does not contain smart-dashboard classes")
	}
	if strings.Contains(schemaJSON, `<section class=\"smart-dashboard\"`) {
		t.Errorf("defaultSchemaJSON still contains a single static Dashboard tpl")
	}
	if countSchemaTypePrefix(schema, "smart-dashboard-") < 6 {
		t.Errorf("defaultSchemaJSON smart-dashboard-* component count = %d, want at least 6", countSchemaTypePrefix(schema, "smart-dashboard-"))
	}
	if countSchemaType(schema, "tpl") != 0 {
		t.Errorf("defaultSchemaJSON tpl component count = %d, want 0 for draggable custom components", countSchemaType(schema, "tpl"))
	}
	if strings.Contains(schemaJSON, `"md":4`) {
		t.Errorf("defaultSchemaJSON contains fixed md:4 grid, want responsive Dashboard layout")
	}
	if !strings.Contains(schemaJSON, "/api/amis/runtime/dashboard") {
		t.Errorf("defaultSchemaJSON does not contain runtime dashboard API")
	}
	for _, legacyAPI := range []string{
		"/api/v1/devices",
		"/api/v1/data/analytics",
		"/api/v1/data/query",
		"/api/v1/data/visualization",
	} {
		if strings.Contains(schemaJSON, legacyAPI) {
			t.Errorf("defaultSchemaJSON contains unused legacy API binding %q", legacyAPI)
		}
	}
	for _, fixedBusinessValue := range []string{`"value":128`, `"value":92`, `"value":68`, `"value":3`, "较昨日 +12%"} {
		if strings.Contains(schemaJSON, fixedBusinessValue) {
			t.Errorf("defaultSchemaJSON contains fixed business value %q", fixedBusinessValue)
		}
	}
	for _, forbidden := range []string{"/control", "POST", "PUT", "DELETE"} {
		if strings.Contains(schemaJSON, forbidden) {
			t.Errorf("defaultSchemaJSON contains forbidden public H5 capability %q", forbidden)
		}
	}
}

func TestTransformPublicH5DashboardComponentsToNativeTpl(t *testing.T) {
	schemaJSON := `{"type":"page","className":"smart-dashboard-page","body":[{"type":"container","className":"smart-dashboard-root","body":[{"type":"container","className":"smart-dashboard","body":[{"type":"smart-dashboard-hero","title":"全屋运行概览","subtitle":"测试项目 · 数据概览","status":"运行稳定"},{"type":"container","className":"smart-dashboard__metrics","body":[{"type":"smart-dashboard-metric-card","label":"在线设备","value":128,"unit":"台","trend":"较昨日 +12%","level":"success"}]}]}]}]}`

	transformedJSON, err := transformPublicH5Schema(schemaJSON)
	if err != nil {
		t.Fatalf("transformPublicH5Schema error = %v, want nil", err)
	}
	if strings.Contains(transformedJSON, `"type":"smart-dashboard-`) {
		t.Errorf("transformPublicH5Schema keeps editor-only smart-dashboard type: %s", transformedJSON)
	}
	if !strings.Contains(transformedJSON, "smart-dashboard__hero") {
		t.Errorf("transformPublicH5Schema does not render Dashboard hero markup: %s", transformedJSON)
	}
	if !strings.Contains(transformedJSON, "smart-dashboard-card") {
		t.Errorf("transformPublicH5Schema does not render Dashboard metric markup: %s", transformedJSON)
	}
}

func TestTransformPublicH5SmartComponentUsesDashboardModule(t *testing.T) {
	schemaJSON := `{"type":"page","body":[{"type":"smart-light-control","title":"客厅灯光","roomName":"客厅","status":"已开启","apiBinding":"/api/v1/devices"}]}`

	transformedJSON, err := transformPublicH5Schema(schemaJSON)
	if err != nil {
		t.Fatalf("transformPublicH5Schema error = %v, want nil", err)
	}
	if strings.Contains(transformedJSON, `"type":"card"`) {
		t.Errorf("transformPublicH5Schema returned plain card, want Dashboard module: %s", transformedJSON)
	}
	if !strings.Contains(transformedJSON, "smart-dashboard-card") {
		t.Errorf("transformPublicH5Schema does not contain smart-dashboard-card: %s", transformedJSON)
	}
	if !strings.Contains(transformedJSON, "客厅灯光") {
		t.Errorf("transformPublicH5Schema does not keep smart component title: %s", transformedJSON)
	}
	if !strings.Contains(transformedJSON, "智能照明") || !strings.Contains(transformedJSON, "房间灯光开关、亮度与色温状态") {
		t.Errorf("transformPublicH5Schema does not render light-control business UI: %s", transformedJSON)
	}
	if strings.Contains(transformedJSON, "组件类型") || strings.Contains(transformedJSON, "smart-light-control") {
		t.Errorf("transformPublicH5Schema exposes internal renderer type: %s", transformedJSON)
	}
	if strings.Contains(transformedJSON, "/api/") {
		t.Errorf("transformPublicH5Schema exposes API path: %s", transformedJSON)
	}
}

func TestTransformPublicH5SmartComponentRendersTrendAndListContent(t *testing.T) {
	schemaJSON := `{"type":"page","body":[{"type":"smart-environment-chart","title":"环境趋势","values":[{"label":"温度","value":"24℃"}]},{"type":"smart-alert-list","title":"告警事件","items":["烟雾告警|已恢复"]}]}`

	transformedJSON, err := transformPublicH5Schema(schemaJSON)
	if err != nil {
		t.Fatalf("转换专用组件公开 H5 Schema 失败: %v", err)
	}
	for _, expected := range []string{"环境监测", "温度", "24℃", "安防中心", "烟雾告警|已恢复"} {
		if !strings.Contains(transformedJSON, expected) {
			t.Errorf("公开 H5 专用组件缺少 %q: %s", expected, transformedJSON)
		}
	}
}

func setupAppReleaseTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("gorm.Open(sqlite) error = %v, want nil", err)
	}

	if err := db.AutoMigrate(
		&model.AppProject{},
		&model.AppProjectLowcodePage{},
		&model.AppProjectVersion{},
		&model.AppPackage{},
		&model.AppRelease{},
		&model.Tenant{},
		&model.User{},
		&model.Device{},
		&model.TelemetryPoint{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
		&model.DeviceAccessPolicy{},
	); err != nil {
		t.Fatalf("AutoMigrate(App release models) error = %v, want nil", err)
	}

	return db
}

func setupAppManagementUserContext(
	t *testing.T,
	db *gorm.DB,
	tenantCode string,
	username string,
	isCurrent bool,
) context.Context {
	t.Helper()

	tenant := model.Tenant{
		TenantCode:    tenantCode,
		Name:          tenantCode,
		WorkspaceName: tenantCode + " 工作空间",
		Status:        "active",
		OwnerName:     "测试人员",
		IsCurrent:     isCurrent,
	}
	if err := db.Where("tenant_code = ?", tenantCode).FirstOrCreate(&tenant).Error; err != nil {
		t.Fatalf("FirstOrCreate(Tenant %q) error = %v, want nil", tenantCode, err)
	}

	user := model.User{
		Username:     username,
		DisplayName:  username,
		Email:        username + "@example.test",
		PasswordHash: "hashed-password",
		RoleCode:     "developer",
		TenantCode:   tenantCode,
		Status:       "active",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("Create(User %q) error = %v, want nil", username, err)
	}

	return auth.WithClaims(context.Background(), &auth.Claims{
		UserID:   user.ID,
		Username: user.Username,
		RoleCode: user.RoleCode,
		TokenUse: "access",
	})
}

func createVersionedProjectFixture(
	t *testing.T,
	db *gorm.DB,
	tenantCode string,
	projectCode string,
	schemaJSON string,
) (model.AppProject, model.AppProjectVersion) {
	t.Helper()

	project := model.AppProject{
		TenantCode:    tenantCode,
		Name:          projectCode,
		ProjectCode:   projectCode,
		TargetType:    "H5",
		Status:        "draft",
		OwnerName:     "测试人员",
		LatestVersion: "v1.0.0",
	}
	if err := db.Create(&project).Error; err != nil {
		t.Fatalf("Create(AppProject %q) error = %v, want nil", projectCode, err)
	}

	if err := db.Create(&model.AppProjectLowcodePage{
		ProjectID:  project.ID,
		TenantCode: tenantCode,
		SchemaJSON: schemaJSON,
		UpdatedBy:  "测试人员",
	}).Error; err != nil {
		t.Fatalf("Create(AppProjectLowcodePage %q) error = %v, want nil", projectCode, err)
	}

	snapshot, err := marshalProjectVersionSnapshot(db, project)
	if err != nil {
		t.Fatalf("marshalProjectVersionSnapshot(%q) error = %v, want nil", projectCode, err)
	}

	version := model.AppProjectVersion{
		TenantCode:  tenantCode,
		ProjectID:   project.ID,
		VersionCode: "v1.0.0",
		VersionName: "初始版本",
		ChangeLog:   "测试版本快照",
		TriggerType: "manual",
		CreatedBy:   "测试人员",
		Snapshot:    snapshot,
	}
	if err := db.Create(&version).Error; err != nil {
		t.Fatalf("Create(AppProjectVersion %q) error = %v, want nil", projectCode, err)
	}

	return project, version
}

func assertZipContainsFiles(t *testing.T, content []byte, fileNames []string) {
	t.Helper()

	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		t.Fatalf("zip.NewReader(content) error = %v, want nil", err)
	}

	found := make(map[string]bool, len(reader.File))
	for _, file := range reader.File {
		found[file.Name] = true
		handle, err := file.Open()
		if err != nil {
			t.Fatalf("Open(%q) error = %v, want nil", file.Name, err)
		}
		if _, err := io.Copy(io.Discard, handle); err != nil {
			_ = handle.Close()
			t.Fatalf("Read(%q) error = %v, want nil", file.Name, err)
		}
		if err := handle.Close(); err != nil {
			t.Fatalf("Close(%q) error = %v, want nil", file.Name, err)
		}
	}

	for _, fileName := range fileNames {
		if !found[fileName] {
			t.Errorf("zip content missing %q", fileName)
		}
	}
}

func readFirstBodyTpl(t *testing.T, schemaJSON string) string {
	t.Helper()

	var schema struct {
		Body []struct {
			Tpl string `json:"tpl"`
		} `json:"body"`
	}
	if err := json.Unmarshal([]byte(schemaJSON), &schema); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v, want nil", schemaJSON, err)
	}
	if len(schema.Body) == 0 {
		t.Fatalf("json.Unmarshal(%q).Body length = 0, want at least 1", schemaJSON)
	}

	return schema.Body[0].Tpl
}

func assertJSONEquivalent(t *testing.T, label string, gotJSON string, wantJSON string) {
	t.Helper()

	var got any
	if err := json.Unmarshal([]byte(gotJSON), &got); err != nil {
		t.Fatalf("json.Unmarshal(%s got) error = %v, JSON = %q", label, err, gotJSON)
	}
	var want any
	if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
		t.Fatalf("json.Unmarshal(%s want) error = %v, JSON = %q", label, err, wantJSON)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %#v, want %#v", label, got, want)
	}
}

func countSchemaType(value any, componentType string) int {
	switch node := value.(type) {
	case map[string]any:
		count := 0
		if nodeType, ok := node["type"].(string); ok && nodeType == componentType {
			count++
		}
		for _, child := range node {
			count += countSchemaType(child, componentType)
		}
		return count
	case []any:
		count := 0
		for _, child := range node {
			count += countSchemaType(child, componentType)
		}
		return count
	default:
		return 0
	}
}

func countSchemaTypePrefix(value any, prefix string) int {
	switch node := value.(type) {
	case map[string]any:
		count := 0
		if nodeType, ok := node["type"].(string); ok && strings.HasPrefix(nodeType, prefix) {
			count++
		}
		for _, child := range node {
			count += countSchemaTypePrefix(child, prefix)
		}
		return count
	case []any:
		count := 0
		for _, child := range node {
			count += countSchemaTypePrefix(child, prefix)
		}
		return count
	default:
		return 0
	}
}
