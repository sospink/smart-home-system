package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/bootstrap"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// UserService 负责用户相关业务逻辑。
type UserService struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewUserService 负责创建用户服务。
func NewUserService(db *gorm.DB, redisClient *redis.Client) *UserService {
	return &UserService{
		db:    db,
		redis: redisClient,
	}
}

// CreateUserInput 描述创建用户的输入参数。
type CreateUserInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	RoleCode    string `json:"role_code"`
	TenantCode  string `json:"tenant_code"`
}

// UserListQuery 描述用户列表的分页与筛选参数。
type UserListQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	RoleCode   string
	Status     string
	TenantCode string
}

// UserListItem 描述用户列表返回结构。
type UserListItem struct {
	ID          uint   `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	RoleCode    string `json:"role_code"`
	TenantCode  string `json:"tenant_code"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// UserListResult 描述用户列表分页返回结构。
type UserListResult struct {
	Items         []UserListItem `json:"items"`
	Total         int64          `json:"total"`
	Page          int            `json:"page"`
	PageSize      int            `json:"page_size"`
	ActiveCount   int64          `json:"active_count"`
	DisabledCount int64          `json:"disabled_count"`
}

// BatchImportUsersResult 描述批量导入开发者账号的事务结果。
type BatchImportUsersResult struct {
	CreatedCount int            `json:"created_count"`
	Items        []UserListItem `json:"items"`
}

// ListUsers 负责按条件返回用户分页结果。
func (s *UserService) ListUsers(
	ctx context.Context,
	query UserListQuery,
) (*UserListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveScopedTenantCode(ctx, s.db, s.redis, query.TenantCode)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.User{}).
		Where("tenant_code = ?", tenantCode)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"username LIKE ? OR display_name LIKE ? OR email LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	roleCode := strings.TrimSpace(query.RoleCode)
	if roleCode != "" {
		dbQuery = dbQuery.Where("role_code = ?", bootstrap.NormalizeRoleCode(roleCode))
	}

	status := strings.ToLower(strings.TrimSpace(query.Status))
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	type userListStats struct {
		Total         int64 `gorm:"column:total"`
		ActiveCount   int64 `gorm:"column:active_count"`
		DisabledCount int64 `gorm:"column:disabled_count"`
	}
	var stats userListStats
	if err := dbQuery.Session(&gorm.Session{}).
		Select(`COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END), 0) AS active_count,
			COALESCE(SUM(CASE WHEN status = 'disabled' THEN 1 ELSE 0 END), 0) AS disabled_count`).
		Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("统计用户总数失败: %w", err)
	}

	var users []model.User
	if err := dbQuery.
		Order("id asc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %w", err)
	}

	result := make([]UserListItem, 0, len(users))
	for _, user := range users {
		result = append(result, UserListItem{
			ID:          user.ID,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Email:       user.Email,
			RoleCode:    user.RoleCode,
			TenantCode:  user.TenantCode,
			Status:      user.Status,
			CreatedAt:   user.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &UserListResult{
		Items:         result,
		Total:         stats.Total,
		Page:          page,
		PageSize:      pageSize,
		ActiveCount:   stats.ActiveCount,
		DisabledCount: stats.DisabledCount,
	}, nil
}

// CreateUser 负责创建新用户。
func (s *UserService) CreateUser(
	ctx context.Context,
	input CreateUserInput,
) (*UserListItem, error) {
	roleCode := bootstrap.NormalizeRoleCode(input.RoleCode)
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	if roleCode == "" {
		return nil, fmt.Errorf("角色编码不能为空")
	}

	var role model.Role
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND code = ?", tenantCode, roleCode).
		First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("当前工作空间下角色不存在")
		}

		return nil, fmt.Errorf("查询角色失败: %w", err)
	}

	passwordHash, err := auth.HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("生成密码哈希失败: %w", err)
	}

	requestedTenantCode := normalizeTenantCode(input.TenantCode)
	if requestedTenantCode != "" && requestedTenantCode != tenantCode {
		return nil, newAccessError("当前工作空间无权创建其它租户用户")
	}

	user := &model.User{
		Username:     strings.TrimSpace(input.Username),
		DisplayName:  strings.TrimSpace(input.DisplayName),
		Email:        strings.TrimSpace(input.Email),
		PasswordHash: passwordHash,
		RoleCode:     roleCode,
		TenantCode:   tenantCode,
		Status:       "active",
	}

	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	return &UserListItem{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Email:       user.Email,
		RoleCode:    user.RoleCode,
		TenantCode:  user.TenantCode,
		Status:      user.Status,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// BatchImportDeveloperUsers 负责整批校验并在单个事务中导入开发者账号。
func (s *UserService) BatchImportDeveloperUsers(
	ctx context.Context,
	inputs []CreateUserInput,
) (*BatchImportUsersResult, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("请至少提供一条开发者账号记录")
	}
	if len(inputs) > 100 {
		return nil, fmt.Errorf("单次最多导入 100 条开发者账号")
	}

	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}
	var developerRole model.Role
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND code = ?", tenantCode, "developer").
		First(&developerRole).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("当前工作空间未配置开发者角色")
		}
		return nil, fmt.Errorf("查询开发者角色失败: %w", err)
	}

	users := make([]model.User, 0, len(inputs))
	usernames := make([]string, 0, len(inputs))
	seenUsernames := make(map[string]int, len(inputs))
	for index, input := range inputs {
		rowNumber := index + 1
		username := strings.TrimSpace(input.Username)
		displayName := strings.TrimSpace(input.DisplayName)
		email := strings.TrimSpace(input.Email)
		password := strings.TrimSpace(input.Password)
		roleCode := bootstrap.NormalizeRoleCode(input.RoleCode)
		if roleCode == "" {
			roleCode = "developer"
		}

		if username == "" {
			return nil, fmt.Errorf("第 %d 行登录账号不能为空", rowNumber)
		}
		if len(username) > 64 {
			return nil, fmt.Errorf("第 %d 行登录账号不能超过 64 个字符", rowNumber)
		}
		if displayName == "" {
			return nil, fmt.Errorf("第 %d 行姓名不能为空", rowNumber)
		}
		if len(displayName) > 64 {
			return nil, fmt.Errorf("第 %d 行姓名不能超过 64 个字符", rowNumber)
		}
		if email != "" {
			parsedAddress, parseErr := mail.ParseAddress(email)
			if parseErr != nil || parsedAddress.Address != email || len(email) > 128 {
				return nil, fmt.Errorf("第 %d 行邮箱格式非法", rowNumber)
			}
		}
		if len(password) < 8 {
			return nil, fmt.Errorf("第 %d 行初始密码至少 8 位", rowNumber)
		}
		if roleCode != "developer" {
			return nil, fmt.Errorf("第 %d 行仅允许导入开发者账号", rowNumber)
		}
		requestedTenantCode := normalizeTenantCode(input.TenantCode)
		if requestedTenantCode != "" && requestedTenantCode != tenantCode {
			return nil, newAccessError(fmt.Sprintf("第 %d 行无权导入到其它工作空间", rowNumber))
		}

		normalizedUsername := strings.ToLower(username)
		if previousRow, exists := seenUsernames[normalizedUsername]; exists {
			return nil, fmt.Errorf("第 %d 行登录账号与第 %d 行重复", rowNumber, previousRow)
		}
		seenUsernames[normalizedUsername] = rowNumber
		usernames = append(usernames, username)

		passwordHash, hashErr := auth.HashPassword(password)
		if hashErr != nil {
			return nil, fmt.Errorf("第 %d 行生成密码哈希失败: %w", rowNumber, hashErr)
		}
		users = append(users, model.User{
			Username:     username,
			DisplayName:  displayName,
			Email:        email,
			PasswordHash: passwordHash,
			RoleCode:     "developer",
			TenantCode:   tenantCode,
			Status:       "active",
		})
	}

	var existingUsers []model.User
	if err := s.db.WithContext(ctx).
		Select("username").
		Where("LOWER(username) IN ?", lowerStringValues(usernames)).
		Find(&existingUsers).Error; err != nil {
		return nil, fmt.Errorf("检查重复账号失败: %w", err)
	}
	if len(existingUsers) > 0 {
		return nil, fmt.Errorf("登录账号已存在: %s", existingUsers[0].Username)
	}

	// 所有校验和密码哈希完成后再开启事务，避免长事务占用数据库连接。
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&users).Error; err != nil {
			return fmt.Errorf("批量写入开发者账号失败: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	items := make([]UserListItem, 0, len(users))
	for _, user := range users {
		items = append(items, toUserListItem(user))
	}
	return &BatchImportUsersResult{CreatedCount: len(items), Items: items}, nil
}

// lowerStringValues 负责生成不区分大小写的账号查询值。
func lowerStringValues(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, strings.ToLower(strings.TrimSpace(value)))
	}
	return result
}

