package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// AppPackageService 负责应用打包相关业务逻辑。
type AppPackageService struct {
	db    *gorm.DB
	redis *redis.Client
}

// AppPackageListQuery 描述应用打包记录查询参数。
type AppPackageListQuery struct {
	Page      int
	PageSize  int
	ProjectID uint
	Status    string
	Keyword   string
}

// AppPackageInput 描述创建打包任务时的输入参数。
type AppPackageInput struct {
	ProjectID  uint   `json:"project_id"`
	VersionID  *uint  `json:"version_id"`
	TargetType string `json:"target_type"`
	CreatedBy  string `json:"created_by"`
	Summary    string `json:"summary"`
}

// AppPackageItem 描述打包页表格需要展示的记录项。
type AppPackageItem struct {
	ID            uint    `json:"id"`
	TenantCode    string  `json:"tenant_code"`
	ProjectID     uint    `json:"project_id"`
	ProjectName   string  `json:"project_name"`
	PackageCode   string  `json:"package_code"`
	PackageName   string  `json:"package_name"`
	SourceVersion string  `json:"source_version"`
	TargetType    string  `json:"target_type"`
	Status        string  `json:"status"`
	ArtifactName  string  `json:"artifact_name"`
	ArtifactURL   string  `json:"artifact_url"`
	PreviewURL    string  `json:"preview_url"`
	QRContent     string  `json:"qr_content"`
	TriggerType   string  `json:"trigger_type"`
	DownloadCount int     `json:"download_count"`
	CreatedBy     string  `json:"created_by"`
	Summary       string  `json:"summary"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	VersionID     *uint   `json:"version_id"`
	VersionName   *string `json:"version_name,omitempty"`
}

// AppPackageListResult 描述打包记录分页结构。
type AppPackageListResult struct {
	Items    []AppPackageItem `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

type packageManifest struct {
	PackageCode   string                 `json:"package_code"`
	PackageName   string                 `json:"package_name"`
	ProjectName   string                 `json:"project_name"`
	ProjectCode   string                 `json:"project_code"`
	SourceVersion string                 `json:"source_version"`
	TargetType    string                 `json:"target_type"`
	PreviewURL    string                 `json:"preview_url"`
	CreatedAt     string                 `json:"created_at"`
	Snapshot      ProjectVersionSnapshot `json:"snapshot"`
}

// NewAppPackageService 负责创建应用打包服务。
func NewAppPackageService(db *gorm.DB, redisClient *redis.Client) *AppPackageService {
	return &AppPackageService{db: db, redis: redisClient}
}

// ListPackages 负责返回应用打包记录分页结果。
func (s *AppPackageService) ListPackages(
	ctx context.Context,
	query AppPackageListQuery,
) (*AppPackageListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	if query.ProjectID > 0 {
		if err := ensureProjectInTenant(ctx, s.db, tenantCode, query.ProjectID); err != nil {
			return nil, err
		}
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.AppPackage{}).
		Preload("Project").
		Preload("Version").
		Where("tenant_code = ?", tenantCode)

	if query.ProjectID > 0 {
		dbQuery = dbQuery.Where("project_id = ?", query.ProjectID)
	}

	status := normalizePackageStatus(query.Status)
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"package_name LIKE ? OR package_code LIKE ? OR source_version LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计打包记录数量失败: %w", err)
	}

	var packages []model.AppPackage
	if err := dbQuery.
		Order("created_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&packages).Error; err != nil {
		return nil, fmt.Errorf("查询打包记录失败: %w", err)
	}

	items := make([]AppPackageItem, 0, len(packages))
	for _, appPackage := range packages {
		items = append(items, toAppPackageItem(appPackage))
	}

	return &AppPackageListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreatePackage 负责创建新的应用打包记录。
