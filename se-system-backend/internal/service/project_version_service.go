package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ProjectVersionService 负责应用版本控制相关业务逻辑。
type ProjectVersionService struct {
	db    *gorm.DB
	redis *redis.Client
}

// ProjectVersionListQuery 描述应用版本列表的查询参数。
type ProjectVersionListQuery struct {
	ProjectID   uint
	Page        int
	PageSize    int
	Keyword     string
	TriggerType string
}

// ProjectVersionInput 描述创建版本时的输入参数。
type ProjectVersionInput struct {
	VersionCode string `json:"version_code"`
	VersionName string `json:"version_name"`
	ChangeLog   string `json:"change_log"`
	CreatedBy   string `json:"created_by"`
}

// ProjectVersionSnapshot 描述版本快照中保存的项目结构。
type ProjectVersionSnapshot struct {
	Name            string                             `json:"name"`
	ProjectCode     string                             `json:"project_code"`
	TargetType      string                             `json:"target_type"`
	Status          string                             `json:"status"`
	TemplateName    string                             `json:"template_name"`
	ModuleCount     int                                `json:"module_count"`
	ComponentCount  int                                `json:"component_count"`
	OwnerName       string                             `json:"owner_name"`
	Description     string                             `json:"description"`
	EntryPath       string                             `json:"entry_path"`
	Domain          string                             `json:"domain"`
	LatestVersion   string                             `json:"latest_version"`
	LastPublishedAt string                             `json:"last_published_at,omitempty"`
	LowCodePage     *ProjectVersionLowCodePageSnapshot `json:"low_code_page,omitempty"`
}

// ProjectVersionLowCodePageSnapshot 描述版本快照中的低代码页面内容。
type ProjectVersionLowCodePageSnapshot struct {
	SchemaJSON string `json:"schema_json"`
}

// ProjectVersionItem 描述版本控制页需要展示的版本列表项。
type ProjectVersionItem struct {
	ID               uint                   `json:"id"`
	TenantCode       string                 `json:"tenant_code"`
	ProjectID        uint                   `json:"project_id"`
	ProjectName      string                 `json:"project_name"`
	VersionCode      string                 `json:"version_code"`
	VersionName      string                 `json:"version_name"`
	ChangeLog        string                 `json:"change_log"`
	TriggerType      string                 `json:"trigger_type"`
	CreatedBy        string                 `json:"created_by"`
	IsCurrent        bool                   `json:"is_current"`
	Snapshot         ProjectVersionSnapshot `json:"snapshot"`
	CreatedAt        string                 `json:"created_at"`
	UpdatedAt        string                 `json:"updated_at"`
	RestoredAt       *string                `json:"restored_at,omitempty"`
	CurrentVersion   string                 `json:"current_version"`
	ProjectEntryPath string                 `json:"project_entry_path"`
}

