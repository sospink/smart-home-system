package service

import (
	"context"
	"fmt"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// AuthService 负责登录、刷新令牌等认证流程。
type AuthService struct {
	db         *gorm.DB
	redis      *redis.Client
	jwtManager *auth.JWTManager
}

// NewAuthService 负责创建认证服务。
func NewAuthService(
	db *gorm.DB,
	redisClient *redis.Client,
	jwtManager *auth.JWTManager,
) *AuthService {
	return &AuthService{
		db:         db,
		redis:      redisClient,
		jwtManager: jwtManager,
	}
}

// AuthUser 描述认证成功后的用户信息。
type AuthUser struct {
	ID              uint     `json:"id"`
	Username        string   `json:"username"`
	DisplayName     string   `json:"display_name"`
	RoleCode        string   `json:"role_code"`
	Status          string   `json:"status"`
	TenantCode      string   `json:"tenant_code"`
	WorkspaceName   string   `json:"workspace_name"`
	PermissionCodes []string `json:"permission_codes"`
}

// Login 负责校验账号密码并签发访问令牌。
func (s *AuthService) Login(
	ctx context.Context,
	username string,
	password string,
) (*auth.TokenPair, *AuthUser, error) {
	var user model.User
	if err := s.db.WithContext(ctx).
		Where("username = ?", username).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, fmt.Errorf("用户名或密码错误")
		}

		return nil, nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if user.Status != "active" {
		return nil, nil, fmt.Errorf("当前用户已被停用")
	}

	if !auth.ComparePassword(user.PasswordHash, password) {
		return nil, nil, fmt.Errorf("用户名或密码错误")
	}

	authUser, err := s.buildAuthUser(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	tokenPair, err := s.jwtManager.GenerateTokenPair(
		user.ID,
		user.Username,
		user.RoleCode,
	)
	if err != nil {
		return nil, nil, err
	}

	if err := s.storeRefreshToken(ctx, user.ID, tokenPair.RefreshToken); err != nil {
		return nil, nil, err
	}

	return tokenPair, authUser, nil
}

// Refresh 负责校验刷新令牌并重新签发令牌对。
func (s *AuthService) Refresh(
	ctx context.Context,
	refreshToken string,
) (*auth.TokenPair, error) {
	claims, err := s.jwtManager.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	storedToken, err := s.redis.Get(ctx, s.refreshTokenKey(claims.UserID)).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("刷新令牌已失效")
		}

		return nil, fmt.Errorf("读取刷新令牌失败: %w", err)
	}

	if storedToken != refreshToken {
		return nil, fmt.Errorf("刷新令牌不匹配")
	}

	var user model.User
	if err := s.db.WithContext(ctx).
		Where("id = ?", claims.UserID).
		First(&user).Error; err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if user.Status != "active" {
		return nil, fmt.Errorf("当前用户已被停用")
	}

	tokenPair, err := s.jwtManager.GenerateTokenPair(
		user.ID,
		user.Username,
		user.RoleCode,
	)
	if err != nil {
		return nil, err
	}

	if err := s.storeRefreshToken(ctx, user.ID, tokenPair.RefreshToken); err != nil {
		return nil, err
	}

	return tokenPair, nil
}

// ParseAccessToken 负责解析访问令牌，供中间件复用。
func (s *AuthService) ParseAccessToken(token string) (*auth.Claims, error) {
	return s.jwtManager.ParseAccessToken(token)
}

// GetSessionUser 负责按当前会话工作空间返回最新用户上下文，供切换工作空间后刷新前端登录态。
func (s *AuthService) GetSessionUser(ctx context.Context, userID uint) (*AuthUser, error) {
	var user model.User
	if err := s.db.WithContext(ctx).
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("当前用户不存在")
		}

		return nil, fmt.Errorf("查询当前用户失败: %w", err)
	}

	return s.buildAuthUser(ctx, user)
}

// storeRefreshToken 负责把刷新令牌写入 Redis。
func (s *AuthService) storeRefreshToken(
	ctx context.Context,
	userID uint,
	refreshToken string,
) error {
	if err := s.redis.Set(
		ctx,
		s.refreshTokenKey(userID),
		refreshToken,
		s.jwtManager.RefreshTTL(),
	).Err(); err != nil {
		return fmt.Errorf("写入刷新令牌失败: %w", err)
	}

	return nil
}

// refreshTokenKey 负责生成刷新令牌的 Redis Key。
func (s *AuthService) refreshTokenKey(userID uint) string {
	return fmt.Sprintf("auth:refresh:%d", userID)
}

// AccessTokenTTLSeconds 负责返回访问令牌有效期秒数，便于接口直接透出。
func (s *AuthService) AccessTokenTTLSeconds() int64 {
	return int64((2 * time.Hour).Seconds())
}

// buildAuthUser 负责组装登录态返回的用户信息，并附带当前工作空间与权限集合。
func (s *AuthService) buildAuthUser(ctx context.Context, user model.User) (*AuthUser, error) {
	tenantCode := normalizeTenantCode(user.TenantCode)
	if s.redis != nil {
		if cachedTenantCode, err := s.redis.Get(ctx, workspaceSessionKey(user.ID)).Result(); err == nil {
			if normalizedTenantCode := normalizeTenantCode(cachedTenantCode); normalizedTenantCode != "" {
				tenantCode = normalizedTenantCode
			}
		}
	}
	if tenantCode == "" {
		resolvedTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
		if err != nil {
			return nil, err
		}
		tenantCode = resolvedTenantCode
	}

	tenant, err := ensureTenantExists(ctx, s.db, tenantCode)
	if err != nil {
		return nil, err
	}

	// 首次登录如果还没有会话工作空间，则把默认租户写入 Redis，后续页面读取保持一致。
	if err := persistCurrentTenantCode(ctx, s.redis, user.ID, tenant.TenantCode); err != nil {
		return nil, err
	}

	var role model.Role
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND code = ?", tenant.TenantCode, user.RoleCode).
		First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("当前工作空间未配置角色 %s", user.RoleCode)
		}

		return nil, fmt.Errorf("查询当前工作空间角色失败: %w", err)
	}

	return &AuthUser{
		ID:              user.ID,
		Username:        user.Username,
		DisplayName:     user.DisplayName,
		RoleCode:        user.RoleCode,
		Status:          user.Status,
		TenantCode:      tenant.TenantCode,
		WorkspaceName:   tenant.WorkspaceName,
		PermissionCodes: splitPermissionCodes(role.PermissionCodes),
	}, nil
}
