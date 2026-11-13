package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/alicebob/miniredis/v2"
	"github.com/glebarez/sqlite"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestAuthLogoutRevokesAccessAndRefreshTokens 验证退出登录会同时撤销访问令牌和刷新令牌。
func TestAuthLogoutRevokesAccessAndRefreshTokens(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:auth-logout?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开注销测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Tenant{}, &model.Role{}, &model.User{}); err != nil {
		t.Fatalf("迁移注销测试数据表失败: %v", err)
	}

	passwordHash, err := auth.HashPassword("logout-test-password")
	if err != nil {
		t.Fatalf("生成注销测试密码失败: %v", err)
	}
	tenant := model.Tenant{TenantCode: "logout-room", Name: "注销测试", WorkspaceName: "注销测试工作空间", Status: "active"}
	role := model.Role{TenantCode: tenant.TenantCode, Code: "admin", Name: "管理员", PermissionCodes: "device.view"}
	user := model.User{Username: "logout-user", DisplayName: "注销测试用户", PasswordHash: passwordHash, RoleCode: role.Code, TenantCode: tenant.TenantCode, Status: "active"}
	for _, record := range []any{&tenant, &role, &user} {
		if err := db.Create(record).Error; err != nil {
			t.Fatalf("写入注销测试数据失败: %v", err)
		}
	}

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })

	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret: "auth-logout-test-secret", Issuer: "auth-logout-test",
		AccessTTL: time.Hour, RefreshTTL: 24 * time.Hour,
	})
	service := NewAuthService(db, redisClient, jwtManager)
	ctx := context.Background()
	tokenPair, authUser, err := service.Login(ctx, user.Username, "logout-test-password")
	if err != nil {
		t.Fatalf("登录注销测试用户失败: %v", err)
	}
	if _, err := service.ParseAccessToken(ctx, tokenPair.AccessToken); err != nil {
		t.Fatalf("注销前访问令牌校验失败: %v", err)
	}

	result, err := service.Logout(ctx, authUser.ID, tokenPair.AccessToken, tokenPair.RefreshToken)
	if err != nil {
		t.Fatalf("注销登录会话失败: %v", err)
	}
	if !result.AccessTokenRevoked || !result.RefreshTokenRevoked {
		t.Fatalf("注销结果 = %+v，期望访问和刷新令牌均撤销", result)
	}
	if _, err := service.ParseAccessToken(ctx, tokenPair.AccessToken); err == nil || !strings.Contains(err.Error(), "已注销") {
		t.Fatalf("注销后访问令牌校验错误 = %v，期望已注销", err)
	}
	if _, err := service.Refresh(ctx, tokenPair.RefreshToken); err == nil || !strings.Contains(err.Error(), "已失效") {
		t.Fatalf("注销后刷新令牌错误 = %v，期望已失效", err)
	}
}
