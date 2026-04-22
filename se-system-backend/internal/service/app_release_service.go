package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

// AppReleaseService 负责应用发布相关业务逻辑。
type AppReleaseService struct {
	db            *gorm.DB
	publicBaseURL string
}

// AppReleaseListQuery 描述应用发布记录查询参数。
type AppReleaseListQuery struct {
	Page          int
	PageSize      int
	ProjectID     uint
	Status        string
	PublishTarget string
	Keyword       string
}

// AppReleaseInput 描述创建应用发布任务时的输入参数。
type AppReleaseInput struct {
	ProjectID     uint   `json:"project_id"`
	PackageID     *uint  `json:"package_id"`
	PublishTarget string `json:"publish_target"`
	Environment   string `json:"environment"`
	PublishedBy   string `json:"published_by"`
	Summary       string `json:"summary"`
}

// QuickPublishInput 描述低代码工作台一键发布请求。
type QuickPublishInput struct {
	ProjectID          uint
	Version            string
	Environment        string
	Summary            string
	PublishedBy        string
	FallbackSchemaJSON string
}

// QuickPublishResult 描述一键发布完成后的完整链路结果。
type QuickPublishResult struct {
	Version     ProjectVersionItem `json:"version"`
	Package     AppPackageItem     `json:"package"`
	Release     AppReleaseItem     `json:"release"`
	AccessURL   string             `json:"access_url"`
	ShareURL    string             `json:"share_url"`
	ReleaseCode string             `json:"release_code"`
	QRURL       string             `json:"qr_url"`
}

// H5PublishedPage 描述公开 H5 渲染端点需要的发布页面数据。
type H5PublishedPage struct {
	Release    AppReleaseItem  `json:"release"`
	Project    ProjectListItem `json:"project"`
	SchemaJSON string          `json:"schema_json"`
}

// AppReleaseItem 描述应用发布页表格需要展示的记录项。
type AppReleaseItem struct {
	ID            uint   `json:"id"`
	ProjectID     uint   `json:"project_id"`
	ProjectName   string `json:"project_name"`
	ReleaseCode   string `json:"release_code"`
	ReleaseName   string `json:"release_name"`
	PublishTarget string `json:"publish_target"`
	Environment   string `json:"environment"`
	Status        string `json:"status"`
	SourceVersion string `json:"source_version"`
	PackageID     *uint  `json:"package_id"`
	PackageName   string `json:"package_name"`
	AccessURL     string `json:"access_url"`
	Domain        string `json:"domain"`
	ShareURL      string `json:"share_url"`
	PublishedBy   string `json:"published_by"`
	Summary       string `json:"summary"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// AppReleaseListResult 描述应用发布记录分页结果。
type AppReleaseListResult struct {
	Items    []AppReleaseItem `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// NewAppReleaseService 负责创建应用发布服务。
func NewAppReleaseService(db *gorm.DB, publicBaseURL string) *AppReleaseService {
	return &AppReleaseService{
		db:            db,
		publicBaseURL: normalizePublicBaseURL(publicBaseURL),
	}
}

// ListReleases 负责返回应用发布记录分页结果。
func (s *AppReleaseService) ListReleases(
	ctx context.Context,
	query AppReleaseListQuery,
) (*AppReleaseListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery := s.db.WithContext(ctx).
		Model(&model.AppRelease{}).
		Preload("Project").
		Preload("Package")

	if query.ProjectID > 0 {
		dbQuery = dbQuery.Where("project_id = ?", query.ProjectID)
	}

	status := normalizeReleaseStatus(query.Status)
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	publishTarget := normalizePublishTarget(query.PublishTarget)
	if publishTarget != "" {
		dbQuery = dbQuery.Where("publish_target = ?", publishTarget)
	}

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"release_name LIKE ? OR release_code LIKE ? OR source_version LIKE ? OR domain LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计应用发布记录数量失败: %w", err)
	}

	var releases []model.AppRelease
	if err := dbQuery.
		Order("created_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&releases).Error; err != nil {
		return nil, fmt.Errorf("查询应用发布记录失败: %w", err)
	}

	items := make([]AppReleaseItem, 0, len(releases))
	for _, release := range releases {
		items = append(items, toAppReleaseItem(release))
	}

	return &AppReleaseListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateRelease 负责创建新的应用发布记录并回写项目发布状态。
