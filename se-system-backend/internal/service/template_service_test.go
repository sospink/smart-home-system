package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/url"
	"strings"
	"testing"

	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

func setupTemplateTestService(t *testing.T) (*TemplateService, *gormFixture) {
	t.Helper()

	db, amisService, ctx, _, _ := setupAmisTestService(t)
	projectService := NewProjectService(db, nil, amisService)
	return NewTemplateService(projectService), &gormFixture{db: db, ctx: ctx}
}

type gormFixture struct {
	db  *gorm.DB
	ctx context.Context
}

func TestTemplateListCoversContractScenes(t *testing.T) {
	templateService, fixture := setupTemplateTestService(t)

	result, err := templateService.ListTemplates(fixture.ctx, TemplateListQuery{})
	if err != nil {
		t.Fatalf("ListTemplates() error = %v, want nil", err)
	}
	if result.Total < 8 {
		t.Fatalf("ListTemplates() total = %d, want >= 8", result.Total)
	}

	requiredScenes := map[string]bool{
		"智能照明": false,
		"环境监测": false,
		"能源管理": false,
		"安防监控": false,
		"场景联动": false,
	}
	for _, item := range result.Items {
		for _, scene := range item.Scenes {
			if _, ok := requiredScenes[scene]; ok {
				requiredScenes[scene] = true
			}
		}
	}
	for scene, covered := range requiredScenes {
		if !covered {
			t.Errorf("ListTemplates() scene %q covered = false, want true", scene)
		}
	}
}

func TestTemplateDetailContainsAcceptanceContent(t *testing.T) {
	templateService, fixture := setupTemplateTestService(t)

	detail, err := templateService.GetTemplateDetail(fixture.ctx, "lighting-center")
	if err != nil {
		t.Fatalf("GetTemplateDetail(lighting-center) error = %v, want nil", err)
	}
	if strings.TrimSpace(detail.Description) == "" {
		t.Errorf("TemplateDetail.Description is empty, want content")
	}
	if len(detail.PreviewHighlights) == 0 || len(detail.APIReferences) == 0 ||
		len(detail.UsageGuide) == 0 || len(detail.ScaffoldFiles) == 0 {
		t.Errorf("TemplateDetail lacks acceptance content: preview=%d api=%d guide=%d scaffold=%d",
			len(detail.PreviewHighlights), len(detail.APIReferences), len(detail.UsageGuide), len(detail.ScaffoldFiles))
	}
}

