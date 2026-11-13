package auth

import (
	"fmt"
	"time"

	"smart-home-system/se-system-backend/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TokenPair 描述访问令牌与刷新令牌的输出结果。
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Claims 描述系统访问令牌中的业务字段。
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	RoleCode string `json:"role_code"`
	TokenUse string `json:"token_use"`
	jwt.RegisteredClaims
}

// JWTManager 负责统一签发与解析访问令牌。
type JWTManager struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewJWTManager 负责创建 JWT 管理器。
func NewJWTManager(cfg config.JWTConfig) *JWTManager {
	return &JWTManager{
		secret:     []byte(cfg.Secret),
		issuer:     cfg.Issuer,
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}
}

// GenerateTokenPair 负责为指定用户生成访问令牌与刷新令牌。
func (m *JWTManager) GenerateTokenPair(
	userID uint,
	username string,
	roleCode string,
) (*TokenPair, error) {
	accessToken, err := m.generateToken(
		userID,
		username,
		roleCode,
		"access",
		m.accessTTL,
	)
	if err != nil {
		return nil, err
	}

	refreshToken, err := m.generateToken(
		userID,
		username,
		roleCode,
		"refresh",
		m.refreshTTL,
	)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(m.accessTTL.Seconds()),
	}, nil
}

// ParseAccessToken 负责解析并校验访问令牌。
func (m *JWTManager) ParseAccessToken(tokenString string) (*Claims, error) {
	return m.parseToken(tokenString, "access")
}

// ParseRefreshToken 负责解析并校验刷新令牌。
func (m *JWTManager) ParseRefreshToken(tokenString string) (*Claims, error) {
	return m.parseToken(tokenString, "refresh")
}

// RefreshTTL 返回刷新令牌有效期，供 Redis 存储 TTL 使用。
func (m *JWTManager) RefreshTTL() time.Duration {
	return m.refreshTTL
}

// generateToken 负责构建并签发指定用途的 JWT。
func (m *JWTManager) generateToken(
	userID uint,
	username string,
	roleCode string,
	tokenUse string,
	ttl time.Duration,
) (string, error) {
	now := time.Now()

	claims := &Claims{
		UserID:   userID,
		Username: username,
		RoleCode: roleCode,
		TokenUse: tokenUse,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   username,
			ID:        uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("签发 JWT 失败: %w", err)
	}

	return tokenString, nil
}

// parseToken 负责解析并校验指定用途的令牌。
func (m *JWTManager) parseToken(tokenString string, expectedUse string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			return m.secret, nil
		},
		jwt.WithIssuer(m.issuer),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, fmt.Errorf("解析 JWT 失败: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("JWT Claims 非法")
	}

	if claims.TokenUse != expectedUse {
		return nil, fmt.Errorf("JWT 用途不匹配")
	}

	return claims, nil
}