func (s *AppReleaseService) CreateRelease(
	ctx context.Context,
	input AppReleaseInput,
) (*AppReleaseItem, error) {
	if input.ProjectID == 0 {
		return nil, fmt.Errorf("应用项目编号不能为空")
	}

	var createdRelease model.AppRelease
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var project model.AppProject
		if err := tx.Where("id = ?", input.ProjectID).First(&project).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("应用项目不存在")
			}

			return fmt.Errorf("查询应用项目失败: %w", err)
		}

		var selectedPackage *model.AppPackage
		if input.PackageID != nil && *input.PackageID > 0 {
			var appPackage model.AppPackage
			if err := tx.
				Where("id = ? AND project_id = ?", *input.PackageID, input.ProjectID).
				First(&appPackage).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return fmt.Errorf("所选打包记录不存在")
				}

				return fmt.Errorf("查询打包记录失败: %w", err)
			}

			selectedPackage = &appPackage
		} else {
			var latestPackage model.AppPackage
			if err := tx.
				Where("project_id = ?", input.ProjectID).
				Order("created_at desc").
				First(&latestPackage).Error; err == nil {
				selectedPackage = &latestPackage
			} else if err != gorm.ErrRecordNotFound {
				return fmt.Errorf("查询最新打包记录失败: %w", err)
			}
		}

		publishTarget := normalizePublishTarget(input.PublishTarget)
		environment := normalizeReleaseEnvironment(input.Environment, publishTarget)
		sourceVersion := strings.TrimSpace(project.LatestVersion)
		packageName := ""
		var packageID *uint
		if selectedPackage != nil {
			sourceVersion = selectedPackage.SourceVersion
			packageName = selectedPackage.PackageName
			packageID = &selectedPackage.ID
		}

		releaseCode := buildReleaseCode(project.ProjectCode)
		releaseName := fmt.Sprintf("%s-%s-%s", project.ProjectCode, sourceVersion, publishTarget)
		domain, accessURL, shareURL := s.buildReleaseURLs(project, releaseCode, publishTarget, environment)

		now := time.Now()
		createdRelease = model.AppRelease{
			ProjectID:     project.ID,
			PackageID:     packageID,
			ReleaseCode:   releaseCode,
			ReleaseName:   releaseName,
			PublishTarget: publishTarget,
			Environment:   environment,
			Status:        "success",
			SourceVersion: sourceVersion,
			PackageName:   packageName,
			AccessURL:     accessURL,
			Domain:        domain,
			ShareURL:      shareURL,
			PublishedBy:   normalizeProjectOwner(input.PublishedBy),
			Summary:       buildReleaseSummary(project.Name, publishTarget, environment, input.Summary),
		}

		if err := tx.Create(&createdRelease).Error; err != nil {
			return fmt.Errorf("创建应用发布记录失败: %w", err)
		}

		project.Status = "published"
		project.Domain = domain
		project.LastPublishedAt = &now
		if err := tx.Save(&project).Error; err != nil {
			return fmt.Errorf("回写应用项目发布状态失败: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).
		Preload("Project").
		Preload("Package").
		Where("id = ?", createdRelease.ID).
		First(&createdRelease).Error; err != nil {
		return nil, fmt.Errorf("查询最新应用发布记录失败: %w", err)
	}

	item := toAppReleaseItem(createdRelease)
	return &item, nil
}

// QuickPublish 负责把当前 Amis 页面按版本、打包、发布三步一次性落库。
func (s *AppReleaseService) QuickPublish(
	ctx context.Context,
	input QuickPublishInput,
) (*QuickPublishResult, error) {
	if input.ProjectID == 0 {
		return nil, fmt.Errorf("应用项目编号不能为空")
	}

	var createdVersion model.AppProjectVersion
	var createdPackage model.AppPackage
	var createdRelease model.AppRelease

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var project model.AppProject
		if err := tx.Where("id = ?", input.ProjectID).First(&project).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("应用项目不存在")
			}

			return fmt.Errorf("查询应用项目失败: %w", err)
		}

		schemaJSON, err := s.resolveProjectSchemaJSON(tx, project, input.FallbackSchemaJSON, normalizeProjectOwner(input.PublishedBy))
		if err != nil {
			return err
		}

		versionCode, err := buildQuickPublishVersionCode(tx, project.ID, project.LatestVersion, input.Version)
		if err != nil {
			return err
		}

		project.LatestVersion = versionCode
		project.ComponentCount = countAmisComponents(schemaJSON)
		if err := tx.Save(&project).Error; err != nil {
			return fmt.Errorf("更新项目当前版本失败: %w", err)
		}

		snapshotContent, err := marshalProjectVersionSnapshot(tx, project)
		if err != nil {
			return err
		}

		createdBy := normalizeProjectOwner(input.PublishedBy)
		changeLog := strings.TrimSpace(input.Summary)
		if changeLog == "" {
			changeLog = "低代码编辑器一键发布生成版本快照"
		}

		createdVersion = model.AppProjectVersion{
			ProjectID:   project.ID,
			VersionCode: versionCode,
			VersionName: fmt.Sprintf("%s 发布快照", versionCode),
			ChangeLog:   changeLog,
			TriggerType: "manual",
			CreatedBy:   createdBy,
			Snapshot:    snapshotContent,
		}
		if err := tx.Create(&createdVersion).Error; err != nil {
			return fmt.Errorf("创建项目版本失败: %w", err)
		}

		targetType := normalizePackageTargetType(project.TargetType)
		packageCode := buildPackageCode(project.ProjectCode)
		packageName := fmt.Sprintf("%s-%s-%s", project.ProjectCode, versionCode, strings.ToLower(targetType))
		previewURL := s.buildH5AccessURL(buildReleaseCode(project.ProjectCode + "-preview"))

		createdPackage = model.AppPackage{
			ProjectID:     project.ID,
			VersionID:     &createdVersion.ID,
			PackageCode:   packageCode,
			PackageName:   packageName,
			SourceVersion: versionCode,
			TargetType:    targetType,
			Status:        "success",
			ArtifactName:  packageName + ".zip",
			ArtifactURL:   fmt.Sprintf("/api/v1/packages/%s/download", packageCode),
			PreviewURL:    previewURL,
			QRContent:     previewURL,
			TriggerType:   "manual",
			CreatedBy:     createdBy,
			Summary:       buildPackageSummary(project.Name, targetType, versionCode, input.Summary, &createdVersion.VersionName),
		}
		if err := tx.Create(&createdPackage).Error; err != nil {
			return fmt.Errorf("创建打包记录失败: %w", err)
		}

		publishTarget := "cloud"
		environment := normalizeReleaseEnvironment(input.Environment, publishTarget)
		releaseCode := buildReleaseCode(project.ProjectCode)
		domain, accessURL, shareURL := s.buildReleaseURLs(project, releaseCode, publishTarget, environment)

		createdRelease = model.AppRelease{
			ProjectID:     project.ID,
			PackageID:     &createdPackage.ID,
			ReleaseCode:   releaseCode,
			ReleaseName:   fmt.Sprintf("%s-%s-%s", project.ProjectCode, versionCode, publishTarget),
			PublishTarget: publishTarget,
			Environment:   environment,
			Status:        "success",
			SourceVersion: versionCode,
			PackageName:   createdPackage.PackageName,
			AccessURL:     accessURL,
			Domain:        domain,
			ShareURL:      shareURL,
			PublishedBy:   createdBy,
			Summary:       buildReleaseSummary(project.Name, publishTarget, environment, input.Summary),
		}
		if err := tx.Create(&createdRelease).Error; err != nil {
			return fmt.Errorf("创建应用发布记录失败: %w", err)
		}

		now := time.Now()
		project.Status = "published"
		project.Domain = domain
		project.LastPublishedAt = &now
		if err := tx.Save(&project).Error; err != nil {
			return fmt.Errorf("回写应用项目发布状态失败: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).
		Preload("Project").
		Where("id = ?", createdVersion.ID).
		First(&createdVersion).Error; err != nil {
		return nil, fmt.Errorf("查询最新版本记录失败: %w", err)
	}
	if err := s.db.WithContext(ctx).
		Preload("Project").
		Preload("Version").
		Where("id = ?", createdPackage.ID).
		First(&createdPackage).Error; err != nil {
		return nil, fmt.Errorf("查询最新打包记录失败: %w", err)
	}
	if err := s.db.WithContext(ctx).
		Preload("Project").
		Preload("Package").
		Where("id = ?", createdRelease.ID).
		First(&createdRelease).Error; err != nil {
		return nil, fmt.Errorf("查询最新发布记录失败: %w", err)
	}

	versionItem, err := toProjectVersionItem(createdVersion, createdVersion.Project)
	if err != nil {
		return nil, err
	}
	packageItem := toAppPackageItem(createdPackage)
	releaseItem := toAppReleaseItem(createdRelease)

	return &QuickPublishResult{
		Version:     versionItem,
		Package:     packageItem,
		Release:     releaseItem,
		AccessURL:   releaseItem.AccessURL,
		ShareURL:    releaseItem.ShareURL,
		ReleaseCode: releaseItem.ReleaseCode,
		QRURL:       releaseItem.AccessURL,
	}, nil
}

// GetPublishedH5Page 负责按发布编号返回公开 H5 页面渲染数据。
func (s *AppReleaseService) GetPublishedH5Page(ctx context.Context, releaseCode string) (*H5PublishedPage, error) {
	normalizedCode := strings.TrimSpace(releaseCode)
	if normalizedCode == "" {
		return nil, fmt.Errorf("发布编号不能为空")
	}

	var release model.AppRelease
	if err := s.db.WithContext(ctx).
		Preload("Project").
		Preload("Package").
		Preload("Package.Version").
		Where("release_code = ? AND status = ?", normalizedCode, "success").
		First(&release).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("发布页面不存在")
		}

		return nil, fmt.Errorf("查询发布页面失败: %w", err)
	}

	schemaJSON := ""
	if release.Package != nil && release.Package.Version != nil {
		snapshot, err := parseProjectVersionSnapshot(release.Package.Version.Snapshot)
		if err != nil {
			return nil, err
		}
		if snapshot.LowCodePage != nil {
			schemaJSON = strings.TrimSpace(snapshot.LowCodePage.SchemaJSON)
		}
	}

	if schemaJSON == "" {
		var page model.AppProjectLowcodePage
		if err := s.db.WithContext(ctx).
			Where("project_id = ?", release.ProjectID).
			First(&page).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, fmt.Errorf("发布页面未找到低代码 Schema")
			}

			return nil, fmt.Errorf("查询发布页面 Schema 失败: %w", err)
		}
		schemaJSON = page.SchemaJSON
	}

	publicSchemaJSON, err := transformPublicH5Schema(schemaJSON)
	if err != nil {
		return nil, err
	}

	releaseItem := toAppReleaseItem(release)
	return &H5PublishedPage{
		Release:    releaseItem,
		Project:    toProjectListItem(release.Project),
		SchemaJSON: publicSchemaJSON,
	}, nil
}