// toUserListItem 负责把用户模型转换为列表和批量导入共用的响应结构。
func toUserListItem(user model.User) UserListItem {
	return UserListItem{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Email:       user.Email,
		RoleCode:    user.RoleCode,
		TenantCode:  user.TenantCode,
		Status:      user.Status,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
	}
}

// UpdateStatus 负责启停用户状态。
func (s *UserService) UpdateStatus(
	ctx context.Context,
	userID uint,
	status string,
) (*UserListItem, error) {
	normalizedStatus := strings.ToLower(strings.TrimSpace(status))
	if normalizedStatus != "active" && normalizedStatus != "disabled" {
		return nil, fmt.Errorf("不支持的用户状态")
	}

	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var user model.User
	if err := s.db.WithContext(ctx).
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("用户不存在")
		}

		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	if normalizeTenantCode(user.TenantCode) != currentTenantCode {
		return nil, newAccessError("当前工作空间无权修改其它租户用户状态")
	}
	// 当前会话账号是管理入口的最后保障，不允许通过用户管理接口把自己停用。
	if claims, ok := auth.ClaimsFromContext(ctx); ok && claims.UserID == userID && normalizedStatus == "disabled" {
		return nil, newAccessError("不能停用当前登录账号")
	}

	user.Status = normalizedStatus
	if err := s.db.WithContext(ctx).Save(&user).Error; err != nil {
		return nil, fmt.Errorf("更新用户状态失败: %w", err)
	}

	return &UserListItem{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Email:       user.Email,
		RoleCode:    user.RoleCode,
		TenantCode:  user.TenantCode,
		Status:      user.Status,
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
	}, nil
}

