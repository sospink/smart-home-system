package service

import (
	"context"
	"fmt"
	"strings"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

// resolveAppOperatorName 负责从可信登录身份解析应用管理操作人，避免客户端伪造创建人或发布人。
func resolveAppOperatorName(
	ctx context.Context,
	db *gorm.DB,
	tenantCode string,
	fallback string,
) (string, error) {
	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok || claims.UserID == 0 {
		// 后台任务和服务测试没有登录身份时，保留调用方提供的明确操作人。
		return normalizeProjectOwner(fallback), nil
	}

	var user model.User
	if err := db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", claims.UserID, tenantCode).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", newAccessError("当前登录用户不属于该工作空间")
		}
		return "", fmt.Errorf("查询应用管理操作人失败: %w", err)
	}
	if user.Status != "active" {
		return "", newAccessError("当前登录用户已停用")
	}

	if displayName := strings.TrimSpace(user.DisplayName); displayName != "" {
		return displayName, nil
	}
	return normalizeProjectOwner(user.Username), nil
}

// ensureProjectInTenant 负责校验目标应用项目属于当前工作空间。
func ensureProjectInTenant(ctx context.Context, db *gorm.DB, tenantCode string, projectID uint) error {
	var project model.AppProject
	if err := db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, tenantCode).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return newAccessError("当前工作空间下未找到目标应用项目")
		}

		return fmt.Errorf("查询应用项目失败: %w", err)
	}

	return nil
}

// ensureVersionSnapshotHasSchema 负责确认版本快照包含可发布的低代码 Schema。
func ensureVersionSnapshotHasSchema(version model.AppProjectVersion) error {
	snapshot, err := parseProjectVersionSnapshot(version.Snapshot)
	if err != nil {
		return err
	}
	if snapshot.LowCodePage == nil || strings.TrimSpace(snapshot.LowCodePage.SchemaJSON) == "" {
		return fmt.Errorf("应用版本缺少低代码 Schema，请先保存页面后重新创建版本")
	}

	return nil
}