// toAppReleaseItem 负责把数据库模型转换为前端列表结构。
func toAppReleaseItem(release model.AppRelease) AppReleaseItem {
	var packageID *uint
	if release.Package != nil {
		packageID = &release.Package.ID
	} else if release.PackageID != nil {
		packageID = release.PackageID
	}

	return AppReleaseItem{
		ID:            release.ID,
		ProjectID:     release.ProjectID,
		ProjectName:   release.Project.Name,
		ReleaseCode:   release.ReleaseCode,
		ReleaseName:   release.ReleaseName,
		PublishTarget: release.PublishTarget,
		Environment:   release.Environment,
		Status:        release.Status,
		SourceVersion: release.SourceVersion,
		PackageID:     packageID,
		PackageName:   release.PackageName,
		AccessURL:     release.AccessURL,
		Domain:        release.Domain,
		ShareURL:      release.ShareURL,
		PublishedBy:   release.PublishedBy,
		Summary:       release.Summary,
		CreatedAt:     release.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     release.UpdatedAt.Format(time.RFC3339),
	}
}

// normalizePublishTarget 负责统一发布目标字段。
func normalizePublishTarget(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "local":
		return "local"
	case "cloud":
		return "cloud"
	case "":
		return "cloud"
	default:
		return "cloud"
	}
}