func (s *AppPackageService) CreatePackage(
	ctx context.Context,
	input AppPackageInput,
) (*AppPackageItem, error) {
	if input.ProjectID == 0 {
		return nil, fmt.Errorf("应用项目编号不能为空")
	}

	var createdPackage model.AppPackage
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}
	createdBy, err := resolveAppOperatorName(ctx, s.db, tenantCode, input.CreatedBy)
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var project model.AppProject
		if err := tx.Where("id = ? AND tenant_code = ?", input.ProjectID, tenantCode).First(&project).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return newAccessError("当前工作空间下未找到目标应用项目")
			}

			return fmt.Errorf("查询应用项目失败: %w", err)
		}

		sourceVersion := strings.TrimSpace(project.LatestVersion)
		var version model.AppProjectVersion
		if input.VersionID != nil && *input.VersionID > 0 {
			if err := tx.
				Where("id = ? AND tenant_code = ? AND project_id = ?", *input.VersionID, tenantCode, input.ProjectID).
				First(&version).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return fmt.Errorf("所选应用版本不存在")
				}

				return fmt.Errorf("查询应用版本失败: %w", err)
			}

			sourceVersion = version.VersionCode
		} else if err := tx.
			Where("tenant_code = ? AND project_id = ? AND version_code = ?", tenantCode, input.ProjectID, sourceVersion).
			First(&version).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("当前项目缺少可打包的版本快照，请先创建应用版本")
			}

			return fmt.Errorf("查询当前应用版本失败: %w", err)
		}

		if err := ensureVersionSnapshotHasSchema(version); err != nil {
			return err
		}

		targetType := normalizePackageTargetType(input.TargetType)
		packageCode := buildPackageCode(project.ProjectCode)
		packageName := fmt.Sprintf("%s-%s-%s", project.ProjectCode, sourceVersion, strings.ToLower(targetType))
		artifactName := packageName + ".zip"
		artifactURL := fmt.Sprintf("/api/v1/packages/%s/download", packageCode)

		createdPackage = model.AppPackage{
			TenantCode:    tenantCode,
			ProjectID:     project.ID,
			VersionID:     &version.ID,
			PackageCode:   packageCode,
			PackageName:   packageName,
			SourceVersion: sourceVersion,
			TargetType:    targetType,
			Status:        "success",
			ArtifactName:  artifactName,
			ArtifactURL:   artifactURL,
			PreviewURL:    "",
			QRContent:     "",
			TriggerType:   "manual",
			CreatedBy:     createdBy,
			Summary:       buildPackageSummary(project.Name, targetType, sourceVersion, input.Summary, &version.VersionName),
		}

		if err := tx.Create(&createdPackage).Error; err != nil {
			return fmt.Errorf("创建打包记录失败: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).
		Preload("Project").
		Preload("Version").
		Where("id = ? AND tenant_code = ?", createdPackage.ID, tenantCode).
		First(&createdPackage).Error; err != nil {
		return nil, fmt.Errorf("查询最新打包记录失败: %w", err)
	}

	item := toAppPackageItem(createdPackage)
	return &item, nil
}

// DownloadPackage 负责生成并返回指定打包记录的压缩包内容。
func (s *AppPackageService) DownloadPackage(
	ctx context.Context,
	packageCode string,
) ([]byte, string, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, "", err
	}

	var appPackage model.AppPackage
	if err := s.db.WithContext(ctx).
		Preload("Project").
		Preload("Version").
		Where("tenant_code = ? AND package_code = ?", tenantCode, strings.TrimSpace(packageCode)).
		First(&appPackage).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, "", fmt.Errorf("打包记录不存在")
		}

		return nil, "", fmt.Errorf("查询打包记录失败: %w", err)
	}
	if appPackage.Status != "success" {
		return nil, "", fmt.Errorf("当前打包记录尚未成功，不能下载产物")
	}

	manifest, err := s.buildPackageManifest(appPackage)
	if err != nil {
		return nil, "", err
	}

	content, err := buildPackageZip(manifest)
	if err != nil {
		return nil, "", err
	}

	if err := s.db.WithContext(ctx).
		Model(&model.AppPackage{}).
		Where("id = ? AND tenant_code = ?", appPackage.ID, tenantCode).
		UpdateColumn("download_count", gorm.Expr("download_count + ?", 1)).
		Error; err != nil {
		return nil, "", fmt.Errorf("更新下载次数失败: %w", err)
	}

	return content, appPackage.ArtifactName, nil
}

// buildPackageManifest 负责整理压缩包中的清单数据。
func (s *AppPackageService) buildPackageManifest(
	appPackage model.AppPackage,
) (*packageManifest, error) {
	projectSnapshot := ProjectVersionSnapshot{
		Name:           appPackage.Project.Name,
		ProjectCode:    appPackage.Project.ProjectCode,
		TargetType:     appPackage.Project.TargetType,
		Status:         appPackage.Project.Status,
		TemplateName:   appPackage.Project.TemplateName,
		ModuleCount:    appPackage.Project.ModuleCount,
		ComponentCount: appPackage.Project.ComponentCount,
		OwnerName:      appPackage.Project.OwnerName,
		Description:    appPackage.Project.Description,
		EntryPath:      appPackage.Project.EntryPath,
		Domain:         appPackage.Project.Domain,
		LatestVersion:  appPackage.Project.LatestVersion,
	}

	if appPackage.Version != nil {
		snapshot, err := parseProjectVersionSnapshot(appPackage.Version.Snapshot)
		if err != nil {
			return nil, err
		}

		projectSnapshot = snapshot
	}

	return &packageManifest{
		PackageCode:   appPackage.PackageCode,
		PackageName:   appPackage.PackageName,
		ProjectName:   appPackage.Project.Name,
		ProjectCode:   appPackage.Project.ProjectCode,
		SourceVersion: appPackage.SourceVersion,
		TargetType:    appPackage.TargetType,
		PreviewURL:    appPackage.PreviewURL,
		CreatedAt:     appPackage.CreatedAt.Format(time.RFC3339),
		Snapshot:      projectSnapshot,
	}, nil
}