// ResetPassword 负责重置指定用户密码，供用户管理页演示闭环使用。
func (s *UserService) ResetPassword(
	ctx context.Context,
	userID uint,
	newPassword string,
) error {
	trimmedPassword := strings.TrimSpace(newPassword)
	if len(trimmedPassword) < 8 {
		return fmt.Errorf("新密码至少 8 位")
	}

	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return err
	}

	var user model.User
	if err := s.db.WithContext(ctx).
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("用户不存在")
		}

		return fmt.Errorf("查询用户失败: %w", err)
	}
	if normalizeTenantCode(user.TenantCode) != currentTenantCode {
		return newAccessError("当前工作空间无权重置其它租户用户密码")
	}

	passwordHash, err := auth.HashPassword(trimmedPassword)
	if err != nil {
		return fmt.Errorf("生成新密码哈希失败: %w", err)
	}

	// 只更新密码相关字段，避免误覆盖其它变更。
	if err := s.db.WithContext(ctx).
		Model(&user).
		Updates(map[string]any{
			"password_hash": passwordHash,
			"updated_at":    time.Now(),
		}).Error; err != nil {
		return fmt.Errorf("重置用户密码失败: %w", err)
	}

	return nil
}

// DeleteUser 负责删除指定用户。
func (s *UserService) DeleteUser(ctx context.Context, userID uint) error {
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return err
	}

	var user model.User
	if err := s.db.WithContext(ctx).
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("用户不存在")
		}

		return fmt.Errorf("查询用户失败: %w", err)
	}
	if normalizeTenantCode(user.TenantCode) != currentTenantCode {
		return newAccessError("当前工作空间无权删除其它租户用户")
	}
	// 禁止删除当前会话账号，避免管理员误操作后失去管理入口。
	if claims, ok := auth.ClaimsFromContext(ctx); ok && claims.UserID == userID {
		return newAccessError("不能删除当前登录账号")
	}

	if err := s.db.WithContext(ctx).
		Delete(&model.User{}, userID).Error; err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}

	return nil
}

// normalizeListPage 负责统一分页页码，避免非法参数导致查询异常。
func normalizeListPage(page int) int {
	if page <= 0 {
		return 1
	}

	return page
}

// normalizeListPageSize 负责统一分页大小，避免一次性查询过大数据量。
func normalizeListPageSize(pageSize int) int {
	switch {
	case pageSize <= 0:
		return 10
	case pageSize > 100:
		return 100
	default:
		return pageSize
	}
}