// normalizeReleaseEnvironment 负责统一发布环境字段。
func normalizeReleaseEnvironment(value string, publishTarget string) string {
	environment := strings.TrimSpace(value)
	if environment != "" {
		return environment
	}

	if publishTarget == "local" {
		return "本地边缘节点"
	}

	return "云端正式环境"
}

// normalizeReleaseStatus 负责统一发布状态字段。
func normalizeReleaseStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "success":
		return "success"
	case "publishing":
		return "publishing"
	case "failed":
		return "failed"
	case "":
		return ""
	default:
		return ""
	}
}

// buildReleaseCode 负责生成发布记录编号。
func buildReleaseCode(projectCode string) string {
	return fmt.Sprintf("rel-%s-%d", strings.TrimSpace(projectCode), time.Now().UnixNano())
}

// buildReleaseURLs 负责根据发布目标生成独立访问地址与分享地址。
func (s *AppReleaseService) buildReleaseURLs(
	project model.AppProject,
	releaseCode string,
	publishTarget string,
	environment string,
) (string, string, string) {
	domain := s.publicBaseURL
	accessURL := s.buildH5AccessURL(releaseCode)
	shareURL := fmt.Sprintf("%s?from=share&env=%s", accessURL, url.QueryEscape(environment))
	return domain, accessURL, shareURL
}

