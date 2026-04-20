package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// TenantService 负责多租户工作空间管理相关业务逻辑。
type TenantService struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewTenantService 负责创建多租户服务。
func NewTenantService(db *gorm.DB, redisClient *redis.Client) *TenantService {
	return &TenantService{
		db:    db,
		redis: redisClient,
	}
}

// TenantListQuery 描述多租户列表页的分页与筛选参数。
type TenantListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Status   string
}

// TenantListItem 描述多租户工作空间列表结构。
type TenantListItem struct {
	ID            uint   `json:"id"`
	TenantCode    string `json:"tenant_code"`
	Name          string `json:"name"`
	WorkspaceName string `json:"workspace_name"`
	Status        string `json:"status"`
	OwnerName     string `json:"owner_name"`
	MemberCount   int    `json:"member_count"`
	ProjectCount  int    `json:"project_count"`
	Description   string `json:"description"`
	IsCurrent     bool   `json:"is_current"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// TenantListResult 描述多租户分页结果。
type TenantListResult struct {
	Items    []TenantListItem `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// TenantInput 描述创建与编辑多租户工作空间的输入参数。
type TenantInput struct {
	TenantCode    string `json:"tenant_code"`
	Name          string `json:"name"`
	WorkspaceName string `json:"workspace_name"`
	Status        string `json:"status"`
	OwnerName     string `json:"owner_name"`
	MemberCount   int    `json:"member_count"`
	ProjectCount  int    `json:"project_count"`
	Description   string `json:"description"`
}

// ListTenants 负责查询多租户工作空间分页结果。
func (s *TenantService) ListTenants(
	ctx context.Context,
	query TenantListQuery,
) (*TenantListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery := s.db.WithContext(ctx).Model(&model.Tenant{})

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"tenant_code LIKE ? OR name LIKE ? OR workspace_name LIKE ? OR owner_name LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	status := normalizeTenantStatus(query.Status)
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计租户总数失败: %w", err)
	}

	var tenants []model.Tenant
	if err := dbQuery.
		Order("is_current desc, updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&tenants).Error; err != nil {
		return nil, fmt.Errorf("查询租户列表失败: %w", err)
	}

	result := make([]TenantListItem, 0, len(tenants))
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		currentTenantCode = defaultTenantCode
	}
	for _, tenant := range tenants {
		item := toTenantListItem(tenant)
		item.IsCurrent = item.TenantCode == currentTenantCode
		result = append(result, item)
	}

	return &TenantListResult{
		Items:    result,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateTenant 负责创建新的多租户工作空间。
func (s *TenantService) CreateTenant(
	ctx context.Context,
	input TenantInput,
) (*TenantListItem, error) {
	tenant, err := buildTenantModel(input)
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Create(tenant).Error; err != nil {
		return nil, fmt.Errorf("创建租户失败: %w", err)
	}

	result := toTenantListItem(*tenant)
	return &result, nil
}

// UpdateTenant 负责保存多租户工作空间配置。
func (s *TenantService) UpdateTenant(
	ctx context.Context,
	tenantID uint,
	input TenantInput,
) (*TenantListItem, error) {
	var tenant model.Tenant
	if err := s.db.WithContext(ctx).
		Where("id = ?", tenantID).
		First(&tenant).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("租户不存在")
		}

		return nil, fmt.Errorf("查询租户失败: %w", err)
	}

	nextTenant, err := buildTenantModel(input)
	if err != nil {
		return nil, err
	}

	tenant.TenantCode = nextTenant.TenantCode
	tenant.Name = nextTenant.Name
	tenant.WorkspaceName = nextTenant.WorkspaceName
	tenant.Status = nextTenant.Status
	tenant.OwnerName = nextTenant.OwnerName
	tenant.MemberCount = nextTenant.MemberCount
	tenant.ProjectCount = nextTenant.ProjectCount
	tenant.Description = nextTenant.Description
	tenant.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&tenant).Error; err != nil {
		return nil, fmt.Errorf("保存租户失败: %w", err)
	}

	result := toTenantListItem(tenant)
	return &result, nil
}

// SwitchTenant 负责切换当前登录用户会话的工作空间，而不是修改全局唯一当前租户。
func (s *TenantService) SwitchTenant(
	ctx context.Context,
	tenantID uint,
) (*TenantListItem, error) {
	var tenant model.Tenant
	if err := s.db.WithContext(ctx).
		Where("id = ?", tenantID).
		First(&tenant).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("租户不存在")
		}

		return nil, fmt.Errorf("查询租户失败: %w", err)
	}

	if tenant.Status != "active" {
		return nil, newAccessError("当前工作空间已停用，无法切换")
	}

	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok || claims.UserID == 0 {
		return nil, newAccessError("缺少当前用户会话，无法切换工作空间")
	}

	if err := persistCurrentTenantCode(ctx, s.redis, claims.UserID, tenant.TenantCode); err != nil {
		return nil, err
	}

	tenant.IsCurrent = true
	tenant.UpdatedAt = time.Now()
	result := toTenantListItem(tenant)
	return &result, nil
}

// buildTenantModel 负责统一构造租户模型，避免字段口径漂移。
func buildTenantModel(input TenantInput) (*model.Tenant, error) {
	tenantCode := normalizeTenantCode(input.TenantCode)
	name := strings.TrimSpace(input.Name)
	workspaceName := strings.TrimSpace(input.WorkspaceName)
	if tenantCode == "" {
		return nil, fmt.Errorf("租户编码不能为空")
	}
	if name == "" {
		return nil, fmt.Errorf("租户名称不能为空")
	}
	if workspaceName == "" {
		return nil, fmt.Errorf("工作空间名称不能为空")
	}

	status := normalizeTenantStatus(input.Status)
	if status == "" {
		status = "active"
	}

	return &model.Tenant{
		TenantCode:    tenantCode,
		Name:          name,
		WorkspaceName: workspaceName,
		Status:        status,
		OwnerName:     strings.TrimSpace(input.OwnerName),
		MemberCount:   input.MemberCount,
		ProjectCount:  input.ProjectCount,
		Description:   strings.TrimSpace(input.Description),
	}, nil
}

// toTenantListItem 负责把租户模型转成前端直接消费的数据结构。
func toTenantListItem(tenant model.Tenant) TenantListItem {
	return TenantListItem{
		ID:            tenant.ID,
		TenantCode:    tenant.TenantCode,
		Name:          tenant.Name,
		WorkspaceName: tenant.WorkspaceName,
		Status:        tenant.Status,
		OwnerName:     tenant.OwnerName,
		MemberCount:   tenant.MemberCount,
		ProjectCount:  tenant.ProjectCount,
		Description:   tenant.Description,
		IsCurrent:     tenant.IsCurrent,
		CreatedAt:     tenant.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     tenant.UpdatedAt.Format(time.RFC3339),
	}
}

// normalizeTenantCode 负责统一租户编码格式。
func normalizeTenantCode(value string) string {
	normalized := strings.TrimSpace(strings.ToLower(value))
	normalized = strings.ReplaceAll(normalized, "_", "-")
	return normalized
}

// normalizeTenantStatus 负责统一租户状态枚举。
func normalizeTenantStatus(status string) string {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "active":
		return "active"
	case "disabled":
		return "disabled"
	default:
		return ""
	}
}
