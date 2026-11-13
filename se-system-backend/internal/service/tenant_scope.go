package service

import (
	"context"
	"fmt"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type internalTenantContextKey struct{}

// withInternalTenant 负责为后台任务写入受控工作空间上下文，不接受外部请求参数直接调用。
func withInternalTenant(ctx context.Context, tenantCode string) context.Context {
	return context.WithValue(ctx, internalTenantContextKey{}, normalizeTenantCode(tenantCode))
}

// defaultTenantCode 用于缺少工作空间上下文时的兜底租户编码。
const defaultTenantCode = "sample-room-a"

// workspaceSessionKey 负责为当前用户会话生成工作空间缓存键。
func workspaceSessionKey(userID uint) string {
	return fmt.Sprintf("auth:workspace:%d", userID)
}

// resolveCurrentTenantCode 负责基于当前用户会话解析工作空间编码。
func resolveCurrentTenantCode(ctx context.Context, db *gorm.DB, redisClient *redis.Client) (string, error) {
	// 后台调度没有登录 Claims，优先使用服务层内部写入的工作空间上下文。
	if internalTenantCode, ok := ctx.Value(internalTenantContextKey{}).(string); ok {
		if normalized := normalizeTenantCode(internalTenantCode); normalized != "" {
			return normalized, nil
		}
	}
	if claims, ok := auth.ClaimsFromContext(ctx); ok && claims.UserID > 0 {
		// 主平台和子系统中间件已经校验过本次请求的最新会话，优先复用以避免重复查询。
		if sessionUser, exists := SessionUserFromContext(ctx); exists && sessionUser.ID == claims.UserID {
			if tenantCode := normalizeTenantCode(sessionUser.TenantCode); tenantCode != "" {
				return tenantCode, nil
			}
		}

		// 优先读取当前用户会话缓存的工作空间，避免继续依赖全局激活租户。
		if redisClient != nil {
			if tenantCode, err := redisClient.Get(ctx, workspaceSessionKey(claims.UserID)).Result(); err == nil {
				if normalized := normalizeTenantCode(tenantCode); normalized != "" {
					return normalized, nil
				}
			}
		}

		// 若当前会话尚未写入 Redis，则回退到用户默认工作空间。
		var user model.User
		if err := db.WithContext(ctx).
			Where("id = ?", claims.UserID).
			First(&user).Error; err == nil {
			if tenantCode := normalizeTenantCode(user.TenantCode); tenantCode != "" {
				return tenantCode, nil
			}
		}
	}

	// 对于未登录上下文或历史调用，保留旧租户兜底，避免非本轮链路被直接打断。
	var tenant model.Tenant
	if err := db.WithContext(ctx).
		Where("is_current = ?", true).
		First(&tenant).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return defaultTenantCode, nil
		}

		return "", fmt.Errorf("查询当前工作空间失败: %w", err)
	}

	tenantCode := normalizeTenantCode(tenant.TenantCode)
	if tenantCode == "" {
		return defaultTenantCode, nil
	}

	return tenantCode, nil
}

// resolveScopedTenantCode 负责校验显式传入的工作空间是否与当前用户会话一致。
func resolveScopedTenantCode(
	ctx context.Context,
	db *gorm.DB,
	redisClient *redis.Client,
	requestedTenantCode string,
) (string, error) {
	currentTenantCode, err := resolveCurrentTenantCode(ctx, db, redisClient)
	if err != nil {
		return "", err
	}

	normalizedRequested := normalizeTenantCode(requestedTenantCode)
	if normalizedRequested == "" {
		return currentTenantCode, nil
	}

	if normalizedRequested != currentTenantCode {
		return "", newAccessError("当前工作空间无权访问其它租户数据")
	}

	return currentTenantCode, nil
}

// ensureTenantExists 负责验证工作空间存在且可用。
func ensureTenantExists(ctx context.Context, db *gorm.DB, tenantCode string) (*model.Tenant, error) {
	var tenant model.Tenant
	if err := db.WithContext(ctx).
		Where("tenant_code = ?", normalizeTenantCode(tenantCode)).
		First(&tenant).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("工作空间不存在")
		}

		return nil, fmt.Errorf("查询工作空间失败: %w", err)
	}

	if tenant.Status != "active" {
		return nil, newAccessError("当前工作空间已停用，无法继续访问")
	}

	return &tenant, nil
}

// persistCurrentTenantCode 负责把当前用户会话工作空间写入 Redis，供后续接口统一读取。
func persistCurrentTenantCode(
	ctx context.Context,
	redisClient *redis.Client,
	userID uint,
	tenantCode string,
) error {
	if redisClient == nil || userID == 0 {
		return nil
	}

	if err := redisClient.Set(ctx, workspaceSessionKey(userID), normalizeTenantCode(tenantCode), 0).Err(); err != nil {
		return fmt.Errorf("写入当前工作空间会话失败: %w", err)
	}

	return nil
}