// ProjectVersionListResult 描述版本分页列表结构。
type ProjectVersionListResult struct {
	Items    []ProjectVersionItem `json:"items"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
}

// ProjectVersionDifference 描述两个版本之间的差异项。
type ProjectVersionDifference struct {
	Field      string `json:"field"`
	Label      string `json:"label"`
	LeftValue  string `json:"left_value"`
	RightValue string `json:"right_value"`
}

// ProjectVersionCompareResult 描述版本对比结果。
type ProjectVersionCompareResult struct {
	ProjectID    uint                       `json:"project_id"`
	ProjectName  string                     `json:"project_name"`
	LeftVersion  ProjectVersionItem         `json:"left_version"`
	RightVersion ProjectVersionItem         `json:"right_version"`
	Differences  []ProjectVersionDifference `json:"differences"`
}

// NewProjectVersionService 负责创建应用版本控制服务。
func NewProjectVersionService(db *gorm.DB, redisClient *redis.Client) *ProjectVersionService {
	return &ProjectVersionService{db: db, redis: redisClient}
}

// ListVersions 负责按项目返回版本历史分页结果。
func (s *ProjectVersionService) ListVersions(
	ctx context.Context,
	query ProjectVersionListQuery,
) (*ProjectVersionListResult, error) {
	if query.ProjectID == 0 {
		return nil, fmt.Errorf("项目编号不能为空")
	}

	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var project model.AppProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", query.ProjectID, tenantCode).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标应用项目")
		}

		return nil, fmt.Errorf("查询应用项目失败: %w", err)
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.AppProjectVersion{}).
		Where("tenant_code = ? AND project_id = ?", tenantCode, query.ProjectID)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"version_code LIKE ? OR version_name LIKE ? OR change_log LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	triggerType := normalizeVersionTriggerType(query.TriggerType)
	if triggerType != "" {
		dbQuery = dbQuery.Where("trigger_type = ?", triggerType)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计版本数量失败: %w", err)
	}

	var versions []model.AppProjectVersion
	if err := dbQuery.
		Order("created_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&versions).Error; err != nil {
		return nil, fmt.Errorf("查询版本列表失败: %w", err)
	}

	items := make([]ProjectVersionItem, 0, len(versions))
	for _, version := range versions {
		versionItem, err := toProjectVersionItem(version, project)
		if err != nil {
			return nil, err
		}

		items = append(items, versionItem)
	}

	return &ProjectVersionListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateVersion 负责基于当前项目状态创建新版本快照。
func (s *ProjectVersionService) CreateVersion(
	ctx context.Context,
	projectID uint,
	input ProjectVersionInput,
) (*ProjectVersionItem, error) {
	var createdVersion model.AppProjectVersion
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
		if err := tx.Where("id = ? AND tenant_code = ?", projectID, tenantCode).First(&project).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return newAccessError("当前工作空间下未找到目标应用项目")
			}

			return fmt.Errorf("查询应用项目失败: %w", err)
		}

		versionCode, err := s.buildVersionCode(tx, projectID, strings.TrimSpace(input.VersionCode))
		if err != nil {
			return err
		}

		versionName := strings.TrimSpace(input.VersionName)
		if versionName == "" {
			versionName = fmt.Sprintf("%s 版本快照", versionCode)
		}

		project.LatestVersion = versionCode
		if err := tx.Save(&project).Error; err != nil {
			return fmt.Errorf("更新项目当前版本失败: %w", err)
		}

		snapshotContent, err := marshalProjectVersionSnapshot(tx, project)
		if err != nil {
			return err
		}

		createdVersion = model.AppProjectVersion{
			TenantCode:  tenantCode,
			ProjectID:   project.ID,
			VersionCode: versionCode,
			VersionName: versionName,
			ChangeLog:   strings.TrimSpace(input.ChangeLog),
			TriggerType: "manual",
			CreatedBy:   createdBy,
			Snapshot:    snapshotContent,
		}

		if err := tx.Create(&createdVersion).Error; err != nil {
			return fmt.Errorf("创建项目版本失败: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	var project model.AppProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, tenantCode).
		First(&project).Error; err != nil {
		return nil, fmt.Errorf("查询项目最新状态失败: %w", err)
	}

	result, err := toProjectVersionItem(createdVersion, project)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// CompareVersions 负责输出两个版本之间的差异摘要。
func (s *ProjectVersionService) CompareVersions(
	ctx context.Context,
	projectID uint,
	leftVersionID uint,
	rightVersionID uint,
) (*ProjectVersionCompareResult, error) {
	if projectID == 0 || leftVersionID == 0 || rightVersionID == 0 {
		return nil, fmt.Errorf("版本对比参数不完整")
	}

	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var project model.AppProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, tenantCode).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标应用项目")
		}

		return nil, fmt.Errorf("查询应用项目失败: %w", err)
	}

	leftVersion, err := s.findVersionByID(ctx, tenantCode, projectID, leftVersionID)
	if err != nil {
		return nil, err
	}

	rightVersion, err := s.findVersionByID(ctx, tenantCode, projectID, rightVersionID)
	if err != nil {
		return nil, err
	}

	leftItem, err := toProjectVersionItem(leftVersion, project)
	if err != nil {
		return nil, err
	}

	rightItem, err := toProjectVersionItem(rightVersion, project)
	if err != nil {
		return nil, err
	}

	return &ProjectVersionCompareResult{
		ProjectID:    project.ID,
		ProjectName:  project.Name,
		LeftVersion:  leftItem,
		RightVersion: rightItem,
		Differences:  compareProjectSnapshots(leftItem.Snapshot, rightItem.Snapshot),
	}, nil
}

// RollbackVersion 负责把项目当前配置回滚到指定版本快照。
func (s *ProjectVersionService) RollbackVersion(
	ctx context.Context,
	projectID uint,
	versionID uint,
) (*ProjectVersionItem, error) {
	var restoredVersion model.AppProjectVersion
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var project model.AppProject
		if err := tx.Where("id = ? AND tenant_code = ?", projectID, tenantCode).First(&project).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return newAccessError("当前工作空间下未找到目标应用项目")
			}

			return fmt.Errorf("查询应用项目失败: %w", err)
		}

		var version model.AppProjectVersion
		if err := tx.
			Where("id = ? AND project_id = ?", versionID, projectID).
			Where("tenant_code = ?", tenantCode).
			First(&version).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("目标版本不存在")
			}

			return fmt.Errorf("查询目标版本失败: %w", err)
		}

		snapshot, err := parseProjectVersionSnapshot(version.Snapshot)
		if err != nil {
			return err
		}

		restoreProjectBySnapshot(&project, snapshot, version.VersionCode)
		if err := tx.Save(&project).Error; err != nil {
			return fmt.Errorf("回滚项目版本失败: %w", err)
		}

		restoredVersion = version
		return nil
	})
	if err != nil {
		return nil, err
	}

	var project model.AppProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, tenantCode).
		First(&project).Error; err != nil {
		return nil, fmt.Errorf("查询回滚后的项目状态失败: %w", err)
	}

	result, err := toProjectVersionItem(restoredVersion, project)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// buildVersionCode 负责生成或校验项目版本号。
func (s *ProjectVersionService) buildVersionCode(
	tx *gorm.DB,
	projectID uint,
	rawVersionCode string,
) (string, error) {
	versionCode := strings.TrimSpace(rawVersionCode)
	if versionCode == "" {
		var project model.AppProject
		if err := tx.
			Where("id = ?", projectID).
			First(&project).Error; err != nil {
			return "", fmt.Errorf("查询当前项目版本号失败: %w", err)
		}

		if nextVersionCode, ok := nextProjectVersionCode(project.LatestVersion); ok {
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

// findVersionByID 负责按项目范围查询指定版本。
func (s *ProjectVersionService) findVersionByID(
	ctx context.Context,
	tenantCode string,
	projectID uint,
	versionID uint,
) (model.AppProjectVersion, error) {
	var version model.AppProjectVersion
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ? AND project_id = ?", versionID, tenantCode, projectID).
		First(&version).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return model.AppProjectVersion{}, fmt.Errorf("目标版本不存在")
		}

		return model.AppProjectVersion{}, fmt.Errorf("查询目标版本失败: %w", err)
	}

	return version, nil
}

// marshalProjectVersionSnapshot 负责把项目状态序列化为版本快照。
func marshalProjectVersionSnapshot(tx *gorm.DB, project model.AppProject) (string, error) {
	return marshalProjectVersionSnapshotWithSchema(tx, project, "")
}

// marshalProjectVersionSnapshotWithSchema 负责在发布场景用已固化 Schema 覆盖版本快照，且不修改编辑态页面。
func marshalProjectVersionSnapshotWithSchema(
	tx *gorm.DB,
	project model.AppProject,
	schemaJSON string,
) (string, error) {
	snapshot := buildProjectVersionSnapshot(tx, project)
	if normalizedSchema := strings.TrimSpace(schemaJSON); normalizedSchema != "" {
		snapshot.LowCodePage = &ProjectVersionLowCodePageSnapshot{
			SchemaJSON: normalizedSchema,
		}
	}
	content, err := json.Marshal(snapshot)
	if err != nil {
		return "", fmt.Errorf("序列化版本快照失败: %w", err)
	}

	return string(content), nil
}

// parseProjectVersionSnapshot 负责解析数据库中的版本快照。
func parseProjectVersionSnapshot(raw string) (ProjectVersionSnapshot, error) {
	var snapshot ProjectVersionSnapshot
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return ProjectVersionSnapshot{}, fmt.Errorf("解析版本快照失败: %w", err)
	}

	return snapshot, nil
}

// buildProjectVersionSnapshot 负责从项目模型构造版本快照。
func buildProjectVersionSnapshot(tx *gorm.DB, project model.AppProject) ProjectVersionSnapshot {
	snapshot := ProjectVersionSnapshot{
		Name:           project.Name,
		ProjectCode:    project.ProjectCode,
		TargetType:     project.TargetType,
		Status:         project.Status,
		TemplateName:   project.TemplateName,
		ModuleCount:    project.ModuleCount,
		ComponentCount: project.ComponentCount,
		OwnerName:      project.OwnerName,
		Description:    project.Description,
		EntryPath:      project.EntryPath,
		Domain:         project.Domain,
		LatestVersion:  project.LatestVersion,
	}

	if project.LastPublishedAt != nil {
		snapshot.LastPublishedAt = project.LastPublishedAt.Format(time.RFC3339)
	}

	if tx != nil {
		var page model.AppProjectLowcodePage
		if err := tx.
			Where("tenant_code = ? AND project_id = ?", project.TenantCode, project.ID).
			First(&page).Error; err == nil && strings.TrimSpace(page.SchemaJSON) != "" {
			snapshot.LowCodePage = &ProjectVersionLowCodePageSnapshot{
				SchemaJSON: page.SchemaJSON,
			}
		}
	}

	return snapshot
}

// toProjectVersionItem 负责把版本模型转换为前端可消费结构。
func toProjectVersionItem(
	version model.AppProjectVersion,
	project model.AppProject,
) (ProjectVersionItem, error) {
	snapshot, err := parseProjectVersionSnapshot(version.Snapshot)
	if err != nil {
		return ProjectVersionItem{}, err
	}

	item := ProjectVersionItem{
		ID:               version.ID,
		TenantCode:       version.TenantCode,
		ProjectID:        version.ProjectID,
		ProjectName:      project.Name,
		VersionCode:      version.VersionCode,
		VersionName:      version.VersionName,
		ChangeLog:        version.ChangeLog,
		TriggerType:      version.TriggerType,
		CreatedBy:        version.CreatedBy,
		IsCurrent:        project.LatestVersion == version.VersionCode,
		Snapshot:         snapshot,
		CreatedAt:        version.CreatedAt.Format(time.RFC3339),
		UpdatedAt:        version.UpdatedAt.Format(time.RFC3339),
		CurrentVersion:   project.LatestVersion,
		ProjectEntryPath: project.EntryPath,
	}

	if project.UpdatedAt.After(version.UpdatedAt) && item.IsCurrent {
		restoredAt := project.UpdatedAt.Format(time.RFC3339)
		item.RestoredAt = &restoredAt
	}

	return item, nil
}

// compareProjectSnapshots 负责生成两个版本快照之间的差异清单。
func compareProjectSnapshots(
	left ProjectVersionSnapshot,
	right ProjectVersionSnapshot,
) []ProjectVersionDifference {
	differences := make([]ProjectVersionDifference, 0, 10)

	appendDifference := func(field string, label string, leftValue string, rightValue string) {
		if leftValue == rightValue {
			return
		}

		differences = append(differences, ProjectVersionDifference{
			Field:      field,
			Label:      label,
			LeftValue:  leftValue,
			RightValue: rightValue,
		})
	}

	appendDifference("name", "项目名称", left.Name, right.Name)
	appendDifference("target_type", "目标类型", left.TargetType, right.TargetType)
	appendDifference("status", "项目状态", left.Status, right.Status)
	appendDifference("template_name", "模板来源", left.TemplateName, right.TemplateName)
	appendDifference(
		"module_count",
		"模块数量",
		strconv.Itoa(left.ModuleCount),
		strconv.Itoa(right.ModuleCount),
	)
	appendDifference(
		"component_count",
		"组件数量",
		strconv.Itoa(left.ComponentCount),
		strconv.Itoa(right.ComponentCount),
	)
	appendDifference("owner_name", "负责人", left.OwnerName, right.OwnerName)
	appendDifference("description", "项目描述", left.Description, right.Description)
	appendDifference("entry_path", "入口路径", left.EntryPath, right.EntryPath)
	appendDifference("domain", "访问域名", left.Domain, right.Domain)
	appendDifference("latest_version", "版本号", left.LatestVersion, right.LatestVersion)
	appendDifference("last_published_at", "最近发布时间", left.LastPublishedAt, right.LastPublishedAt)

	return differences
}

// restoreProjectBySnapshot 负责把目标快照恢复到项目模型中。
func restoreProjectBySnapshot(
	project *model.AppProject,
	snapshot ProjectVersionSnapshot,
	versionCode string,
) {
	project.Name = strings.TrimSpace(snapshot.Name)
	project.ProjectCode = strings.TrimSpace(snapshot.ProjectCode)
	project.TargetType = normalizeProjectTargetType(snapshot.TargetType)
	project.TemplateName = strings.TrimSpace(snapshot.TemplateName)
	project.ModuleCount = snapshot.ModuleCount
	project.ComponentCount = snapshot.ComponentCount
	project.OwnerName = normalizeProjectOwner(snapshot.OwnerName)
	project.Description = strings.TrimSpace(snapshot.Description)
	project.EntryPath = normalizeProjectEntryPath(snapshot.EntryPath, project.ProjectCode)
	project.LatestVersion = versionCode
	// 回滚只恢复项目可编辑配置，发布状态、域名和最近发布时间仍由真实发布记录维护。
}

// normalizeVersionTriggerType 负责统一版本触发类型字段。
func normalizeVersionTriggerType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "rollback":
		return "rollback"
	case "manual":
		return "manual"
	case "":
		return ""
	default:
		return "manual"
	}
}

// nextProjectVersionCode 负责在保持主次版本号的前提下递增补丁版本。
func nextProjectVersionCode(current string) (string, bool) {
	trimmed := strings.TrimSpace(current)
	if !strings.HasPrefix(trimmed, "v") {
		return "", false
	}

	parts := strings.Split(strings.TrimPrefix(trimmed, "v"), ".")
	if len(parts) != 3 {
		return "", false
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", false
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", false
	}

	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return "", false
	}

	return fmt.Sprintf("v%d.%d.%d", major, minor, patch+1), true
}