func (s *AppReleaseService) buildH5AccessURL(releaseCode string) string {
	return fmt.Sprintf("%s/h5/%s", s.publicBaseURL, strings.TrimSpace(releaseCode))
}

// resolveProjectSchemaJSON 负责在一键发布事务内确定本次发布使用的低代码 Schema。
func (s *AppReleaseService) resolveProjectSchemaJSON(
	tx *gorm.DB,
	project model.AppProject,
	fallbackSchemaJSON string,
	updatedBy string,
) (string, error) {
	var page model.AppProjectLowcodePage
	if err := tx.Where("project_id = ?", project.ID).First(&page).Error; err == nil {
		schemaJSON := strings.TrimSpace(page.SchemaJSON)
		if schemaJSON == "" {
			return "", fmt.Errorf("项目低代码页面 Schema 为空，请先保存页面")
		}

		return schemaJSON, nil
	} else if err != gorm.ErrRecordNotFound {
		return "", fmt.Errorf("查询项目低代码页面失败: %w", err)
	}

	schemaJSON := strings.TrimSpace(fallbackSchemaJSON)
	if schemaJSON == "" {
		return "", fmt.Errorf("项目尚未保存低代码页面，请先在编辑器保存后再发布")
	}

	var parsed any
	if err := json.Unmarshal([]byte(schemaJSON), &parsed); err != nil {
		return "", fmt.Errorf("低代码页面 Schema 不是合法 JSON: %w", err)
	}

	page = model.AppProjectLowcodePage{
		ProjectID:  project.ID,
		TenantCode: project.TenantCode,
		SchemaJSON: schemaJSON,
		UpdatedBy:  normalizeProjectOwner(updatedBy),
	}
	if err := tx.Create(&page).Error; err != nil {
		return "", fmt.Errorf("初始化低代码页面 Schema 失败: %w", err)
	}

	return schemaJSON, nil
}

// buildQuickPublishVersionCode 负责在一键发布时生成并校验版本号。
func buildQuickPublishVersionCode(
	tx *gorm.DB,
	projectID uint,
	currentVersion string,
	rawVersion string,
) (string, error) {
	versionCode := strings.TrimSpace(rawVersion)
	if versionCode == "" {
		if nextVersionCode, ok := nextProjectVersionCode(currentVersion); ok {
			versionCode = nextVersionCode
		} else {
			var count int64
			if err := tx.Model(&model.AppProjectVersion{}).
				Where("project_id = ?", projectID).
				Count(&count).Error; err != nil {
				return "", fmt.Errorf("统计项目版本数量失败: %w", err)
			}

			versionCode = fmt.Sprintf("v1.0.%d", count+1)
		}
	}

	var existing model.AppProjectVersion
	if err := tx.
		Where("project_id = ? AND version_code = ?", projectID, versionCode).
		First(&existing).Error; err == nil {
		return "", fmt.Errorf("版本号已存在，请更换后重试")
	} else if err != nil && err != gorm.ErrRecordNotFound {
		return "", fmt.Errorf("检查版本号是否重复失败: %w", err)
	}

	return versionCode, nil
}

// normalizePublicBaseURL 负责把公开访问基础地址收口成无尾斜杠格式。
func normalizePublicBaseURL(value string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(value), "/")
	if trimmed == "" {
		return "http://localhost:8080"
	}

	return trimmed
}

// transformPublicH5Schema 负责把仅编辑器内注册的智能家居渲染器转换为公开 H5 可渲染结构。
func transformPublicH5Schema(schemaJSON string) (string, error) {
	var schema any
	if err := json.Unmarshal([]byte(schemaJSON), &schema); err != nil {
		return "", fmt.Errorf("解析发布页面 Schema 失败: %w", err)
	}

	transformed := transformPublicH5Node(schema)
	content, err := json.Marshal(transformed)
	if err != nil {
		return "", fmt.Errorf("序列化发布页面 Schema 失败: %w", err)
	}

	return string(content), nil
}

