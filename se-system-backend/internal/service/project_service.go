package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ProjectService 负责应用项目管理相关业务逻辑。
type ProjectService struct {
	db    *gorm.DB
	redis *redis.Client
	amis  *AmisService
}

// NewProjectService 负责创建应用项目服务。
func NewProjectService(db *gorm.DB, redisClient *redis.Client, amisService *AmisService) *ProjectService {
	return &ProjectService{
		db:    db,
		redis: redisClient,
		amis:  amisService,
	}
}

// ProjectListQuery 描述应用项目列表的分页与筛选参数。
type ProjectListQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	Status     string
	TargetType string
	TenantCode string
}

// ProjectListItem 描述应用项目管理页列表项。
type ProjectListItem struct {
	ID              uint    `json:"id"`
	TenantCode      string  `json:"tenant_code"`
	Name            string  `json:"name"`
	ProjectCode     string  `json:"project_code"`
	TargetType      string  `json:"target_type"`
	Status          string  `json:"status"`
	TemplateName    string  `json:"template_name"`
	ModuleCount     int     `json:"module_count"`
	ComponentCount  int     `json:"component_count"`
	OwnerName       string  `json:"owner_name"`
	Description     string  `json:"description"`
	EntryPath       string  `json:"entry_path"`
	Domain          string  `json:"domain"`
	LatestVersion   string  `json:"latest_version"`
	LastPublishedAt *string `json:"last_published_at"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

// ProjectListResult 描述应用项目分页列表结构。
type ProjectListResult struct {
	Items    []ProjectListItem `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// ProjectInput 描述创建与保存应用项目时的输入参数。
type ProjectInput struct {
	TenantCode     string `json:"tenant_code"`
	Name           string `json:"name"`
	ProjectCode    string `json:"project_code"`
	TargetType     string `json:"target_type"`
	Status         string `json:"status"`
	TemplateName   string `json:"template_name"`
	ModuleCount    int    `json:"module_count"`
	ComponentCount int    `json:"component_count"`
	OwnerName      string `json:"owner_name"`
	Description    string `json:"description"`
	EntryPath      string `json:"entry_path"`
	Domain         string `json:"domain"`
	LatestVersion  string `json:"latest_version"`
}

// ProjectImportInput 描述导入应用项目及其低代码页面时的完整输入结构。
type ProjectImportInput struct {
	ProjectInput
	LowCodePage *AmisProjectImportPayload `json:"low_code_page"`
}

// ProjectImportResult 描述应用项目导入后的结果摘要。
type ProjectImportResult struct {
	Imported int               `json:"imported"`
	Items    []ProjectListItem `json:"items"`
}

// ProjectExportPayload 描述导出到文件中的应用项目结构。
type ProjectExportPayload struct {
	ExportedAt  string                    `json:"exported_at"`
	Project     ProjectListItem           `json:"project"`
	LowCodePage *AmisProjectExportPayload `json:"low_code_page,omitempty"`
}

// ListProjects 负责按条件返回应用项目分页结果。
func (s *ProjectService) ListProjects(
	ctx context.Context,
	query ProjectListQuery,
) (*ProjectListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveScopedTenantCode(ctx, s.db, s.redis, query.TenantCode)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.AppProject{}).
		Where("tenant_code = ?", tenantCode)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"name LIKE ? OR project_code LIKE ? OR template_name LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	status := normalizeProjectStatus(query.Status)
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	targetType := normalizeProjectTargetTypeFilter(query.TargetType)
	if targetType != "" {
		dbQuery = dbQuery.Where("target_type = ?", targetType)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计应用项目总数失败: %w", err)
	}

	var projects []model.AppProject
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&projects).Error; err != nil {
		return nil, fmt.Errorf("查询应用项目列表失败: %w", err)
	}

	result := make([]ProjectListItem, 0, len(projects))
	for _, project := range projects {
		result = append(result, toProjectListItem(project))
	}

	return &ProjectListResult{
		Items:    result,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateProject 负责创建新的应用项目。
func (s *ProjectService) CreateProject(
	ctx context.Context,
	input ProjectInput,
) (*ProjectListItem, error) {
	project, err := s.buildProjectModel(ctx, input)
	if err != nil {
		return nil, err
	}
	if s.amis != nil {
		// 新项目统计必须来自实际默认低代码 Schema，禁止沿用前端向导中的展示估值。
		defaultSchemaJSON := s.amis.GetDefaultSchemaJSON(project)
		project.ComponentCount = countAmisComponents(defaultSchemaJSON)
		project.ModuleCount = countAmisModules(defaultSchemaJSON)
	}
	if err := s.ensureProjectCodeUnique(ctx, project.TenantCode, project.ProjectCode, 0); err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Create(project).Error; err != nil {
		return nil, fmt.Errorf("创建应用项目失败: %w", err)
	}

	result := toProjectListItem(*project)
	return &result, nil
}

// UpdateProject 负责保存指定应用项目的最新配置。
func (s *ProjectService) UpdateProject(
	ctx context.Context,
	projectID uint,
	input ProjectInput,
) (*ProjectListItem, error) {
	var project model.AppProject
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, currentTenantCode).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标应用项目")
		}

		return nil, fmt.Errorf("查询应用项目失败: %w", err)
	}

	nextProject, err := s.buildProjectModel(ctx, input)
	if err != nil {
		return nil, err
	}
	if err := s.ensureProjectCodeUnique(ctx, currentTenantCode, nextProject.ProjectCode, project.ID); err != nil {
		return nil, err
	}
	project.TenantCode = nextProject.TenantCode
	project.Name = nextProject.Name
	project.ProjectCode = nextProject.ProjectCode
	project.TargetType = nextProject.TargetType
	project.TemplateName = nextProject.TemplateName
	project.OwnerName = nextProject.OwnerName
	project.Description = nextProject.Description
	project.EntryPath = nextProject.EntryPath
	// 状态、组件统计、版本和发布信息只允许由低代码、版本与发布服务回写。

	if err := s.db.WithContext(ctx).Save(&project).Error; err != nil {
		return nil, fmt.Errorf("保存应用项目失败: %w", err)
	}

	result := toProjectListItem(project)
	return &result, nil
}