func TestTemplateDefinitionsUseRegisteredAPIsAndCompleteContent(t *testing.T) {
	// 路由与查询参数白名单按正式 HTTP 注册口径维护，防止模板说明混入不存在的接口或伪造租户参数。
	allowedRoutes := map[string]map[string]bool{
		"GET /api/v1/devices":               {"category": true, "sourceScope": true},
		"POST /api/v1/devices/:id/control":  {},
		"GET /api/v1/scenes":                {},
		"GET /api/v1/scenes/:id/executions": {},
		"GET /api/v1/data/query":            {"metricType": true, "sourceType": true, "sourceScope": true},
		"GET /api/v1/data/analytics":        {"metricType": true, "sourceType": true, "sourceScope": true},
		"GET /api/v1/data/export":           {"metricType": true, "sourceType": true, "sourceScope": true, "format": true},
		"POST /api/v1/projects":             {},
	}

	for _, definition := range templateDefinitions {
		definition := definition
		t.Run(definition.Code, func(t *testing.T) {
			if strings.TrimSpace(definition.Code) == "" || strings.TrimSpace(definition.Name) == "" ||
				strings.TrimSpace(definition.Description) == "" {
				t.Fatalf("模板基础信息不完整: code=%q name=%q description=%q", definition.Code, definition.Name, definition.Description)
			}
			if len(definition.Scenes) == 0 || len(definition.Modules) == 0 || len(definition.PreviewHighlights) == 0 ||
				len(definition.Architecture) == 0 || len(definition.APIReferences) == 0 || len(definition.UsageGuide) == 0 ||
				len(definition.ImportGuide) == 0 || len(definition.ScaffoldFiles) == 0 {
				t.Fatalf("模板验收内容不完整: scenes=%d modules=%d preview=%d architecture=%d api=%d usage=%d import=%d scaffold=%d",
					len(definition.Scenes), len(definition.Modules), len(definition.PreviewHighlights), len(definition.Architecture),
					len(definition.APIReferences), len(definition.UsageGuide), len(definition.ImportGuide), len(definition.ScaffoldFiles))
			}

			for _, reference := range definition.APIReferences {
				parsed, err := url.Parse(reference.Path)
				if err != nil {
					t.Fatalf("解析 API %q 失败: %v", reference.Path, err)
				}
				routeKey := strings.ToUpper(strings.TrimSpace(reference.Method)) + " " + parsed.Path
				allowedQueryKeys, ok := allowedRoutes[routeKey]
				if !ok {
					t.Errorf("API %q 未对应平台注册路由", routeKey)
					continue
				}
				for queryKey := range parsed.Query() {
					if !allowedQueryKeys[queryKey] {
						t.Errorf("API %q 使用后端未声明的查询参数 %q", reference.Path, queryKey)
					}
				}
				if parsed.Query().Has("tenantCode") || parsed.Query().Get("collectionId") == "scene" {
					t.Errorf("API %q 包含客户端伪造租户或非法集合参数", reference.Path)
				}
			}
		})
	}
}

func TestTemplateScaffoldPreviewMatchesGeneratedArchive(t *testing.T) {
	templateService, fixture := setupTemplateTestService(t)

	// 每套模板都实际生成包含全部选配项的 ZIP，并与详情页目录预览执行双向核对。
	for _, definition := range templateDefinitions {
		definition := definition
		t.Run(definition.Code, func(t *testing.T) {
			content, _, err := templateService.GenerateScaffold(fixture.ctx, TemplateScaffoldInput{
				TemplateCode:    definition.Code,
				ProjectName:     definition.Name + "验收项目",
				ProjectCode:     definition.Code + "-acceptance",
				TargetType:      definition.TargetTypes[0],
				PackageManager:  "pnpm",
				IncludeReadme:   true,
				IncludeMockData: true,
			})
			if err != nil {
				t.Fatalf("GenerateScaffold(%s) error = %v, want nil", definition.Code, err)
			}

			files := readZipEntries(t, content)
			previewPaths := make(map[string]bool, len(definition.ScaffoldFiles))
			for _, preview := range definition.ScaffoldFiles {
				previewPaths[preview.Path] = true
				if _, ok := files[preview.Path]; !ok {
					t.Errorf("脚手架预览文件 %q 未出现在实际 ZIP 中", preview.Path)
				}
			}
			for archivePath := range files {
				if !previewPaths[archivePath] {
					t.Errorf("实际 ZIP 文件 %q 未出现在脚手架预览中", archivePath)
				}
			}
			if len(files) != len(previewPaths) {
				t.Errorf("实际 ZIP 与预览文件数量 = %d/%d，期望完全一致", len(files), len(previewPaths))
			}
		})
	}
}