func transformPublicH5Node(value any) any {
	switch node := value.(type) {
	case []any:
		for index, item := range node {
			node[index] = transformPublicH5Node(item)
		}
		return node
	case map[string]any:
		for key, item := range node {
			node[key] = transformPublicH5Node(item)
		}

		rawType, _ := node["type"].(string)
		if !strings.HasPrefix(rawType, "smart-") {
			return node
		}
		if strings.HasPrefix(rawType, "smart-dashboard-") {
			return transformPublicH5DashboardNode(rawType, node)
		}

		title := stringifySchemaField(node["title"], "智能家居组件")
		status := stringifySchemaField(node["status"], "待同步")
		roomName := stringifySchemaField(node["roomName"], "全屋")
		apiBinding := stringifySchemaField(node["apiBinding"], "")
		return map[string]any{
			"type":      "container",
			"className": "smart-dashboard-card smart-dashboard-card--legacy",
			"body": []any{
				map[string]any{
					"type": "tpl",
					"tpl":  buildPublicH5SmartComponentText(rawType, title, status, roomName, node, apiBinding),
				},
			},
		}
	default:
		return value
	}
}

// transformPublicH5DashboardNode 负责把 Dashboard 自定义物料转换为公开 H5 可直接渲染的原生模板。
func transformPublicH5DashboardNode(componentType string, node map[string]any) map[string]any {
	return map[string]any{
		"type": "tpl",
		"tpl":  buildPublicH5DashboardComponentText(componentType, node),
	}
}

func stringifySchemaField(value any, fallback string) string {
	if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
		return strings.TrimSpace(text)
	}
	if value == nil {
		return fallback
	}

	return strings.TrimSpace(fmt.Sprint(value))
}

func schemaListItems(value any) []string {
	switch items := value.(type) {
	case []string:
		result := make([]string, 0, len(items))
		for _, item := range items {
			if strings.TrimSpace(item) != "" {
				result = append(result, strings.TrimSpace(item))
			}
		}
		return result
	case []any:
		result := make([]string, 0, len(items))
		for _, item := range items {
			text := stringifySchemaListItem(item)
			if text != "" {
				result = append(result, text)
			}
		}
		return result
	default:
		return nil
	}
}

func stringifySchemaListItem(value any) string {
	switch item := value.(type) {
	case string:
		return strings.TrimSpace(item)
	case map[string]any:
		fields := []string{"label", "value", "status", "title", "detail", "name"}
		parts := make([]string, 0, len(fields))
		for _, field := range fields {
			if text := stringifySchemaField(item[field], ""); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "|")
	default:
		return strings.TrimSpace(fmt.Sprint(value))
	}
}

func splitSchemaTuple(value string, length int) []string {
	parts := strings.Split(value, "|")
	result := make([]string, length)
	for index := 0; index < length; index++ {
		if index < len(parts) {
			result[index] = strings.TrimSpace(parts[index])
		}
	}
	return result
}

func buildPublicH5DashboardComponentText(componentType string, node map[string]any) string {
	switch componentType {
	case "smart-dashboard-hero":
		return buildPublicH5DashboardHero(node)
	case "smart-dashboard-metric-card":
		return buildPublicH5DashboardMetric(node)
	case "smart-dashboard-trend-panel":
		return buildPublicH5DashboardTrend(node)
	case "smart-dashboard-room-panel":
		return buildPublicH5DashboardRooms(node)
	case "smart-dashboard-alert-panel":
		return buildPublicH5DashboardAlerts(node)
	case "smart-dashboard-scene-panel":
		return buildPublicH5DashboardScenes(node)
	default:
		return buildPublicH5SmartComponentText(componentType, "智能家居 Dashboard 组件", "待同步", "全屋", node, "")
	}
}

func dashboardSpanClass(node map[string]any, fallback int) string {
	span := fallback
	if rawSpan, ok := node["desktopSpan"]; ok {
		if parsedSpan, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(rawSpan))); err == nil {
			switch parsedSpan {
			case 3, 4, 5, 6, 7, 8, 9, 12:
				span = parsedSpan
			}
		}
	}

	return fmt.Sprintf(" smart-dashboard-span-%d", span)
}

