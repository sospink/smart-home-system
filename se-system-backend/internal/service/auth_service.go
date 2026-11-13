package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// OnlineIDESessionTicketTTL 负责限制在线 IDE 一次性登录票据的有效期。
const OnlineIDESessionTicketTTL = 2 * time.Minute

// OnlineIDEProxySessionTTL 负责限制平台同源 IDE 代理会话的有效期。
const OnlineIDEProxySessionTTL = 2 * time.Hour

var rotateRefreshTokenScript = redis.NewScript(`
local current = redis.call("GET", KEYS[1])
if not current then
  return 0
end
if current ~= ARGV[1] then
  return -1
end
redis.call("SET", KEYS[1], ARGV[2], "PX", ARGV[3])
return 1
`)

var revokeSessionScript = redis.NewScript(`
local current = redis.call("GET", KEYS[1])
local refreshRevoked = 0
if current and ARGV[1] ~= "" and current == ARGV[1] then
  redis.call("DEL", KEYS[1])
  refreshRevoked = 1
end
redis.call("SET", KEYS[2], "1", "PX", ARGV[2])
return refreshRevoked
`)

// AuthService 负责登录、刷新令牌等认证流程。
type AuthService struct {
	db         *gorm.DB
	redis      *redis.Client
	jwtManager *auth.JWTManager
}

// LogoutResult 描述当前主平台会话注销后的服务端处理结果。
type LogoutResult struct {
	RefreshTokenRevoked bool `json:"refresh_token_revoked"`
	AccessTokenRevoked  bool `json:"access_token_revoked"`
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

// OnlineIDEProxySession 描述平台后端代管的 code-server 会话。
type OnlineIDEProxySession struct {
	UserID         uint   `json:"user_id"`
	UpstreamCookie string `json:"upstream_cookie"`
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

	// 原子比较旧令牌后再写入新令牌，避免并发刷新让同一个旧令牌成功使用多次。
	if err := s.rotateRefreshToken(ctx, user.ID, refreshToken, tokenPair.RefreshToken); err != nil {
		return nil, err
	}

	return tokenPair, nil
}

// Logout 负责注销当前访问令牌并删除用户现行刷新令牌。
func (s *AuthService) Logout(
	ctx context.Context,
	userID uint,
	accessToken string,
	refreshToken string,
) (*LogoutResult, error) {
	if s.redis == nil {
		return nil, fmt.Errorf("认证会话存储未初始化")
	}

	claims, err := s.jwtManager.ParseAccessToken(strings.TrimSpace(accessToken))
	if err != nil {
		return nil, err
	}
	if claims.UserID == 0 || claims.UserID != userID {
		return nil, fmt.Errorf("访问令牌与当前登录用户不匹配")
	}
	if claims.ID == "" || claims.ExpiresAt == nil {
		return nil, fmt.Errorf("访问令牌缺少注销所需的有效期或唯一标识")
	}

	remainingTTL := time.Until(claims.ExpiresAt.Time)
	if remainingTTL <= 0 {
		return nil, fmt.Errorf("访问令牌已过期")
	}
	remainingTTLMilliseconds := remainingTTL.Milliseconds()
	if remainingTTLMilliseconds < 1 {
		remainingTTLMilliseconds = 1
	}

	// 仅在客户端提交的刷新令牌与 Redis 当前值一致时删除，避免旧浏览器退出误伤新登录会话。
	refreshRevoked, err := revokeSessionScript.Run(
		ctx,
		s.redis,
		[]string{s.refreshTokenKey(userID), s.accessTokenBlacklistKey(claims.ID)},
		strings.TrimSpace(refreshToken),
		strconv.FormatInt(remainingTTLMilliseconds, 10),
	).Int()
	if err != nil {
		return nil, fmt.Errorf("注销登录会话失败: %w", err)
	}

	return &LogoutResult{
		RefreshTokenRevoked: refreshRevoked == 1,
		AccessTokenRevoked:  true,
	}, nil
}

// CreateOnlineIDESessionTicket 负责签发短时、一次性的在线 IDE 登录票据。
func (s *AuthService) CreateOnlineIDESessionTicket(ctx context.Context, userID uint) (string, error) {
	if userID == 0 {
		return "", fmt.Errorf("缺少当前登录用户，无法签发在线 IDE 登录票据")
	}
	if s.redis == nil {
		return "", fmt.Errorf("在线 IDE 登录票据存储未初始化")
	}
	if _, err := s.GetSessionUser(ctx, userID); err != nil {
		return "", err
	}

	// UUID 只在短时票据有效期内存在 Redis，消费后立即删除。
	for range 3 {
		ticket := uuid.NewString()
		created, err := s.redis.SetNX(
			ctx,
			s.onlineIDESessionTicketKey(ticket),
			strconv.FormatUint(uint64(userID), 10),
			OnlineIDESessionTicketTTL,
		).Result()
		if err != nil {
			return "", fmt.Errorf("写入在线 IDE 登录票据失败: %w", err)
		}
		if created {
			return ticket, nil
		}
	}

	return "", fmt.Errorf("生成在线 IDE 登录票据失败，请重试")
}

// ConsumeOnlineIDESessionTicket 负责原子消费在线 IDE 登录票据并校验用户状态。
func (s *AuthService) ConsumeOnlineIDESessionTicket(ctx context.Context, ticket string) (*AuthUser, error) {
	normalizedTicket := strings.TrimSpace(ticket)
	if normalizedTicket == "" {
		return nil, fmt.Errorf("在线 IDE 登录票据不能为空")
	}
	if s.redis == nil {
		return nil, fmt.Errorf("在线 IDE 登录票据存储未初始化")
	}

	userIDText, err := s.redis.GetDel(ctx, s.onlineIDESessionTicketKey(normalizedTicket)).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("在线 IDE 登录票据已失效或已使用")
		}
		return nil, fmt.Errorf("消费在线 IDE 登录票据失败: %w", err)
	}
	userID, err := strconv.ParseUint(userIDText, 10, 64)
	if err != nil || userID == 0 {
		return nil, fmt.Errorf("在线 IDE 登录票据关联用户非法")
	}

	return s.GetSessionUser(ctx, uint(userID))
}