func TestImportTemplateCreatesProjectAndLowCodePage(t *testing.T) {
	templateService, fixture := setupTemplateTestService(t)

	result, err := templateService.ImportTemplate(fixture.ctx, "lighting-center", TemplateImportInput{
		ProjectName: "照明模板闭环项目",
		ProjectCode: "lighting-template-loop",
		TargetType:  "H5",
		OwnerName:   "测试人员",
	})
	if err != nil {
		t.Fatalf("ImportTemplate(lighting-center) error = %v, want nil", err)
	}
	if result.Project.ID == 0 {
		t.Fatalf("ImportTemplate().Project.ID = 0, want persisted project")
	}
	if result.Project.TemplateName != "全屋照明中控模板" {
		t.Errorf("ImportTemplate().Project.TemplateName = %q, want 全屋照明中控模板", result.Project.TemplateName)
	}
	if result.Project.TargetType != "H5" || result.Project.EntryPath != "/pages/home" {
		t.Errorf("ImportTemplate().Project target/entry = %q/%q, want H5//pages/home", result.Project.TargetType, result.Project.EntryPath)
	}

	var page model.AppProjectLowcodePage
	if err := fixture.db.Where("project_id = ?", result.Project.ID).First(&page).Error; err != nil {
		t.Fatalf("First(AppProjectLowcodePage, project_id=%d) error = %v, want nil", result.Project.ID, err)
	}
	for _, want := range []string{"lighting-center", "全屋照明中控模板", "智能照明", "/api/v1/devices"} {
		if !strings.Contains(page.SchemaJSON, want) {
			t.Errorf("AppProjectLowcodePage.SchemaJSON does not contain %q", want)
		}
	}
	if len(collectAmisAPIBindings(page.SchemaJSON)) == 0 {
		t.Errorf("collectAmisAPIBindings(imported schema) length = 0, want API bindings")
	}
}

func TestImportTemplateCreatesWebProjectWithSelectedTemplateSchema(t *testing.T) {
	templateService, fixture := setupTemplateTestService(t)

	result, err := templateService.ImportTemplate(fixture.ctx, "energy-monitor", TemplateImportInput{
		ProjectName: "能源 Web 闭环项目",
		ProjectCode: "energy-web-loop",
		TargetType:  "Web",
		OwnerName:   "测试人员",
	})
	if err != nil {
		t.Fatalf("ImportTemplate(energy-monitor) error = %v, want nil", err)
	}
	if result.Project.TargetType != "Web" || result.Project.EntryPath != "/" {
		t.Fatalf("ImportTemplate().Project target/entry = %q/%q, want Web//", result.Project.TargetType, result.Project.EntryPath)
	}
	if result.Project.ComponentCount <= 0 || result.Project.ModuleCount <= 0 {
		t.Fatalf("ImportTemplate().Project statistics = %d/%d, want actual schema counts", result.Project.ComponentCount, result.Project.ModuleCount)
	}

	var page model.AppProjectLowcodePage
	if err := fixture.db.Where("project_id = ?", result.Project.ID).First(&page).Error; err != nil {
		t.Fatalf("First(AppProjectLowcodePage, project_id=%d) error = %v, want nil", result.Project.ID, err)
	}
	for _, want := range []string{"energy-monitor", "能源", "Web"} {
		if !strings.Contains(page.SchemaJSON, want) {
			t.Errorf("AppProjectLowcodePage.SchemaJSON does not contain %q", want)
		}
	}
}

func TestImportTemplateRollsBackProjectWhenLowCodePageSaveFails(t *testing.T) {
	templateService, fixture := setupTemplateTestService(t)
	if err := fixture.db.Migrator().DropTable(&model.AppProjectLowcodePage{}); err != nil {
		t.Fatalf("DropTable(AppProjectLowcodePage) error = %v, want nil", err)
	}

	_, err := templateService.ImportTemplate(fixture.ctx, "lighting-center", TemplateImportInput{
		ProjectName: "模板事务回滚项目",
		ProjectCode: "template-transaction-rollback",
		TargetType:  "Web",
		OwnerName:   "测试人员",
	})
	if err == nil {
		t.Fatalf("ImportTemplate() error = nil, want low-code page persistence error")
	}

	var projectCount int64
	if countErr := fixture.db.Model(&model.AppProject{}).
		Where("project_code = ?", "template-transaction-rollback").
		Count(&projectCount).Error; countErr != nil {
		t.Fatalf("Count(AppProject) error = %v, want nil", countErr)
	}
	if projectCount != 0 {
		t.Fatalf("ImportTemplate() remaining project count = %d, want 0 after rollback", projectCount)
	}
}

