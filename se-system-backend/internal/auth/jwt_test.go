package auth

import (
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/config"
)

// TestGenerateTokenPairCreatesUniqueTokenIDs 验证同一秒连续签发也会生成不同令牌，确保刷新令牌可以真实轮换。
func TestGenerateTokenPairCreatesUniqueTokenIDs(t *testing.T) {
	manager := NewJWTManager(config.JWTConfig{
		Secret:     "jwt-unique-token-test-secret",
		Issuer:     "jwt-unique-token-test",
		AccessTTL:  time.Hour,
		RefreshTTL: 24 * time.Hour,
	})

	firstPair, err := manager.GenerateTokenPair(1, "developer", "developer")
	if err != nil {
		t.Fatalf("首次签发令牌失败: %v", err)
	}
	secondPair, err := manager.GenerateTokenPair(1, "developer", "developer")
	if err != nil {
		t.Fatalf("再次签发令牌失败: %v", err)
	}

	if firstPair.AccessToken == secondPair.AccessToken {
		t.Fatal("同一秒连续签发的访问令牌不应相同")
	}
	if firstPair.RefreshToken == secondPair.RefreshToken {
		t.Fatal("同一秒连续签发的刷新令牌不应相同")
	}

	firstAccessClaims, err := manager.ParseAccessToken(firstPair.AccessToken)
	if err != nil {
		t.Fatalf("解析首次访问令牌失败: %v", err)
	}
	secondAccessClaims, err := manager.ParseAccessToken(secondPair.AccessToken)
	if err != nil {
		t.Fatalf("解析再次访问令牌失败: %v", err)
	}
	if firstAccessClaims.ID == "" || secondAccessClaims.ID == "" {
		t.Fatal("访问令牌必须包含唯一 jti")
	}
	if firstAccessClaims.ID == secondAccessClaims.ID {
		t.Fatal("连续签发的访问令牌 jti 不应相同")
	}

	firstRefreshClaims, err := manager.ParseRefreshToken(firstPair.RefreshToken)
	if err != nil {
		t.Fatalf("解析首次刷新令牌失败: %v", err)
	}
	secondRefreshClaims, err := manager.ParseRefreshToken(secondPair.RefreshToken)
	if err != nil {
		t.Fatalf("解析再次刷新令牌失败: %v", err)
	}
	if firstRefreshClaims.ID == "" || secondRefreshClaims.ID == "" {
		t.Fatal("刷新令牌必须包含唯一 jti")
	}
	if firstRefreshClaims.ID == secondRefreshClaims.ID {
		t.Fatal("连续签发的刷新令牌 jti 不应相同")
	}
}