// buildPackageZip 负责把打包清单转换为可下载的压缩包。
func buildPackageZip(manifest *packageManifest) ([]byte, error) {
	buffer := bytes.NewBuffer(nil)
	zipWriter := zip.NewWriter(buffer)

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化打包清单失败: %w", err)
	}

	if err := writePackageFile(zipWriter, "manifest.json", manifestBytes); err != nil {
		return nil, err
	}

	projectBytes, err := json.MarshalIndent(manifest.Snapshot, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化项目快照失败: %w", err)
	}

	if err := writePackageFile(zipWriter, "project-snapshot.json", projectBytes); err != nil {
		return nil, err
	}

	readmeContent := fmt.Sprintf(
		"项目名称：%s\n来源版本：%s\n目标类型：%s\n预览地址：%s\n",
		manifest.ProjectName,
		manifest.SourceVersion,
		manifest.TargetType,
		manifest.PreviewURL,
	)
	if err := writePackageFile(zipWriter, "README.txt", []byte(readmeContent)); err != nil {
		return nil, err
	}

	if err := zipWriter.Close(); err != nil {
		return nil, fmt.Errorf("关闭压缩包写入器失败: %w", err)
	}

	return buffer.Bytes(), nil
}

// writePackageFile 负责往压缩包中写入单个文件。
func writePackageFile(zipWriter *zip.Writer, fileName string, content []byte) error {
	writer, err := zipWriter.Create(fileName)
	if err != nil {
		return fmt.Errorf("创建压缩包文件失败: %w", err)
	}

	if _, err := writer.Write(content); err != nil {
		return fmt.Errorf("写入压缩包文件失败: %w", err)
	}

	return nil
}

// toAppPackageItem 负责把打包记录模型转换为前端可消费结构。
func toAppPackageItem(appPackage model.AppPackage) AppPackageItem {
	item := AppPackageItem{
		ID:            appPackage.ID,
		TenantCode:    appPackage.TenantCode,
		ProjectID:     appPackage.ProjectID,
		ProjectName:   appPackage.Project.Name,
		PackageCode:   appPackage.PackageCode,
		PackageName:   appPackage.PackageName,
		SourceVersion: appPackage.SourceVersion,
		TargetType:    appPackage.TargetType,
		Status:        appPackage.Status,
		ArtifactName:  appPackage.ArtifactName,
		ArtifactURL:   appPackage.ArtifactURL,
		PreviewURL:    appPackage.PreviewURL,
		QRContent:     appPackage.QRContent,
		TriggerType:   appPackage.TriggerType,
		DownloadCount: appPackage.DownloadCount,
		CreatedBy:     appPackage.CreatedBy,
		Summary:       appPackage.Summary,
		CreatedAt:     appPackage.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     appPackage.UpdatedAt.Format(time.RFC3339),
		VersionID:     appPackage.VersionID,
	}

	if appPackage.Version != nil {
		versionName := appPackage.Version.VersionName
		item.VersionName = &versionName
	}

	return item
}

// buildPackageCode 负责生成打包记录编号。
func buildPackageCode(projectCode string) string {
	trimmed := strings.TrimSpace(projectCode)
	if trimmed == "" {
		trimmed = "package"
	}

	return fmt.Sprintf("pkg-%s-%d", trimmed, time.Now().UnixNano())
}

// buildPackageSummary 负责整理打包结果摘要。
func buildPackageSummary(
	projectName string,
	targetType string,
	sourceVersion string,
	rawSummary string,
	versionName *string,
) string {
	customSummary := strings.TrimSpace(rawSummary)
	if customSummary != "" {
		return customSummary
	}

	if versionName != nil && strings.TrimSpace(*versionName) != "" {
		return fmt.Sprintf("%s 已按 %s 打包为 %s，可用于验收下载与二维码预览。", *versionName, sourceVersion, targetType)
	}

	return fmt.Sprintf("%s 已按版本 %s 打包为 %s，可用于验收下载与二维码预览。", projectName, sourceVersion, targetType)
}

// normalizePackageTargetType 负责统一打包目标类型字段。
func normalizePackageTargetType(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "WEB":
		return "Web"
	case "H5":
		return "H5"
	default:
		return "H5"
	}
}

// normalizePackageStatus 负责统一打包状态字段。
func normalizePackageStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "success":
		return "success"
	case "failed":
		return "failed"
	case "packing":
		return "packing"
	case "":
		return ""
	default:
		return "success"
	}
}