// CreateOnlineIDEProxySession 负责保存后端代管的 code-server 会话，避免向浏览器暴露上游凭据。
func (s *AuthService) CreateOnlineIDEProxySession(
	ctx context.Context,
	userID uint,
	upstreamCookie string,
) (string, error) {
	if userID == 0 || strings.TrimSpace(upstreamCookie) == "" {
		return "", fmt.Errorf("在线 IDE 上游会话参数非法")
	}
	if s.redis == nil {
		return "", fmt.Errorf("在线 IDE 代理会话存储未初始化")
	}

	payload, err := json.Marshal(OnlineIDEProxySession{
		UserID:         userID,
		UpstreamCookie: upstreamCookie,
	})
	if err != nil {
		return "", fmt.Errorf("序列化在线 IDE 代理会话失败: %w", err)
	}

	for range 3 {
		sessionID := uuid.NewString()
		created, err := s.redis.SetNX(
			ctx,
			s.onlineIDEProxySessionKey(sessionID),
			payload,
			OnlineIDEProxySessionTTL,
		).Result()
		if err != nil {
			return "", fmt.Errorf("写入在线 IDE 代理会话失败: %w", err)
		}
		if created {
			return sessionID, nil
		}
	}

	return "", fmt.Errorf("生成在线 IDE 代理会话失败，请重试")
}

