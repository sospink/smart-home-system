package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

// AppReleaseService 负责应用发布相关业务逻辑。
type AppReleaseService struct {
	db *gorm.DB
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
func NewAppReleaseService(db *gorm.DB) *AppReleaseService {
	return &AppReleaseService{db: db}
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
		domain, accessURL, shareURL := buildReleaseURLs(project, publishTarget, environment)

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
	return fmt.Sprintf("rel-%s-%d", strings.TrimSpace(projectCode), time.Now().Unix())
}

// buildReleaseURLs 负责根据发布目标生成独立访问地址与分享地址。
func buildReleaseURLs(
	project model.AppProject,
	publishTarget string,
	environment string,
) (string, string, string) {
	projectCode := strings.TrimSpace(project.ProjectCode)
	if projectCode == "" {
		projectCode = "untitled"
	}

	if publishTarget == "local" {
		accessURL := fmt.Sprintf("http://local-gateway.smart-home.local/apps/%s", projectCode)
		shareURL := fmt.Sprintf("%s?from=share", accessURL)
		return accessURL, accessURL, shareURL
	}

	domain := strings.TrimSpace(project.Domain)
	if domain == "" || strings.Contains(domain, "lighting-demo.local") {
		domain = fmt.Sprintf("https://%s.cloud.smart-home.local", projectCode)
	}

	accessURL := fmt.Sprintf("%s?env=%s", domain, strings.ReplaceAll(environment, " ", "-"))
	shareURL := fmt.Sprintf("%s&from=share", accessURL)
	return domain, accessURL, shareURL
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