// DeleteProject 负责删除指定应用项目。
func (s *ProjectService) DeleteProject(ctx context.Context, projectID uint) error {
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return err
	}

	var project model.AppProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, currentTenantCode).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return newAccessError("当前工作空间下未找到目标应用项目")
		}

		return fmt.Errorf("查询应用项目失败: %w", err)
	}

	// 删除项目前先清理关联的低代码页面，避免残留孤儿记录。
	if s.amis != nil {
		if err := s.amis.DeleteProjectPageByProjectID(ctx, project.ID); err != nil {
			return err
		}
	}

	if err := s.db.WithContext(ctx).
		Delete(&project).Error; err != nil {
		return fmt.Errorf("删除应用项目失败: %w", err)
	}

	return nil
}

// ImportProjects 负责批量导入应用项目配置。
func (s *ProjectService) ImportProjects(
	ctx context.Context,
	inputs []ProjectInput,
) (*ProjectImportResult, error) {
	imported := make([]ProjectListItem, 0, len(inputs))
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		transactionService := s.withTransaction(tx)
		for _, input := range inputs {
			project, err := transactionService.CreateProject(ctx, input)
			if err != nil {
				return err
			}

			imported = append(imported, *project)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &ProjectImportResult{
		Imported: len(imported),
		Items:    imported,
	}, nil
}

// ImportProjectBundles 负责批量导入包含低代码页面的完整项目。
func (s *ProjectService) ImportProjectBundles(
	ctx context.Context,
	inputs []ProjectImportInput,
) (*ProjectImportResult, error) {
	imported := make([]ProjectListItem, 0, len(inputs))
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		transactionService := s.withTransaction(tx)
		for _, input := range inputs {
			project, err := transactionService.CreateProject(ctx, input.ProjectInput)
			if err != nil {
				return err
			}

			// 项目与低代码页面必须在同一事务内恢复，避免批量导入中途失败后残留半成品。
			if transactionService.amis != nil {
				if err := transactionService.amis.RestoreProjectPage(ctx, project.ID, input.LowCodePage, project.OwnerName); err != nil {
					return err
				}
			}

			imported = append(imported, *project)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &ProjectImportResult{
		Imported: len(imported),
		Items:    imported,
	}, nil
}

// withTransaction 负责把项目与 Amis 服务切换到同一个数据库事务句柄。
func (s *ProjectService) withTransaction(tx *gorm.DB) *ProjectService {
	transactionService := *s
	transactionService.db = tx
	if s.amis != nil {
		amisService := *s.amis
		amisService.db = tx
		transactionService.amis = &amisService
	}

	return &transactionService
}

// ensureProjectCodeUnique 负责校验项目编码只在当前工作空间内唯一，并返回可读中文错误。
func (s *ProjectService) ensureProjectCodeUnique(
	ctx context.Context,
	tenantCode string,
	projectCode string,
	currentProjectID uint,
) error {
	query := s.db.WithContext(ctx).
		Model(&model.AppProject{}).
		Where("tenant_code = ? AND project_code = ?", tenantCode, projectCode)
	if currentProjectID > 0 {
		query = query.Where("id <> ?", currentProjectID)
	}

	var duplicateCount int64
	if err := query.Count(&duplicateCount).Error; err != nil {
		return fmt.Errorf("检查应用项目编码是否重复失败: %w", err)
	}
	if duplicateCount > 0 {
		return fmt.Errorf("当前工作空间已存在编码为 %s 的应用项目", projectCode)
	}

	return nil
}

// ExportProject 负责导出指定应用项目的 JSON 结构。
func (s *ProjectService) ExportProject(ctx context.Context, projectID uint) ([]byte, string, error) {
	var project model.AppProject
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, "", err
	}
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, currentTenantCode).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, "", newAccessError("当前工作空间下未找到目标应用项目")
		}

		return nil, "", fmt.Errorf("查询应用项目失败: %w", err)
	}

	exportPayload := ProjectExportPayload{
		ExportedAt: time.Now().Format(time.RFC3339),
		Project:    toProjectListItem(project),
	}
	if s.amis != nil {
		lowCodePage, err := s.amis.BuildProjectExportPayload(ctx, uint(projectID), currentTenantCode)
		if err != nil {
			return nil, "", err
		}
		exportPayload.LowCodePage = lowCodePage
	}

	content, err := json.MarshalIndent(exportPayload, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("导出应用项目失败: %w", err)
	}

	fileName := fmt.Sprintf("%s.json", project.ProjectCode)
	return content, fileName, nil
}