func buildPublicH5DashboardHero(node map[string]any) string {
	title := stringifySchemaField(node["title"], "全屋运行概览")
	subtitle := stringifySchemaField(node["subtitle"], "设备、环境、能耗与安防状态统一监测")
	status := stringifySchemaField(node["status"], "运行稳定")
	syncText := stringifySchemaField(node["syncText"], "最近同步 1 分钟前")
	return fmt.Sprintf(
		`<header class="smart-dashboard__hero"><div class="smart-dashboard__hero-main"><span class="smart-dashboard__eyebrow">智能家居数据概览</span><h1>%s</h1><p>%s</p></div><div class="smart-dashboard__hero-status"><span class="smart-dashboard__status-dot"></span><strong>%s</strong><small>%s</small></div></header>`,
		templateEscape(title),
		templateEscape(subtitle),
		templateEscape(status),
		templateEscape(syncText),
	)
}

func buildPublicH5DashboardMetric(node map[string]any) string {
	label := stringifySchemaField(node["label"], stringifySchemaField(node["title"], "核心指标"))
	value := stringifySchemaField(node["value"], "--")
	unit := stringifySchemaField(node["unit"], "")
	trend := stringifySchemaField(node["trend"], stringifySchemaField(node["status"], ""))
	level := stringifySchemaField(node["level"], "normal")
	trendClass := ""
	if level == "success" {
		trendClass = " smart-dashboard-positive"
	} else if level == "warning" || level == "danger" {
		trendClass = " smart-dashboard-warning"
	}

	return fmt.Sprintf(
		`<article class="smart-dashboard-card smart-dashboard-card--metric%s"><span class="smart-dashboard-card__label">%s</span><div class="smart-dashboard-card__value">%s<span>%s</span></div><p class="smart-dashboard-card__desc%s">%s</p></article>`,
		dashboardSpanClass(node, 3),
		templateEscape(label),
		templateEscape(value),
		templateEscape(unit),
		trendClass,
		templateEscape(trend),
	)
}

func buildPublicH5DashboardPanelHeader(node map[string]any, fallbackSubtitle string, fallbackTitle string) string {
	subtitle := stringifySchemaField(node["subtitle"], fallbackSubtitle)
	title := stringifySchemaField(node["title"], fallbackTitle)
	apiBinding := stringifySchemaField(node["apiBinding"], "")
	chip := ""
	if apiBinding != "" {
		chip = fmt.Sprintf(`<span class="smart-dashboard-chip">只读接口 %s</span>`, templateEscape(apiBinding))
	}

	return fmt.Sprintf(
		`<div class="smart-dashboard-panel__header"><div><span class="smart-dashboard__eyebrow">%s</span><h2>%s</h2></div>%s</div>`,
		templateEscape(subtitle),
		templateEscape(title),
		chip,
	)
}

func buildPublicH5DashboardTrend(node map[string]any) string {
	rows := make([]string, 0)
	if values, ok := node["values"].([]any); ok {
		for index, rawValue := range values {
			record, _ := rawValue.(map[string]any)
			label := stringifySchemaField(record["label"], fmt.Sprintf("%02d:00", 8+index*2))
			value := stringifySchemaField(record["value"], "--")
			width := stringifySchemaField(record["width"], fmt.Sprintf("%d", 58+index*10))
			rows = append(rows, fmt.Sprintf(
				`<div class="smart-dashboard-trend__row"><span>%s</span><b style="width: %s%%"></b><em>%s</em></div>`,
				templateEscape(label),
				templateEscape(width),
				templateEscape(value),
			))
		}
	}

	miniItems := make([]string, 0)
	for _, item := range schemaListItems(node["items"]) {
		parts := splitSchemaTuple(item, 3)
		miniItems = append(miniItems, fmt.Sprintf(
			`<div><span>%s</span><strong>%s</strong><small>%s</small></div>`,
			templateEscape(parts[0]),
			templateEscape(parts[1]),
			templateEscape(parts[2]),
		))
	}

	return fmt.Sprintf(
		`<article class="smart-dashboard-panel smart-dashboard-panel--trend%s">%s<div class="smart-dashboard-trend">%s</div><div class="smart-dashboard-mini-grid">%s</div></article>`,
		dashboardSpanClass(node, 7),
		buildPublicH5DashboardPanelHeader(node, "环境趋势", "室内环境与能耗走势"),
		strings.Join(rows, ""),
		strings.Join(miniItems, ""),
	)
}

