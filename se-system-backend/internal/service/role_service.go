package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/bootstrap"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// RoleService 负责角色权限管理相关业务逻辑。
type RoleService struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewRoleService 负责创建角色权限服务。
func NewRoleService(db *gorm.DB, redisClient *redis.Client) *RoleService {
	return &RoleService{
		db:    db,
		redis: redisClient,
	}
}

// RoleListQuery 描述角色列表页的分页与筛选参数。
type RoleListQuery struct {
	Page     int
	PageSize int
	Keyword  string
}

// RoleListItem 描述角色权限管理页的列表结构。
type RoleListItem struct {
	ID              uint     `json:"id"`
	TenantCode      string   `json:"tenant_code"`
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	PermissionCodes []string `json:"permission_codes"`
	PermissionCount int      `json:"permission_count"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
}

// RoleListResult 描述角色分页结果。
type RoleListResult struct {
	Items    []RoleListItem `json:"items"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// RoleInput 描述创建与编辑角色时的输入参数。
type RoleInput struct {
	Code            string   `json:"code"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	PermissionCodes []string `json:"permission_codes"`
}

// ListRoles 负责查询角色权限列表。
func (s *RoleService) ListRoles(
	ctx context.Context,
	query RoleListQuery,
) (*RoleListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.Role{}).
		Where("tenant_code = ?", currentTenantCode)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"code LIKE ? OR name LIKE ? OR description LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计角色总数失败: %w", err)
	}

	var roles []model.Role
	if err := dbQuery.
		Order("id asc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("查询角色列表失败: %w", err)
	}

	result := make([]RoleListItem, 0, len(roles))
	for _, role := range roles {
		result = append(result, toRoleListItem(role))
	}

	return &RoleListResult{
		Items:    result,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateRole 负责创建新的角色定义。
func (s *RoleService) CreateRole(
	ctx context.Context,
	input RoleInput,
) (*RoleListItem, error) {
	role, err := buildRoleModel(input)
	if err != nil {
		return nil, err
	}

	role.TenantCode, err = resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var duplicate int64
	if err := s.db.WithContext(ctx).
		Model(&model.Role{}).
		Where("tenant_code = ? AND code = ?", role.TenantCode, role.Code).
		Count(&duplicate).Error; err != nil {
		return nil, fmt.Errorf("检查角色编码是否重复失败: %w", err)
	}
	if duplicate > 0 {
		return nil, fmt.Errorf("当前工作空间已存在相同角色编码")
	}

	if err := s.db.WithContext(ctx).Create(role).Error; err != nil {
		return nil, fmt.Errorf("创建角色失败: %w", err)
	}

	result := toRoleListItem(*role)
	return &result, nil
}

// UpdateRole 负责更新指定角色的名称、说明与权限集合。
func (s *RoleService) UpdateRole(
	ctx context.Context,
	roleID uint,
	input RoleInput,
) (*RoleListItem, error) {
	var role model.Role
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", roleID, currentTenantCode).
		First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标角色")
		}

		return nil, fmt.Errorf("查询角色失败: %w", err)
	}

	nextRole, err := buildRoleModel(input)
	if err != nil {
		return nil, err
	}
	if nextRole.Code != role.Code {
		return nil, fmt.Errorf("角色编码创建后不可修改")
	}

	var duplicate int64
	if err := s.db.WithContext(ctx).
		Model(&model.Role{}).
		Where("tenant_code = ? AND code = ? AND id <> ?", currentTenantCode, nextRole.Code, roleID).
		Count(&duplicate).Error; err != nil {
		return nil, fmt.Errorf("检查角色编码是否重复失败: %w", err)
	}
	if duplicate > 0 {
		return nil, fmt.Errorf("当前工作空间已存在相同角色编码")
	}

	role.TenantCode = currentTenantCode
	role.Name = nextRole.Name
	role.Description = nextRole.Description
	role.PermissionCodes = nextRole.PermissionCodes
	role.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&role).Error; err != nil {
		return nil, fmt.Errorf("保存角色失败: %w", err)
	}

	result := toRoleListItem(role)
	return &result, nil
}

// buildRoleModel 负责统一角色入库结构，避免不同入口口径不一致。
func buildRoleModel(input RoleInput) (*model.Role, error) {
	code := bootstrap.NormalizeRoleCode(input.Code)
	name := strings.TrimSpace(input.Name)
	if code == "" {
		return nil, fmt.Errorf("角色编码不能为空")
	}
	if name == "" {
		return nil, fmt.Errorf("角色名称不能为空")
	}

	permissions := normalizePermissionCodes(input.PermissionCodes)

	return &model.Role{
		Code:            code,
		Name:            name,
		Description:     strings.TrimSpace(input.Description),
		PermissionCodes: strings.Join(permissions, ","),
	}, nil
}

// toRoleListItem 负责把角色模型转成前端可直接消费的列表结构。
func toRoleListItem(role model.Role) RoleListItem {
	permissions := splitPermissionCodes(role.PermissionCodes)

	return RoleListItem{
		ID:              role.ID,
		TenantCode:      role.TenantCode,
		Code:            role.Code,
		Name:            role.Name,
		Description:     role.Description,
		PermissionCodes: permissions,
		PermissionCount: len(permissions),
		CreatedAt:       role.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       role.UpdatedAt.Format(time.RFC3339),
	}
}

// normalizePermissionCodes 负责去重并清洗角色权限编码。
func normalizePermissionCodes(permissionCodes []string) []string {
	uniquePermissions := make([]string, 0, len(permissionCodes))
	seenPermissions := make(map[string]struct{}, len(permissionCodes))

	for _, permissionCode := range permissionCodes {
		current := strings.TrimSpace(permissionCode)
		if current == "" {
			continue
		}

		if _, exists := seenPermissions[current]; exists {
			continue
		}

		seenPermissions[current] = struct{}{}
		uniquePermissions = append(uniquePermissions, current)
	}

	return uniquePermissions
}

// splitPermissionCodes 负责把数据库中的权限字符串还原成权限列表。
func splitPermissionCodes(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}

	return normalizePermissionCodes(strings.Split(raw, ","))
}
