package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DeviceAccessService 负责设备访问权限控制相关业务逻辑。
type DeviceAccessService struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewDeviceAccessService 负责创建设备访问权限服务。
func NewDeviceAccessService(db *gorm.DB, redisClient *redis.Client) *DeviceAccessService {
	return &DeviceAccessService{
		db:    db,
		redis: redisClient,
	}
}

// DeviceAccessPolicyQuery 描述设备访问策略列表的分页与筛选参数。
type DeviceAccessPolicyQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	TenantCode string
	TargetType string
}

// DeviceAccessPolicyInput 描述创建与编辑授权矩阵时的输入参数。
type DeviceAccessPolicyInput struct {
	TenantCode  string `json:"tenant_code"`
	TargetType  string `json:"target_type"`
	TargetID    uint   `json:"target_id"`
	AccessLevel string `json:"access_level"`
	DeviceIDs   []uint `json:"device_ids"`
	Description string `json:"description"`
	CreatedBy   string `json:"created_by"`
}

// DeviceAccessPolicyItem 描述设备访问权限矩阵页的列表结构。
type DeviceAccessPolicyItem struct {
	ID          uint     `json:"id"`
	TenantCode  string   `json:"tenant_code"`
	TenantName  string   `json:"tenant_name"`
	TargetType  string   `json:"target_type"`
	TargetID    uint     `json:"target_id"`
	TargetCode  string   `json:"target_code"`
	TargetName  string   `json:"target_name"`
	AccessLevel string   `json:"access_level"`
	DeviceIDs   []uint   `json:"device_ids"`
	DeviceNames []string `json:"device_names"`
	DeviceCount int      `json:"device_count"`
	Description string   `json:"description"`
	CreatedBy   string   `json:"created_by"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// DeviceAccessPolicyListResult 描述设备访问策略分页结果。
type DeviceAccessPolicyListResult struct {
	Items    []DeviceAccessPolicyItem  `json:"items"`
	Total    int64                     `json:"total"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"page_size"`
	Summary  DeviceAccessPolicySummary `json:"summary"`
}

// DeviceAccessPolicySummary 描述当前筛选范围内的授权主体和唯一设备统计。
type DeviceAccessPolicySummary struct {
	UserPolicyCount    int `json:"user_policy_count"`
	ProjectPolicyCount int `json:"project_policy_count"`
	UniqueDeviceCount  int `json:"unique_device_count"`
}

// ListPolicies 负责按条件返回设备访问权限矩阵分页结果。
func (s *DeviceAccessService) ListPolicies(
	ctx context.Context,
	query DeviceAccessPolicyQuery,
) (*DeviceAccessPolicyListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveScopedTenantCode(ctx, s.db, s.redis, query.TenantCode)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.DeviceAccessPolicy{}).
		Where("tenant_code = ?", tenantCode)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"tenant_name LIKE ? OR target_code LIKE ? OR target_name LIKE ? OR device_names LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	targetType := normalizeDeviceAccessTargetType(query.TargetType)
	if targetType != "" {
		dbQuery = dbQuery.Where("target_type = ?", targetType)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计设备访问策略总数失败: %w", err)
	}
	summary, err := s.summarizePolicies(dbQuery)
	if err != nil {
		return nil, err
	}

	var policies []model.DeviceAccessPolicy
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&policies).Error; err != nil {
		return nil, fmt.Errorf("查询设备访问策略失败: %w", err)
	}

	items := make([]DeviceAccessPolicyItem, 0, len(policies))
	for _, policy := range policies {
		items = append(items, toDeviceAccessPolicyItem(policy))
	}

	return &DeviceAccessPolicyListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Summary:  summary,
	}, nil
}

// summarizePolicies 负责基于当前筛选条件统计全量策略，避免前端用当前分页误算摘要。
func (s *DeviceAccessService) summarizePolicies(dbQuery *gorm.DB) (DeviceAccessPolicySummary, error) {
	var policies []struct {
		TargetType string
		DeviceIDs  string
	}
	if err := dbQuery.Session(&gorm.Session{}).
		Select("target_type", "device_ids").
		Find(&policies).Error; err != nil {
		return DeviceAccessPolicySummary{}, fmt.Errorf("统计设备访问策略摘要失败: %w", err)
	}

	summary := DeviceAccessPolicySummary{}
	deviceSet := make(map[uint]struct{})
	for _, policy := range policies {
		switch policy.TargetType {
		case "user":
			summary.UserPolicyCount++
		case "project":
			summary.ProjectPolicyCount++
		}
		for _, deviceID := range splitUintIDs(policy.DeviceIDs) {
			deviceSet[deviceID] = struct{}{}
		}
	}
	summary.UniqueDeviceCount = len(deviceSet)
	return summary, nil
}

// CreatePolicy 负责创建新的设备访问策略。
func (s *DeviceAccessService) CreatePolicy(
	ctx context.Context,
	input DeviceAccessPolicyInput,
) (*DeviceAccessPolicyItem, error) {
	policy, err := s.buildPolicyModel(ctx, input, 0)
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Create(policy).Error; err != nil {
		return nil, fmt.Errorf("创建设备访问策略失败: %w", err)
	}

	item := toDeviceAccessPolicyItem(*policy)
	return &item, nil
}

// UpdatePolicy 负责更新指定设备访问策略。
func (s *DeviceAccessService) UpdatePolicy(
	ctx context.Context,
	policyID uint,
	input DeviceAccessPolicyInput,
) (*DeviceAccessPolicyItem, error) {
	var policy model.DeviceAccessPolicy
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", policyID, currentTenantCode).
		First(&policy).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标设备访问策略")
		}

		return nil, fmt.Errorf("查询设备访问策略失败: %w", err)
	}

	nextPolicy, err := s.buildPolicyModel(ctx, input, policyID)
	if err != nil {
		return nil, err
	}

	policy.TenantCode = nextPolicy.TenantCode
	policy.TenantName = nextPolicy.TenantName
	policy.TargetType = nextPolicy.TargetType
	policy.TargetID = nextPolicy.TargetID
	policy.TargetCode = nextPolicy.TargetCode
	policy.TargetName = nextPolicy.TargetName
	policy.AccessLevel = nextPolicy.AccessLevel
	policy.DeviceIDs = nextPolicy.DeviceIDs
	policy.DeviceNames = nextPolicy.DeviceNames
	policy.Description = nextPolicy.Description
	policy.CreatedBy = nextPolicy.CreatedBy
	policy.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&policy).Error; err != nil {
		return nil, fmt.Errorf("保存设备访问策略失败: %w", err)
	}

	item := toDeviceAccessPolicyItem(policy)
	return &item, nil
}

// DeletePolicy 负责删除指定设备访问策略。
func (s *DeviceAccessService) DeletePolicy(ctx context.Context, policyID uint) error {
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return err
	}

	var policy model.DeviceAccessPolicy
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", policyID, currentTenantCode).
		First(&policy).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return newAccessError("当前工作空间下未找到目标设备访问策略")
		}

		return fmt.Errorf("查询设备访问策略失败: %w", err)
	}

	if err := s.db.WithContext(ctx).
		Delete(&model.DeviceAccessPolicy{}, policyID).Error; err != nil {
		return fmt.Errorf("删除设备访问策略失败: %w", err)
	}

	return nil
}

// buildPolicyModel 负责统一构建设备访问策略模型，避免多个入口口径不一致。
func (s *DeviceAccessService) buildPolicyModel(
	ctx context.Context,
	input DeviceAccessPolicyInput,
	currentPolicyID uint,
) (*model.DeviceAccessPolicy, error) {
	tenant, err := s.resolveTenant(ctx, input.TenantCode)
	if err != nil {
		return nil, err
	}

	targetType := normalizeDeviceAccessTargetType(input.TargetType)
	if targetType == "" {
		return nil, fmt.Errorf("授权主体类型不支持")
	}

	if input.TargetID == 0 {
		return nil, fmt.Errorf("授权主体不能为空")
	}

	targetCode, targetName, err := s.resolveTarget(ctx, targetType, input.TargetID)
	if err != nil {
		return nil, err
	}

	accessLevel := normalizeDeviceAccessLevel(input.AccessLevel)
	if accessLevel == "" {
		return nil, fmt.Errorf("访问级别不支持")
	}

	deviceIDs, deviceNames, err := s.resolveDevices(ctx, tenant.TenantCode, input.DeviceIDs)
	if err != nil {
		return nil, err
	}

	// 避免同一工作空间、同一主体和同一访问级别被重复创建多条完全重叠策略。
	var duplicate model.DeviceAccessPolicy
	err = s.db.WithContext(ctx).
		Where(
			"tenant_code = ? AND target_type = ? AND target_id = ? AND access_level = ? AND id <> ?",
			tenant.TenantCode,
			targetType,
			input.TargetID,
			accessLevel,
			currentPolicyID,
		).
		First(&duplicate).Error
	if err == nil {
		return nil, fmt.Errorf("当前主体已存在相同访问级别的设备访问策略")
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("检查设备访问策略重复性失败: %w", err)
	}

	createdBy := strings.TrimSpace(input.CreatedBy)
	if createdBy == "" {
		createdBy = "系统管理员"
	}

	return &model.DeviceAccessPolicy{
		TenantCode:  tenant.TenantCode,
		TenantName:  tenant.WorkspaceName,
		TargetType:  targetType,
		TargetID:    input.TargetID,
		TargetCode:  targetCode,
		TargetName:  targetName,
		AccessLevel: accessLevel,
		DeviceIDs:   joinUintIDs(deviceIDs),
		DeviceNames: strings.Join(deviceNames, ","),
		Description: strings.TrimSpace(input.Description),
		CreatedBy:   createdBy,
	}, nil
}

// resolveTenant 负责校验并返回当前选择的工作空间。
func (s *DeviceAccessService) resolveTenant(
	ctx context.Context,
	tenantCode string,
) (*model.Tenant, error) {
	scopedTenantCode, err := resolveScopedTenantCode(ctx, s.db, s.redis, tenantCode)
	if err != nil {
		return nil, err
	}

	return ensureTenantExists(ctx, s.db, scopedTenantCode)
}

// resolveTarget 负责解析授权主体，支持用户或应用项目两种类型。
func (s *DeviceAccessService) resolveTarget(
	ctx context.Context,
	targetType string,
	targetID uint,
) (string, string, error) {
	switch targetType {
	case "user":
		var user model.User
		if err := s.db.WithContext(ctx).
			Where("id = ?", targetID).
			First(&user).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return "", "", fmt.Errorf("授权用户不存在")
			}

			return "", "", fmt.Errorf("查询授权用户失败: %w", err)
		}
		currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
		if err != nil {
			return "", "", err
		}
		if normalizeTenantCode(user.TenantCode) != currentTenantCode {
			return "", "", newAccessError("当前工作空间无权为其它租户用户配置设备授权")
		}

		return user.Username, user.DisplayName, nil
	case "project":
		var project model.AppProject
		if err := s.db.WithContext(ctx).
			Where("id = ?", targetID).
			First(&project).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return "", "", fmt.Errorf("授权应用不存在")
			}

			return "", "", fmt.Errorf("查询授权应用失败: %w", err)
		}
		currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
		if err != nil {
			return "", "", err
		}
		if normalizeTenantCode(project.TenantCode) != currentTenantCode {
			return "", "", newAccessError("当前工作空间无权为其它租户应用配置设备授权")
		}

		return project.ProjectCode, project.Name, nil
	default:
		return "", "", fmt.Errorf("授权主体类型不支持")
	}
}

// resolveDevices 负责校验设备归属并返回设备编号与名称快照。
func (s *DeviceAccessService) resolveDevices(
	ctx context.Context,
	tenantCode string,
	deviceIDs []uint,
) ([]uint, []string, error) {
	normalizedIDs := uniqueUintIDs(deviceIDs)
	if len(normalizedIDs) == 0 {
		return nil, nil, fmt.Errorf("至少选择一个设备")
	}

	var devices []model.Device
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND id IN ?", tenantCode, normalizedIDs).
		Order("id asc").
		Find(&devices).Error; err != nil {
		return nil, nil, fmt.Errorf("查询设备访问范围失败: %w", err)
	}

	if len(devices) != len(normalizedIDs) {
		return nil, nil, fmt.Errorf("所选设备与当前工作空间不匹配")
	}

	resolvedIDs := make([]uint, 0, len(devices))
	resolvedNames := make([]string, 0, len(devices))
	for _, device := range devices {
		resolvedIDs = append(resolvedIDs, device.ID)
		resolvedNames = append(resolvedNames, device.Name)
	}

	return resolvedIDs, resolvedNames, nil
}

// toDeviceAccessPolicyItem 负责把数据库模型转换为前端列表结构。
func toDeviceAccessPolicyItem(policy model.DeviceAccessPolicy) DeviceAccessPolicyItem {
	deviceIDs := splitUintIDs(policy.DeviceIDs)
	deviceNames := splitStringList(policy.DeviceNames)

	return DeviceAccessPolicyItem{
		ID:          policy.ID,
		TenantCode:  policy.TenantCode,
		TenantName:  policy.TenantName,
		TargetType:  policy.TargetType,
		TargetID:    policy.TargetID,
		TargetCode:  policy.TargetCode,
		TargetName:  policy.TargetName,
		AccessLevel: policy.AccessLevel,
		DeviceIDs:   deviceIDs,
		DeviceNames: deviceNames,
		DeviceCount: len(deviceNames),
		Description: policy.Description,
		CreatedBy:   policy.CreatedBy,
		CreatedAt:   policy.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   policy.UpdatedAt.Format(time.RFC3339),
	}
}

// normalizeDeviceAccessTargetType 负责统一设备访问策略的主体类型枚举。
func normalizeDeviceAccessTargetType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "user":
		return "user"
	case "project":
		return "project"
	default:
		return ""
	}
}

// normalizeDeviceAccessLevel 负责统一设备访问级别枚举。
func normalizeDeviceAccessLevel(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "view":
		return "view"
	case "control":
		return "control"
	case "manage":
		return "manage"
	default:
		return ""
	}
}

// uniqueUintIDs 负责去重设备编号，避免同一个设备被重复授权。
func uniqueUintIDs(values []uint) []uint {
	result := make([]uint, 0, len(values))
	seen := make(map[uint]struct{}, len(values))

	for _, value := range values {
		if value == 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}

		seen[value] = struct{}{}
		result = append(result, value)
	}

	return result
}

// joinUintIDs 负责把设备编号集合转成数据库保存的逗号分隔字符串。
func joinUintIDs(values []uint) string {
	if len(values) == 0 {
		return ""
	}

	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, strconv.FormatUint(uint64(value), 10))
	}

	return strings.Join(parts, ",")
}

// splitUintIDs 负责把数据库中的设备编号字符串恢复为编号数组。
func splitUintIDs(raw string) []uint {
	if strings.TrimSpace(raw) == "" {
		return []uint{}
	}

	parts := strings.Split(raw, ",")
	result := make([]uint, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
		if err != nil || value == 0 {
			continue
		}

		result = append(result, uint(value))
	}

	return uniqueUintIDs(result)
}

// splitStringList 负责把逗号分隔的名称快照恢复为列表。
func splitStringList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}

	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		current := strings.TrimSpace(part)
		if current == "" {
			continue
		}
		result = append(result, current)
	}

	return result
}
