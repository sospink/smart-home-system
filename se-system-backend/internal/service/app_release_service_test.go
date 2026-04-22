package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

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

	releases := NewAppReleaseService(db, "http://example.test/")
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
	if snapshot.LowCodePage.SchemaJSON != oldSchema {
		t.Errorf("snapshot.LowCodePage.SchemaJSON = %q, want %q", snapshot.LowCodePage.SchemaJSON, oldSchema)
	}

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

func TestGetPublishedH5PageFallsBackToCurrentSchemaForOldSnapshot(t *testing.T) {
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

	releases := NewAppReleaseService(db, "http://example.test")
	publishedPage, err := releases.GetPublishedH5Page(ctx, release.ReleaseCode)
	if err != nil {
		t.Fatalf("GetPublishedH5Page(%q) error = %v, want nil", release.ReleaseCode, err)
	}
	tpl := readFirstBodyTpl(t, publishedPage.SchemaJSON)
	if tpl != "旧快照兼容页面" {
		t.Errorf("GetPublishedH5Page(%q) tpl = %q, want %q", release.ReleaseCode, tpl, "旧快照兼容页面")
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
	for _, readonlyAPI := range []string{
		"/api/v1/devices",
		"/api/v1/data/analytics",
		"/api/v1/data/query",
		"/api/v1/data/visualization",
	} {
		if !strings.Contains(schemaJSON, readonlyAPI) {
			t.Errorf("defaultSchemaJSON does not contain readonly API binding %q", readonlyAPI)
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
}

func setupAppReleaseTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{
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
	); err != nil {
		t.Fatalf("AutoMigrate(App release models) error = %v, want nil", err)
	}

	return db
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