func buildPublicH5DashboardRooms(node map[string]any) string {
	rows := make([]string, 0)
	for _, item := range schemaListItems(node["items"]) {
		parts := splitSchemaTuple(item, 3)
		rows = append(rows, fmt.Sprintf(
			`<div class="smart-dashboard-room"><strong>%s</strong><span>%s</span><em>%s</em></div>`,
			templateEscape(parts[0]),
			templateEscape(parts[1]),
			templateEscape(parts[2]),
		))
	}

	return fmt.Sprintf(
		`<article class="smart-dashboard-panel smart-dashboard-panel--rooms%s">%s<div class="smart-dashboard-room-list">%s</div></article>`,
		dashboardSpanClass(node, 5),
		buildPublicH5DashboardPanelHeader(node, "房间状态", "重点空间运行状态"),
		strings.Join(rows, ""),
	)
}

func buildPublicH5DashboardAlerts(node map[string]any) string {
	rows := make([]string, 0)
	for _, item := range schemaListItems(node["items"]) {
		parts := splitSchemaTuple(item, 3)
		dotClass := ""
		if parts[0] == "高" {
			dotClass = " smart-dashboard-alert-dot--high"
		} else if parts[0] == "低" {
			dotClass = " smart-dashboard-alert-dot--muted"
		}
		rows = append(rows, fmt.Sprintf(
			`<div><span class="smart-dashboard-alert-dot%s"></span><strong>%s</strong><em>%s</em></div>`,
			dotClass,
			templateEscape(parts[1]),
			templateEscape(parts[2]),
		))
	}

	return fmt.Sprintf(
		`<article class="smart-dashboard-panel%s">%s<div class="smart-dashboard-alert-list">%s</div></article>`,
		dashboardSpanClass(node, 6),
		buildPublicH5DashboardPanelHeader(node, "安防告警", "事件与风险"),
		strings.Join(rows, ""),
	)
}

func buildPublicH5DashboardScenes(node map[string]any) string {
	rows := make([]string, 0)
	for _, item := range schemaListItems(node["actions"]) {
		parts := splitSchemaTuple(item, 2)
		rows = append(rows, fmt.Sprintf(
			`<div><strong>%s</strong><span>%s</span></div>`,
			templateEscape(parts[0]),
			templateEscape(parts[1]),
		))
	}

	return fmt.Sprintf(
		`<article class="smart-dashboard-panel%s">%s<div class="smart-dashboard-scene-list">%s</div></article>`,
		dashboardSpanClass(node, 6),
		buildPublicH5DashboardPanelHeader(node, "场景联动", "自动化概览"),
		strings.Join(rows, ""),
	)
}

// buildPublicH5SmartComponentText 负责把编辑器专用智能家居组件转换为公开 H5 可识别的 Dashboard 模块内容。
func buildPublicH5SmartComponentText(
	componentType string,
	title string,
	status string,
	roomName string,
	node map[string]any,
	apiBinding string,
) string {
	parts := []string{
		`<div class="smart-dashboard-card__top">`,
		fmt.Sprintf(`<span class="smart-dashboard-chip">%s</span>`, templateEscape(roomName)),
		fmt.Sprintf(`<span class="smart-dashboard-card__status">%s</span>`, templateEscape(status)),
		`</div>`,
		fmt.Sprintf(`<h3 class="smart-dashboard-card__title">%s</h3>`, templateEscape(title)),
		fmt.Sprintf(`<p class="smart-dashboard-card__desc">组件类型：%s</p>`, templateEscape(componentType)),
	}
	if value, ok := node["value"]; ok {
		unit := stringifySchemaField(node["unit"], "")
		parts = append(parts, fmt.Sprintf(
			`<div class="smart-dashboard-card__value">%s<span>%s</span></div>`,
			templateEscape(fmt.Sprint(value)),
			templateEscape(unit),
		))
	}
	if apiBinding != "" {
		parts = append(parts, fmt.Sprintf(`<p class="smart-dashboard-card__binding">接口绑定：%s</p>`, templateEscape(apiBinding)))
	}

	return strings.Join(parts, "")
}

func templateEscape(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&#34;",
		"'", "&#39;",
	)
	return replacer.Replace(value)
}

// buildReleaseSummary 负责生成默认发布摘要。
func buildReleaseSummary(
	projectName string,
	publishTarget string,
	environment string,
	summary string,
) string {
	customSummary := strings.TrimSpace(summary)
	if customSummary != "" {
		return customSummary
	}

	targetLabel := "云端"
	if publishTarget == "local" {
		targetLabel = "本地"
	}

	return fmt.Sprintf("%s已发布到%s环境（%s），可直接用于验收演示。", projectName, targetLabel, environment)
}
