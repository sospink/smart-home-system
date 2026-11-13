package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// TemplateService 负责应用模板库、模板导入和脚手架生成能力。
type TemplateService struct {
	projectService *ProjectService
}

// TemplateListQuery 描述模板列表页筛选参数。
type TemplateListQuery struct {
	Keyword  string
	Category string
}

// TemplateModuleItem 描述模板预置模块。
type TemplateModuleItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// TemplateAPIItem 描述模板附带的 API 说明。
type TemplateAPIItem struct {
	Name        string `json:"name"`
	Method      string `json:"method"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

// TemplateScaffoldFile 描述脚手架导出时的文件定义。
type TemplateScaffoldFile struct {
	Path        string `json:"path"`
	Description string `json:"description"`
}

// TemplateListItem 描述模板列表页单条模板卡片。
type TemplateListItem struct {
	Code           string               `json:"code"`
	Name           string               `json:"name"`
	Category       string               `json:"category"`
	Summary        string               `json:"summary"`
	Tags           []string             `json:"tags"`
	Scenes         []string             `json:"scenes"`
	Modules        []TemplateModuleItem `json:"modules"`
	TargetTypes    []string             `json:"target_types"`
	DefaultVersion string               `json:"default_version"`
}

// TemplateListResult 描述模板列表查询结果。
type TemplateListResult struct {
	Items []TemplateListItem `json:"items"`
	Total int                `json:"total"`
}

// TemplateDetail 描述模板详情页完整内容。
type TemplateDetail struct {
	TemplateListItem
	Description        string                 `json:"description"`
	PreviewHighlights  []string               `json:"preview_highlights"`
	Architecture       []string               `json:"architecture"`
	APIReferences      []TemplateAPIItem      `json:"api_references"`
	UsageGuide         []string               `json:"usage_guide"`
	ImportGuide        []string               `json:"import_guide"`
	ScaffoldFiles      []TemplateScaffoldFile `json:"scaffold_files"`
	RecommendedModules int                    `json:"recommended_modules"`
	RecommendedWidgets int                    `json:"recommended_widgets"`
}

// TemplateImportInput 描述模板导入时的输入参数。
type TemplateImportInput struct {
	ProjectName string
	ProjectCode string
	TargetType  string
	OwnerName   string
	Description string
}

// TemplateImportResult 描述模板导入结果。
type TemplateImportResult struct {
	Template    TemplateListItem `json:"template"`
	Project     ProjectListItem  `json:"project"`
	NextActions []string         `json:"next_actions"`
}

// TemplateScaffoldInput 描述脚手架导出的输入参数。
type TemplateScaffoldInput struct {
	TemplateCode    string
	ProjectName     string
	ProjectCode     string
	TargetType      string
	PackageManager  string
	IncludeReadme   bool
	IncludeMockData bool
}

type templateDefinition struct {
	TemplateListItem
	Description        string
	PreviewHighlights  []string
	Architecture       []string
	APIReferences      []TemplateAPIItem
	UsageGuide         []string
	ImportGuide        []string
	ScaffoldFiles      []TemplateScaffoldFile
	RecommendedModules int
	RecommendedWidgets int
}

// NewTemplateService 负责创建模板服务。
func NewTemplateService(projectService *ProjectService) *TemplateService {
	return &TemplateService{projectService: projectService}
}

// ListTemplates 负责按关键字和分类返回模板列表。
func (s *TemplateService) ListTemplates(_ context.Context, query TemplateListQuery) (*TemplateListResult, error) {
	filtered := make([]TemplateListItem, 0, len(templateDefinitions))
	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	category := strings.TrimSpace(query.Category)

	for _, item := range templateDefinitions {
		if category != "" && item.Category != category {
			continue
		}

		if keyword != "" && !matchTemplateKeyword(item, keyword) {
			continue
		}

		filtered = append(filtered, item.TemplateListItem)
	}

	return &TemplateListResult{
		Items: filtered,
		Total: len(filtered),
	}, nil
}

// GetTemplateDetail 负责返回指定模板的详细说明。
func (s *TemplateService) GetTemplateDetail(_ context.Context, templateCode string) (*TemplateDetail, error) {
	definition, err := findTemplateDefinition(templateCode)
	if err != nil {
		return nil, err
	}

	return &TemplateDetail{
		TemplateListItem:   definition.TemplateListItem,
		Description:        definition.Description,
		PreviewHighlights:  definition.PreviewHighlights,
		Architecture:       definition.Architecture,
		APIReferences:      definition.APIReferences,
		UsageGuide:         definition.UsageGuide,
		ImportGuide:        definition.ImportGuide,
		ScaffoldFiles:      definition.ScaffoldFiles,
		RecommendedModules: definition.RecommendedModules,
		RecommendedWidgets: definition.RecommendedWidgets,
	}, nil
}

// ImportTemplate 负责将模板导入为真实应用项目。
func (s *TemplateService) ImportTemplate(
	ctx context.Context,
	templateCode string,
	input TemplateImportInput,
) (*TemplateImportResult, error) {
	if s.projectService == nil || s.projectService.amis == nil {
		return nil, fmt.Errorf("低代码页面服务不可用，无法完成模板导入")
	}

	definition, err := findTemplateDefinition(templateCode)
	if err != nil {
		return nil, err
	}

	projectCode := strings.TrimSpace(input.ProjectCode)
	if projectCode == "" {
		projectCode = fmt.Sprintf("%s-%d", templateCode, time.Now().Unix())
	}

	targetType := normalizeTemplateTargetType(input.TargetType, definition.TargetTypes)
	projectName := strings.TrimSpace(input.ProjectName)
	if projectName == "" {
		projectName = definition.Name + "演示项目"
	}

	ownerName := strings.TrimSpace(input.OwnerName)
	if ownerName == "" {
		ownerName = "系统管理员"
	}

	projectDescription := strings.TrimSpace(input.Description)
	if projectDescription == "" {
		projectDescription = definition.Summary
	}

	// 模板导入必须同时生成项目与低代码页面，避免后续编辑器只打开通用默认页。
	schemaJSON, err := buildTemplateAmisSchema(projectName, projectCode, targetType, definition)
	if err != nil {
		return nil, err
	}

	var pageResult *AmisProjectPageResult
	err = s.projectService.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		transactionProjectService := s.projectService.withTransaction(tx)
		project, createErr := transactionProjectService.CreateProject(ctx, ProjectInput{
			Name:           projectName,
			ProjectCode:    projectCode,
			TargetType:     targetType,
			Status:         "draft",
			TemplateName:   definition.Name,
			ModuleCount:    definition.RecommendedModules,
			ComponentCount: definition.RecommendedWidgets,
			OwnerName:      ownerName,
			Description:    projectDescription,
			EntryPath:      templateProjectEntryPath(targetType),
			LatestVersion:  definition.DefaultVersion,
		})
		if createErr != nil {
			return createErr
		}

		// 项目和模板专属页面必须在同一事务中落库，避免异常时留下不可编辑的半成品。
		pageResult, createErr = transactionProjectService.amis.SaveProjectPage(ctx, AmisProjectPageSaveInput{
			ProjectID:  project.ID,
			SchemaJSON: schemaJSON,
			UpdatedBy:  ownerName,
		})
		return createErr
	})
	if err != nil {
		return nil, fmt.Errorf("导入模板项目失败: %w", err)
	}

	return &TemplateImportResult{
		Template: definition.TemplateListItem,
		Project:  pageResult.Project,
		NextActions: []string{
			"模板专属低代码页面已初始化，可进入低代码工作台继续修改",
			"根据模板内置 API 和组件配置补充项目参数",
			"完成后可继续进入版本控制、打包和发布链路",
		},
	}, nil
}

// templateProjectEntryPath 负责按产物类型写入编辑态项目入口，公开地址由发布服务另行生成。
func templateProjectEntryPath(targetType string) string {
	if targetType == "H5" {
		return "/pages/home"
	}
	return "/"
}

// GenerateScaffold 负责导出模板脚手架压缩包。
func (s *TemplateService) GenerateScaffold(
	_ context.Context,
	input TemplateScaffoldInput,
) ([]byte, string, error) {
	definition, err := findTemplateDefinition(input.TemplateCode)
	if err != nil {
		return nil, "", err
	}

	projectName := strings.TrimSpace(input.ProjectName)
	if projectName == "" {
		projectName = definition.Name + "脚手架"
	}

	projectCode := strings.TrimSpace(input.ProjectCode)
	if projectCode == "" {
		projectCode = fmt.Sprintf("%s-scaffold", definition.Code)
	}

	targetType := normalizeTemplateTargetType(input.TargetType, definition.TargetTypes)
	packageManager := strings.TrimSpace(input.PackageManager)
	if packageManager == "" {
		packageManager = "pnpm"
	}

	buffer := bytes.NewBuffer(nil)
	archive := zip.NewWriter(buffer)

	manifest := map[string]any{
		"project_name":      projectName,
		"project_code":      projectCode,
		"template_code":     definition.Code,
		"template_name":     definition.Name,
		"target_type":       targetType,
		"default_version":   definition.DefaultVersion,
		"recommended_steps": definition.UsageGuide,
	}
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("生成模板脚手架清单失败: %w", err)
	}

	fileContents := map[string]string{
		"manifest.json":               string(manifestJSON),
		"src/config/app-config.json":  buildTemplateConfigJSON(projectName, projectCode, targetType, definition),
		"src/pages/home-page.json":    buildTemplatePageJSON(projectName, projectCode, targetType, definition),
		"src/components/catalog.json": buildTemplateCatalogJSON(definition),
	}

	if input.IncludeReadme {
		fileContents["README.md"] = buildTemplateReadme(projectName, packageManager, definition)
	}
	if input.IncludeMockData {
		fileContents["mock/template-data.json"] = buildTemplateMockJSON(definition)
	}

	for path, content := range fileContents {
		if err := writeZipEntry(archive, path, content); err != nil {
			return nil, "", err
		}
	}

	if err := archive.Close(); err != nil {
		return nil, "", fmt.Errorf("关闭模板脚手架压缩包失败: %w", err)
	}

	fileName := fmt.Sprintf("%s-%s-scaffold.zip", definition.Code, strings.ToLower(targetType))
	return buffer.Bytes(), fileName, nil
}

// ListScaffoldTemplates 负责返回脚手架工具可选模板。
func (s *TemplateService) ListScaffoldTemplates(_ context.Context) ([]TemplateListItem, error) {
	items := make([]TemplateListItem, 0, len(templateDefinitions))
	for _, item := range templateDefinitions {
		items = append(items, item.TemplateListItem)
	}
	return items, nil
}

func matchTemplateKeyword(item templateDefinition, keyword string) bool {
	if strings.Contains(strings.ToLower(item.Name), keyword) ||
		strings.Contains(strings.ToLower(item.Summary), keyword) ||
		strings.Contains(strings.ToLower(item.Description), keyword) {
		return true
	}

	for _, tag := range item.Tags {
		if strings.Contains(strings.ToLower(tag), keyword) {
			return true
		}
	}

	for _, scene := range item.Scenes {
		if strings.Contains(strings.ToLower(scene), keyword) {
			return true
		}
	}

	return false
}

func findTemplateDefinition(templateCode string) (templateDefinition, error) {
	code := strings.TrimSpace(templateCode)
	for _, item := range templateDefinitions {
		if item.Code == code {
			return item, nil
		}
	}
	return templateDefinition{}, fmt.Errorf("模板不存在")
}

func normalizeTemplateTargetType(targetType string, supported []string) string {
	current := strings.TrimSpace(targetType)
	if current == "" && len(supported) > 0 {
		return supported[0]
	}

	for _, item := range supported {
		if item == current {
			return item
		}
	}

	if len(supported) > 0 {
		return supported[0]
	}
	return "Web"
}

func writeZipEntry(archive *zip.Writer, path string, content string) error {
	writer, err := archive.Create(path)
	if err != nil {
		return fmt.Errorf("创建模板脚手架文件失败: %w", err)
	}
	if _, err := writer.Write([]byte(content)); err != nil {
		return fmt.Errorf("写入模板脚手架文件失败: %w", err)
	}
	return nil
}

func buildTemplateConfigJSON(projectName string, projectCode string, targetType string, definition templateDefinition) string {
	content, _ := json.MarshalIndent(map[string]any{
		"name":            projectName,
		"project_code":    projectCode,
		"target_type":     targetType,
		"template_name":   definition.Name,
		"module_count":    definition.RecommendedModules,
		"component_count": definition.RecommendedWidgets,
		"scenes":          definition.Scenes,
	}, "", "  ")
	return string(content)
}

func buildTemplatePageJSON(projectName string, projectCode string, targetType string, definition templateDefinition) string {
	content, err := buildTemplateAmisSchema(projectName, projectCode, targetType, definition)
	if err != nil {
		return `{"type":"page","title":"模板页面初始化失败","body":"模板页面配置生成失败"}`
	}
	return content
}

func buildTemplateAmisSchema(projectName string, projectCode string, targetType string, definition templateDefinition) (string, error) {
	// 这里生成的是可被 Amis 子系统继续编辑的页面骨架，导入和脚手架导出共用同一份结构。
	schema := map[string]any{
		"type":      "page",
		"title":     projectName + " 低代码工作台",
		"className": "smart-dashboard-page template-powered-page",
		"data": map[string]any{
			"templateCode":          definition.Code,
			"templateName":          definition.Name,
			"projectCode":           projectCode,
			"targetType":            targetType,
			"scenes":                definition.Scenes,
			"templateApiReferences": definition.APIReferences,
		},
		"body": []any{
			smartDashboardContainer("smart-dashboard-root", []any{
				smartDashboardContainer("smart-dashboard", []any{
					smartDashboardComponent("smart-dashboard-hero", map[string]any{
						"title":    definition.Name,
						"subtitle": definition.Summary,
						"status":   targetType + " 模板已初始化",
						"syncText": "模板编码：" + definition.Code,
					}),
					smartDashboardContainer("smart-dashboard__metrics", []any{
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "预置模块", "value": definition.RecommendedModules, "unit": "个", "trend": strings.Join(definition.Scenes, " / "), "desktopSpan": 3}),
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "推荐组件", "value": definition.RecommendedWidgets, "unit": "个", "trend": "可继续拖拽调整", "desktopSpan": 3}),
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "适配终端", "value": targetType, "unit": "", "trend": strings.Join(definition.TargetTypes, " / "), "desktopSpan": 3}),
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "API 参考", "value": len(definition.APIReferences), "unit": "个", "trend": "复用平台 /api/v1", "desktopSpan": 3}),
					}),
					smartDashboardContainer("smart-dashboard__main", []any{
						smartDashboardComponent("smart-dashboard-trend-panel", map[string]any{
							"title":       "模板接口参考",
							"subtitle":    "API 参考",
							"desktopSpan": 7,
							"items":       buildTemplateAPIItems(definition.APIReferences),
							"values":      buildTemplateSceneValues(definition.Scenes),
						}),
						smartDashboardComponent("smart-dashboard-room-panel", map[string]any{
							"title":       "预置业务模块",
							"subtitle":    definition.Category + " 模板骨架",
							"desktopSpan": 5,
							"items":       buildTemplateModuleItems(definition.Modules),
						}),
					}),
					smartDashboardContainer("smart-dashboard__secondary", []any{
						smartDashboardComponent("smart-dashboard-alert-panel", map[string]any{
							"title":       "合同场景覆盖",
							"subtitle":    "模板验收映射",
							"desktopSpan": 6,
							"items":       buildTemplateSceneItems(definition.Scenes),
						}),
						smartDashboardComponent("smart-dashboard-scene-panel", map[string]any{
							"title":       "导入后配置建议",
							"subtitle":    "后续动作",
							"desktopSpan": 6,
							"actions":     definition.UsageGuide,
						}),
					}),
					smartDashboardContainer("smart-dashboard__runtime", []any{
						smartDashboardComponent("smart-dashboard-room-panel", map[string]any{
							"title":       "当前工作空间真实设备",
							"subtitle":    "平台运行数据",
							"apiBinding":  "/api/amis/runtime/dashboard",
							"desktopSpan": 12,
							"items":       []string{},
						}),
					}),
				}),
			}),
		},
	}

	content, err := json.Marshal(schema)
	if err != nil {
		return "", fmt.Errorf("生成模板低代码页面失败: %w", err)
	}
	return string(content), nil
}

func buildTemplateAPIItems(items []TemplateAPIItem) []any {
	result := make([]any, 0, len(items))
	for _, item := range items {
		result = append(result, fmt.Sprintf("%s %s|%s|%s", item.Method, item.Path, item.Name, item.Description))
	}
	if len(result) == 0 {
		return []any{"GET /api/v1/devices|设备列表|读取当前工作空间设备数据"}
	}
	return result
}

func buildTemplateModuleItems(items []TemplateModuleItem) []any {
	result := make([]any, 0, len(items))
	for _, item := range items {
		result = append(result, fmt.Sprintf("%s|%s|已初始化", item.Name, item.Description))
	}
	return result
}

func buildTemplateSceneItems(items []string) []any {
	result := make([]any, 0, len(items))
	for _, item := range items {
		result = append(result, fmt.Sprintf("高|%s|已映射到合同场景", item))
	}
	return result
}

func buildTemplateSceneValues(items []string) []any {
	result := make([]any, 0, len(items))
	for index, item := range items {
		result = append(result, map[string]any{
			"label": item,
			"value": "已覆盖",
			"width": 56 + index*8,
		})
	}
	return result
}

func buildTemplateCatalogJSON(definition templateDefinition) string {
	content, _ := json.MarshalIndent(map[string]any{
		"template_code": definition.Code,
		"tags":          definition.Tags,
		"apis":          definition.APIReferences,
		"scaffold":      definition.ScaffoldFiles,
	}, "", "  ")
	return string(content)
}

func buildTemplateReadme(projectName string, packageManager string, definition templateDefinition) string {
	return fmt.Sprintf(
		"# %s\n\n模板来源：%s\n\n## 安装\n\n```bash\n%s install\n```\n\n## 模板说明\n- %s\n\n## 快速开始\n- %s\n",
		projectName,
		definition.Name,
		packageManager,
		definition.Description,
		strings.Join(definition.UsageGuide, "\n- "),
	)
}

func buildTemplateMockJSON(definition templateDefinition) string {
	content, _ := json.MarshalIndent(map[string]any{
		"template_code": definition.Code,
		"is_sample":     true,
		"usage":         "仅用于脚手架本地界面预览，不得作为真实设备或业务统计数据",
		"metrics": []map[string]any{
			{"name": "online_rate", "value": 96, "is_sample": true},
			{"name": "energy_kwh", "value": 328.6, "is_sample": true},
			{"name": "temperature", "value": 24.3, "is_sample": true},
		},
		"scenes": definition.Scenes,
	}, "", "  ")
	return string(content)
}

// templateScaffoldFiles 返回脚手架工具真实可导出的完整文件清单，选配文件在说明中明确生成条件。
func templateScaffoldFiles() []TemplateScaffoldFile {
	return []TemplateScaffoldFile{
		{Path: "manifest.json", Description: "项目名称、模板编码、目标端与推荐步骤清单"},
		{Path: "src/config/app-config.json", Description: "应用基础配置与模板场景信息"},
		{Path: "src/pages/home-page.json", Description: "与模板导入同源的 Amis 首页页面骨架"},
		{Path: "src/components/catalog.json", Description: "模板组件、API 参考与脚手架目录"},
		{Path: "README.md", Description: "勾选“包含 README”后生成的项目说明"},
		{Path: "mock/template-data.json", Description: "勾选“包含示例数据”后生成，内容带明确样例标识"},
	}
}

var templateDefinitions = []templateDefinition{
	{
		TemplateListItem: TemplateListItem{
			Code:           "lighting-center",
			Name:           "全屋照明中控模板",
			Category:       "照明",
			Summary:        "适合展示楼层、房间与主灯联动控制。",
			Tags:           []string{"灯光控制", "楼层分区", "高频"},
			Scenes:         []string{"智能照明", "场景联动"},
			TargetTypes:    []string{"Web", "H5"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "设备列表", Description: "展示照明设备在线状态与最近操作"},
				{Name: "联动场景", Description: "回家、离家、会客等灯光联动模式"},
				{Name: "快捷面板", Description: "高频开关、亮度与色温快捷控制"},
			},
		},
		Description:        "面向整屋照明控制场景，默认包含分区控制、亮度联动和照明分组。",
		PreviewHighlights:  []string{"楼层导航", "房间灯光状态看板", "快捷场景面板", "照明设备实时状态"},
		Architecture:       []string{"Amis 页面布局", "设备状态数据面板", "照明控制 API 编排", "H5 输出适配层"},
		APIReferences:      []TemplateAPIItem{{Name: "灯光设备列表", Method: "GET", Path: "/api/v1/devices?category=light&sourceScope=real", Description: "查询当前工作空间真实灯光实体"}, {Name: "灯光开关遥测", Method: "GET", Path: "/api/v1/data/query?metricType=switch_state&sourceScope=real", Description: "读取真实灯光开关状态上报"}},
		UsageGuide:         []string{"导入模板后先绑定照明类设备", "补充房间分组与楼层信息", "在低代码工作台中调整面板布局"},
		ImportGuide:        []string{"创建照明项目", "自动导入默认模块", "跳转到工作台继续配置"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 6,
		RecommendedWidgets: 14,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "hvac-dashboard",
			Name:           "环境调节模板",
			Category:       "环境",
			Summary:        "适合展示空调、新风、温湿度设备联动。",
			Tags:           []string{"温控", "空调", "环境"},
			Scenes:         []string{"环境监测", "场景联动"},
			TargetTypes:    []string{"Web", "H5"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "设备状态", Description: "空调、新风、地暖和传感器状态"},
				{Name: "温湿度趋势", Description: "最近 24 小时环境曲线"},
				{Name: "自动策略", Description: "温度区间自动切换运行模式"},
			},
		},
		Description:        "用于环境监测与调节联动，适合空调、新风、地暖和环境传感器组合展示。",
		PreviewHighlights:  []string{"温湿度双曲线", "新风联动开关", "告警阈值提醒"},
		Architecture:       []string{"环境数据采集规则", "趋势分析图表", "设备控制命令面板"},
		APIReferences:      []TemplateAPIItem{{Name: "环境数据查询", Method: "GET", Path: "/api/v1/data/query?metricType=temperature&sourceScope=real", Description: "查询真实温度采集数据"}, {Name: "设备控制", Method: "POST", Path: "/api/v1/devices/:id/control", Description: "替换设备 ID 后下发真实设备控制指令"}},
		UsageGuide:         []string{"绑定环境设备与传感器", "设置温湿度阈值", "调整联动策略"},
		ImportGuide:        []string{"导入模板并选择目标类型", "确认环境设备清单", "生成可视化调节面板"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 5,
		RecommendedWidgets: 12,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "security-gate",
			Name:           "安防门禁模板",
			Category:       "安防",
			Summary:        "用于门锁、门磁、摄像头和告警策略展示。",
			Tags:           []string{"门禁", "告警", "摄像头"},
			Scenes:         []string{"安防监控"},
			TargetTypes:    []string{"Web"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "访客记录", Description: "门锁开门与访客识别记录"},
				{Name: "告警时间线", Description: "异常开门、门磁触发时间线"},
				{Name: "实时状态", Description: "门锁、电量、摄像头在线状态"},
			},
		},
		Description:        "面向家庭安防与门禁管理，整合门锁、门磁、摄像头和异常告警联动。",
		PreviewHighlights:  []string{"访客时间线", "安防告警面板", "门禁控制卡片"},
		Architecture:       []string{"告警数据采集", "设备状态监控", "分享与回放入口"},
		APIReferences:      []TemplateAPIItem{{Name: "安防告警数据", Method: "GET", Path: "/api/v1/data/query?sourceType=alert&sourceScope=real", Description: "查询当前工作空间真实安防告警采集数据"}, {Name: "安防设备列表", Method: "GET", Path: "/api/v1/devices?sourceScope=real", Description: "读取当前工作空间真实设备后按门锁、门磁与摄像头分类展示"}},
		UsageGuide:         []string{"导入模板后绑定门锁和摄像头", "确认告警推送人", "进入项目管理继续发布"},
		ImportGuide:        []string{"创建安防项目", "导入告警模块", "绑定设备与权限"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 5,
		RecommendedWidgets: 11,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "energy-monitor",
			Name:           "家庭能源看板模板",
			Category:       "能源",
			Summary:        "展示用电趋势、峰谷电价和设备能耗统计。",
			Tags:           []string{"能耗", "统计", "分析"},
			Scenes:         []string{"能源管理"},
			TargetTypes:    []string{"Web"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "能耗趋势", Description: "家庭能耗按日 / 周 / 月展示"},
				{Name: "设备排行", Description: "设备耗电排行和峰值提醒"},
				{Name: "导出报表", Description: "CSV / Excel 报表导出"},
			},
		},
		Description:        "聚焦能源管理与用电分析，适合验收时展示趋势、排行和导出链路。",
		PreviewHighlights:  []string{"能耗折线图", "设备排行柱状图", "峰谷分析卡片"},
		Architecture:       []string{"数据采集规则", "统计分析聚合", "图表与导出模块"},
		APIReferences:      []TemplateAPIItem{{Name: "能耗分析", Method: "GET", Path: "/api/v1/data/analytics?metricType=energy_kwh&sourceScope=real", Description: "查询真实能耗统计"}, {Name: "报表导出", Method: "GET", Path: "/api/v1/data/export?metricType=energy_kwh&sourceScope=real&format=xlsx", Description: "导出真实能耗数据报表"}},
		UsageGuide:         []string{"绑定能耗计量设备", "检查导出规则", "发布前确认分析周期"},
		ImportGuide:        []string{"导入模板后自动生成能耗看板", "检查导出格式", "继续前往应用打包"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 4,
		RecommendedWidgets: 10,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "scene-linkage",
			Name:           "场景联动模板",
			Category:       "场景",
			Summary:        "适合演示回家、离家、睡眠等模式切换。",
			Tags:           []string{"场景", "自动化", "联动"},
			Scenes:         []string{"场景联动"},
			TargetTypes:    []string{"Web", "H5"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "联动流程", Description: "多设备联动流程可视化"},
				{Name: "执行历史", Description: "最近场景执行记录"},
				{Name: "设备动作", Description: "场景内设备动作编排"},
			},
		},
		Description:        "用于回家、离家、会客、睡眠等场景联动，是低代码工作台的典型模板。",
		PreviewHighlights:  []string{"联动流程图", "执行日志", "触发器配置"},
		Architecture:       []string{"Amis 交互面板", "设备动作编排", "执行日志服务"},
		APIReferences:      []TemplateAPIItem{{Name: "场景列表", Method: "GET", Path: "/api/v1/scenes", Description: "查询当前工作空间场景定义"}, {Name: "场景执行记录", Method: "GET", Path: "/api/v1/scenes/:id/executions", Description: "替换场景 ID 后查询真实执行历史与动作回执"}},
		UsageGuide:         []string{"导入模板后配置触发器", "绑定目标设备", "在预览页验证联动结果"},
		ImportGuide:        []string{"导入基础联动流程", "检查默认场景参数", "按业务需要修改动作链"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 5,
		RecommendedWidgets: 13,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "elder-care",
			Name:           "长者看护模板",
			Category:       "健康",
			Summary:        "适合老人房呼叫、环境监测和异常预警。",
			Tags:           []string{"健康", "预警", "安全"},
			Scenes:         []string{"环境监测", "安防监控"},
			TargetTypes:    []string{"Web", "H5"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "生命体征", Description: "呼叫、活动、睡眠等指标展示"},
				{Name: "呼叫中心", Description: "紧急呼叫与响应记录"},
				{Name: "异常提醒", Description: "环境异常与长时间静止告警"},
			},
		},
		Description:        "面向看护场景，整合老人房环境监测、异常提醒和紧急呼叫处理。",
		PreviewHighlights:  []string{"异常提醒", "看护状态总览", "紧急呼叫按钮"},
		Architecture:       []string{"传感器采集", "告警策略", "通知与响应回执"},
		APIReferences:      []TemplateAPIItem{{Name: "预警指标", Method: "GET", Path: "/api/v1/data/analytics?metricType=pm25&sourceScope=real", Description: "查询真实环境指标统计，未接入时返回空结果"}},
		UsageGuide:         []string{"绑定传感器与呼叫设备", "配置看护阈值", "确认通知人"},
		ImportGuide:        []string{"导入基础监测模板", "检查异常提醒规则", "生成看护首页"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 4,
		RecommendedWidgets: 9,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "villa-panel",
			Name:           "别墅分区控制模板",
			Category:       "照明",
			Summary:        "适合多楼层、多区域分区管理。",
			Tags:           []string{"别墅", "多楼层", "区域"},
			Scenes:         []string{"智能照明", "环境监测"},
			TargetTypes:    []string{"Web"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "楼层导航", Description: "多楼层切换和区域过滤"},
				{Name: "区域总览", Description: "区域设备数量、在线率和快捷控制"},
				{Name: "快速控制", Description: "灯光、窗帘、空调联合操作"},
			},
		},
		Description:        "适合别墅、多层住宅的统一分区控制，是展示复杂布局和设备总览的高价值模板。",
		PreviewHighlights:  []string{"楼层导航", "区域卡片", "设备总览面板"},
		Architecture:       []string{"楼层分区配置", "设备控制面板", "场景联动补充模块"},
		APIReferences:      []TemplateAPIItem{{Name: "分区设备列表", Method: "GET", Path: "/api/v1/devices?sourceScope=real", Description: "查询当前登录会话工作空间内的真实设备，不接受客户端指定租户"}},
		UsageGuide:         []string{"完善楼层与区域命名", "补充设备标签", "继续进入可视化设计工具微调布局"},
		ImportGuide:        []string{"导入楼层布局", "绑定分区设备", "生成总览与控制页面"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 6,
		RecommendedWidgets: 15,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "device-oob",
			Name:           "设备开箱交付模板",
			Category:       "交付",
			Summary:        "适合演示设备注册、模板导入和项目初始化。",
			Tags:           []string{"交付", "初始化", "注册"},
			Scenes:         []string{"设备接入", "场景联动"},
			TargetTypes:    []string{"Web"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "模板导入", Description: "选择模板并快速生成项目"},
				{Name: "设备绑定", Description: "新设备绑定与分组初始化"},
				{Name: "初始化指引", Description: "交付人员操作流程与完成状态"},
			},
		},
		Description:        "用于交付场景，重点展示模板导入、设备注册与初始化步骤，是模板导入能力的直接演示模板。",
		PreviewHighlights:  []string{"初始化步骤条", "设备绑定清单", "交付状态总览"},
		Architecture:       []string{"模板导入中心", "设备绑定表单", "初始化日志记录"},
		APIReferences:      []TemplateAPIItem{{Name: "创建项目", Method: "POST", Path: "/api/v1/projects", Description: "创建当前工作空间应用项目"}, {Name: "设备列表", Method: "GET", Path: "/api/v1/devices?sourceScope=real", Description: "读取当前工作空间待绑定的真实设备"}},
		UsageGuide:         []string{"用于演示模板导入闭环", "选择模板后自动创建项目", "继续在应用项目管理中跟进打包发布"},
		ImportGuide:        []string{"创建交付项目", "绑定设备与工作空间", "生成初始化脚手架"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 3,
		RecommendedWidgets: 8,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "elder-health-board",
			Name:           "老人健康监护大屏模板",
			Category:       "健康",
			Summary:        "适合展示长者房间环境、活动趋势、异常预警与呼叫记录。",
			Tags:           []string{"健康监护", "看护大屏", "预警"},
			Scenes:         []string{"环境监测", "安防监控"},
			TargetTypes:    []string{"Web", "H5"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "健康概览", Description: "展示呼叫、活动、睡眠与环境状态"},
				{Name: "异常预警", Description: "长时间静止、温湿度异常与门磁提醒"},
				{Name: "家属通知", Description: "记录最近通知、确认与处置结果"},
			},
		},
		Description:        "聚焦长者看护场景，适合用于展示健康监护、环境安全与异常预警协同能力。",
		PreviewHighlights:  []string{"健康总览卡", "活动趋势图", "异常提醒列表", "家属响应记录"},
		Architecture:       []string{"环境采集规则", "异常预警规则", "家属通知与回执中心"},
		APIReferences:      []TemplateAPIItem{{Name: "健康采集数据", Method: "GET", Path: "/api/v1/data/query?metricType=temperature&sourceScope=real", Description: "读取真实环境采集数据"}, {Name: "异常分析", Method: "GET", Path: "/api/v1/data/analytics?metricType=pm25&sourceScope=real", Description: "读取真实环境指标统计，未接入时返回空结果"}},
		UsageGuide:         []string{"导入模板后先绑定老人房设备", "检查预警通知人配置", "再进入预览页核对提醒链路"},
		ImportGuide:        []string{"创建健康监护项目", "补充环境与呼叫设备", "生成监护首页与预警看板"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 5,
		RecommendedWidgets: 12,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "visitor-access-board",
			Name:           "访客门禁记录看板模板",
			Category:       "安防",
			Summary:        "适合展示访客出入、门禁记录、门锁状态与安防告警。",
			Tags:           []string{"访客门禁", "出入记录", "安防看板"},
			Scenes:         []string{"安防监控"},
			TargetTypes:    []string{"Web"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "访客记录", Description: "展示最近访客到访、识别与离开记录"},
				{Name: "门禁状态", Description: "展示门锁、电量、门磁和异常开门状态"},
				{Name: "安防联动", Description: "展示摄像头抓拍、告警和共享链路"},
			},
		},
		Description:        "面向门禁与安防验收展示，适合把门锁、访客、摄像头与异常事件集中在一个看板中呈现。",
		PreviewHighlights:  []string{"访客出入记录", "门锁状态卡", "异常开门告警", "抓拍联动摘要"},
		Architecture:       []string{"门禁事件记录", "安防设备状态聚合", "抓拍与告警联动"},
		APIReferences:      []TemplateAPIItem{{Name: "设备状态", Method: "GET", Path: "/api/v1/devices?sourceScope=real", Description: "读取当前工作空间真实设备后按门锁、门磁与摄像头分类展示"}, {Name: "安防告警数据", Method: "GET", Path: "/api/v1/data/query?sourceType=alert&sourceScope=real", Description: "读取已接入平台的真实安防告警，未接入时返回空结果"}},
		UsageGuide:         []string{"导入模板后绑定门锁和门磁", "检查访客记录数据源", "进入分享页生成门禁看板链接"},
		ImportGuide:        []string{"创建访客门禁项目", "导入记录与告警模块", "绑定摄像头与门锁设备"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 4,
		RecommendedWidgets: 10,
	},
	{
		TemplateListItem: TemplateListItem{
			Code:           "multi-room-environment",
			Name:           "多房间环境对比看板模板",
			Category:       "环境",
			Summary:        "适合展示多房间温湿度、空气质量与舒适度排行。",
			Tags:           []string{"环境对比", "多房间", "舒适度"},
			Scenes:         []string{"环境监测", "能源管理"},
			TargetTypes:    []string{"Web", "H5"},
			DefaultVersion: "v1.0.0",
			Modules: []TemplateModuleItem{
				{Name: "房间环境矩阵", Description: "展示房间维度的温湿度、CO₂ 与 PM2.5"},
				{Name: "舒适度排行", Description: "按房间综合评分展示环境质量排名"},
				{Name: "节能建议", Description: "给出高能耗空间的优化建议和策略"},
			},
		},
		Description:        "面向多房间环境监测和运营展示，适合将温湿度、空气质量和舒适度对比集中呈现在同一个看板。",
		PreviewHighlights:  []string{"房间环境矩阵", "舒适度排行", "环境趋势曲线", "节能建议卡"},
		Architecture:       []string{"房间环境聚合查询", "舒适度评分规则", "节能建议生成模块"},
		APIReferences:      []TemplateAPIItem{{Name: "环境数据查询", Method: "GET", Path: "/api/v1/data/query?metricType=humidity&sourceScope=real", Description: "读取真实房间环境数据"}, {Name: "环境统计分析", Method: "GET", Path: "/api/v1/data/analytics?metricType=temperature&sourceScope=real", Description: "读取真实房间统计与排行"}},
		UsageGuide:         []string{"导入模板后确认房间分组", "检查环境指标映射", "按展示目标切换 Web 或 H5 版本"},
		ImportGuide:        []string{"创建环境对比项目", "导入房间矩阵与排行模块", "完成后进入工作台微调视觉布局"},
		ScaffoldFiles:      templateScaffoldFiles(),
		RecommendedModules: 5,
		RecommendedWidgets: 11,
	},
}