// GetOnlineIDEProxySession 负责读取平台后端代管的 code-server 会话。
func (s *AuthService) GetOnlineIDEProxySession(ctx context.Context, sessionID string) (*OnlineIDEProxySession, error) {
	normalizedSessionID := strings.TrimSpace(sessionID)
	if normalizedSessionID == "" {
		return nil, fmt.Errorf("在线 IDE 代理会话不能为空")
	}
	if s.redis == nil {
		return nil, fmt.Errorf("在线 IDE 代理会话存储未初始化")
	}

	payload, err := s.redis.Get(ctx, s.onlineIDEProxySessionKey(normalizedSessionID)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("在线 IDE 代理会话已失效")
		}
		return nil, fmt.Errorf("读取在线 IDE 代理会话失败: %w", err)
	}

	var session OnlineIDEProxySession
	if err := json.Unmarshal(payload, &session); err != nil {
		return nil, fmt.Errorf("解析在线 IDE 代理会话失败: %w", err)
	}
	if session.UserID == 0 || strings.TrimSpace(session.UpstreamCookie) == "" {
		return nil, fmt.Errorf("在线 IDE 代理会话非法")
	}

	return &session, nil
}

// DeleteOnlineIDEProxySession 负责删除已退出或失效的在线 IDE 代理会话。
func (s *AuthService) DeleteOnlineIDEProxySession(ctx context.Context, sessionID string) error {
	if s.redis == nil || strings.TrimSpace(sessionID) == "" {
		return nil
	}
	if err := s.redis.Del(ctx, s.onlineIDEProxySessionKey(strings.TrimSpace(sessionID))).Err(); err != nil {
		return fmt.Errorf("删除在线 IDE 代理会话失败: %w", err)
	}
	return nil
}

// ParseAccessToken 负责解析访问令牌并检查服务端注销黑名单，供全部鉴权入口复用。
func (s *AuthService) ParseAccessToken(ctx context.Context, token string) (*auth.Claims, error) {
	claims, err := s.jwtManager.ParseAccessToken(token)
	if err != nil {
		return nil, err
	}
	if s.redis == nil || claims.ID == "" {
		return claims, nil
	}

	revoked, err := s.redis.Exists(ctx, s.accessTokenBlacklistKey(claims.ID)).Result()
	if err != nil {
		return nil, fmt.Errorf("校验访问令牌注销状态失败: %w", err)
	}
	if revoked > 0 {
		return nil, fmt.Errorf("访问令牌已注销")
	}
	return claims, nil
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
	if user.Status != "active" {
		return nil, fmt.Errorf("当前用户已被停用")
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

// rotateRefreshToken 负责以比较并替换方式原子轮换刷新令牌。
func (s *AuthService) rotateRefreshToken(
	ctx context.Context,
	userID uint,
	oldRefreshToken string,
	newRefreshToken string,
) error {
	if s.redis == nil {
		return fmt.Errorf("刷新令牌存储未初始化")
	}

	result, err := rotateRefreshTokenScript.Run(
		ctx,
		s.redis,
		[]string{s.refreshTokenKey(userID)},
		oldRefreshToken,
		newRefreshToken,
		strconv.FormatInt(s.jwtManager.RefreshTTL().Milliseconds(), 10),
	).Int()
	if err != nil {
		return fmt.Errorf("轮换刷新令牌失败: %w", err)
	}

	switch result {
	case 1:
		return nil
	case 0:
		return fmt.Errorf("刷新令牌已失效")
	default:
		return fmt.Errorf("刷新令牌不匹配")
	}
}

// refreshTokenKey 负责生成刷新令牌的 Redis Key。
func (s *AuthService) refreshTokenKey(userID uint) string {
	return fmt.Sprintf("auth:refresh:%d", userID)
}

// accessTokenBlacklistKey 负责生成已注销访问令牌的 Redis Key。
func (s *AuthService) accessTokenBlacklistKey(tokenID string) string {
	return "auth:access-blacklist:" + strings.TrimSpace(tokenID)
}

// onlineIDESessionTicketKey 负责生成在线 IDE 一次性票据的 Redis Key。
func (s *AuthService) onlineIDESessionTicketKey(ticket string) string {
	return "auth:ide-ticket:" + ticket
}

// onlineIDEProxySessionKey 负责生成在线 IDE 同源代理会话的 Redis Key。
func (s *AuthService) onlineIDEProxySessionKey(sessionID string) string {
	return "auth:ide-proxy:" + sessionID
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