func TestGenerateTemplateScaffoldExportsTemplateSchemaAndSwitches(t *testing.T) {
	templateService, fixture := setupTemplateTestService(t)

	content, fileName, err := templateService.GenerateScaffold(fixture.ctx, TemplateScaffoldInput{
		TemplateCode:    "lighting-center",
		ProjectName:     "照明脚手架",
		ProjectCode:     "lighting-scaffold",
		TargetType:      "H5",
		PackageManager:  "pnpm",
		IncludeReadme:   true,
		IncludeMockData: true,
	})
	if err != nil {
		t.Fatalf("GenerateScaffold(lighting-center) error = %v, want nil", err)
	}
	if !strings.HasSuffix(fileName, "-h5-scaffold.zip") {
		t.Errorf("GenerateScaffold() fileName = %q, want h5 scaffold zip", fileName)
	}

	files := readZipEntries(t, content)
	for _, want := range []string{
		"manifest.json",
		"src/config/app-config.json",
		"src/pages/home-page.json",
		"src/components/catalog.json",
		"README.md",
		"mock/template-data.json",
	} {
		if _, ok := files[want]; !ok {
			t.Errorf("GenerateScaffold() missing file %q", want)
		}
	}
	if !strings.Contains(files["src/pages/home-page.json"], "lighting-center") ||
		!strings.Contains(files["src/pages/home-page.json"], "全屋照明中控模板") {
		t.Errorf("home-page.json does not contain template-specific schema: %s", files["src/pages/home-page.json"])
	}
	if !strings.Contains(files["mock/template-data.json"], `"is_sample": true`) ||
		!strings.Contains(files["mock/template-data.json"], "不得作为真实设备或业务统计数据") {
		t.Errorf("mock/template-data.json lacks explicit sample marker: %s", files["mock/template-data.json"])
	}
	var schema map[string]any
	if err := json.Unmarshal([]byte(files["src/pages/home-page.json"]), &schema); err != nil {
		t.Fatalf("json.Unmarshal(home-page.json) error = %v, want nil", err)
	}

	withoutOptional, _, err := templateService.GenerateScaffold(fixture.ctx, TemplateScaffoldInput{
		TemplateCode:    "lighting-center",
		ProjectName:     "无可选文件脚手架",
		ProjectCode:     "lighting-scaffold-min",
		TargetType:      "Web",
		IncludeReadme:   false,
		IncludeMockData: false,
	})
	if err != nil {
		t.Fatalf("GenerateScaffold(without optional files) error = %v, want nil", err)
	}
	optionalFiles := readZipEntries(t, withoutOptional)
	if _, ok := optionalFiles["README.md"]; ok {
		t.Errorf("GenerateScaffold(IncludeReadme=false) unexpectedly contains README.md")
	}
	if _, ok := optionalFiles["mock/template-data.json"]; ok {
		t.Errorf("GenerateScaffold(IncludeMockData=false) unexpectedly contains mock/template-data.json")
	}
}

func readZipEntries(t *testing.T, content []byte) map[string]string {
	t.Helper()

	reader, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		t.Fatalf("zip.NewReader() error = %v, want nil", err)
	}

	files := make(map[string]string, len(reader.File))
	for _, file := range reader.File {
		handle, err := file.Open()
		if err != nil {
			t.Fatalf("Open(%q) error = %v, want nil", file.Name, err)
		}
		data, err := io.ReadAll(handle)
		if closeErr := handle.Close(); closeErr != nil {
			t.Fatalf("Close(%q) error = %v, want nil", file.Name, closeErr)
		}
		if err != nil {
			t.Fatalf("ReadAll(%q) error = %v, want nil", file.Name, err)
		}
		files[file.Name] = string(data)
	}
	return files
}