// buildProjectModel 负责把输入参数整理为数据库模型，并自动绑定当前工作空间。
func (s *ProjectService) buildProjectModel(ctx context.Context, input ProjectInput) (*model.AppProject, error) {
	tenantCode, err := resolveScopedTenantCode(ctx, s.db, s.redis, input.TenantCode)
	if err != nil {
		return nil, err
	}

	targetType := normalizeProjectTargetType(input.TargetType)
	projectCode := strings.TrimSpace(input.ProjectCode)
	if projectCode == "" {
		projectCode = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(input.Name), " ", "-"))
	}

	// 新建和导入项目始终从草稿态开始；版本、域名和统计由真实业务链路生成。
	return &model.AppProject{
		TenantCode:      tenantCode,
		Name:            strings.TrimSpace(input.Name),
		ProjectCode:     projectCode,
		TargetType:      targetType,
		Status:          "draft",
		TemplateName:    strings.TrimSpace(input.TemplateName),
		ModuleCount:     0,
		ComponentCount:  0,
		OwnerName:       normalizeProjectOwner(input.OwnerName),
		Description:     strings.TrimSpace(input.Description),
		EntryPath:       normalizeProjectEntryPath(input.EntryPath, projectCode),
		Domain:          "",
		LatestVersion:   "v1.0.0",
		LastPublishedAt: nil,
	}, nil
}

// toProjectListItem 负责把数据库模型转换为前端列表结构。
func toProjectListItem(project model.AppProject) ProjectListItem {
	var lastPublishedAt *string
	if project.LastPublishedAt != nil {
		formatted := project.LastPublishedAt.Format(time.RFC3339)
		lastPublishedAt = &formatted
	}

	return ProjectListItem{
		ID:              project.ID,
		TenantCode:      project.TenantCode,
		Name:            project.Name,
		ProjectCode:     project.ProjectCode,
		TargetType:      project.TargetType,
		Status:          project.Status,
		TemplateName:    project.TemplateName,
		ModuleCount:     project.ModuleCount,
		ComponentCount:  project.ComponentCount,
		OwnerName:       project.OwnerName,
		Description:     project.Description,
		EntryPath:       project.EntryPath,
		Domain:          project.Domain,
		LatestVersion:   project.LatestVersion,
		LastPublishedAt: lastPublishedAt,
		CreatedAt:       project.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       project.UpdatedAt.Format(time.RFC3339),
	}
}

// normalizeProjectTargetType 负责统一项目目标类型。
func normalizeProjectTargetType(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "H5":
		return "H5"
	case "WEB":
		return "Web"
	default:
		return "Web"
	}
}

// normalizeProjectTargetTypeFilter 负责整理项目列表筛选值，空值表示同时查询 Web 与 H5 项目。
func normalizeProjectTargetTypeFilter(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return normalizeProjectTargetType(value)
}

// normalizeProjectStatus 负责统一项目状态字段。
func normalizeProjectStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "published":
		return "published"
	case "archived":
		return "archived"
	case "draft":
		return "draft"
	case "":
		return ""
	default:
		return "draft"
	}
}

// normalizeProjectOwner 负责为项目补齐默认负责人名称。
func normalizeProjectOwner(value string) string {
	owner := strings.TrimSpace(value)
	if owner == "" {
		return "系统管理员"
	}

	return owner
}

// normalizeProjectEntryPath 负责为项目生成默认入口路径。
func normalizeProjectEntryPath(value string, projectCode string) string {
	entryPath := strings.TrimSpace(value)
	if entryPath != "" {
		return entryPath
	}

	if projectCode == "" {
		return "/apps/untitled"
	}

	return "/apps/" + projectCode
}
