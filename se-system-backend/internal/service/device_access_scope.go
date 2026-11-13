package service

import (
	"context"
	"fmt"
	"sort"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

const (
	deviceAccessLevelView    = "view"
	deviceAccessLevelControl = "control"
	deviceAccessLevelManage  = "manage"
)

type deviceAccessSubjectContextKey struct{}

type deviceAccessSubject struct {
	TargetType string
	TargetID   uint
}

// DeviceAccessScope 描述当前调用方可访问的设备范围；Restricted=false 表示具备全量管理授权。
type DeviceAccessScope struct {
	Restricted bool
	DeviceIDs  []uint
}

// withProjectDeviceAccess 负责为已由服务端验证的应用项目写入设备访问主体，禁止从外部请求头直接构造。
func withProjectDeviceAccess(ctx context.Context, projectID uint) context.Context {
	if projectID == 0 {
		return ctx
	}
	return context.WithValue(ctx, deviceAccessSubjectContextKey{}, deviceAccessSubject{
		TargetType: "project",
		TargetID:   projectID,
	})
}

// WithPublishedProjectAccess 负责为服务端已验证的公开发布写入工作空间和应用项目身份。
func WithPublishedProjectAccess(ctx context.Context, tenantCode string, projectID uint) context.Context {
	return withProjectDeviceAccess(withInternalTenant(ctx, tenantCode), projectID)
}

// ListDevicesForProject 负责按服务端已验证的应用项目策略返回设备列表。
func (s *DeviceService) ListDevicesForProject(
	ctx context.Context,
	projectID uint,
	query DeviceListQuery,
) (*DeviceListResult, error) {
	var project model.AppProject
	if err := s.db.WithContext(ctx).Where("id = ?", projectID).First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("应用项目不存在，无法读取设备范围")
		}
		return nil, fmt.Errorf("查询应用项目设备范围失败: %w", err)
	}
	projectContext := WithPublishedProjectAccess(ctx, project.TenantCode, project.ID)
	query.TenantCode = project.TenantCode
	return s.ListDevices(projectContext, query)
}

// ResolveDeviceAccessScope 负责把当前用户或应用的策略合并为指定访问级别的设备编号集合。
func (s *DeviceService) ResolveDeviceAccessScope(
	ctx context.Context,
	requiredLevel string,
) (*DeviceAccessScope, error) {
	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return nil, err
	}
	return s.resolveDeviceAccessScope(ctx, tenantCode, requiredLevel)
}

// ResolveDeviceAccessScopeForUser 负责为实时状态通道按最新用户身份重新计算设备范围。
func (s *DeviceService) ResolveDeviceAccessScopeForUser(
	ctx context.Context,
	tenantCode string,
	userID uint,
	requiredLevel string,
) (*DeviceAccessScope, error) {
	if userID == 0 {
		return nil, newAccessError("缺少设备访问用户身份")
	}
	userContext := auth.WithClaims(ctx, &auth.Claims{UserID: userID})
	return s.resolveDeviceAccessScope(userContext, normalizeTenantCode(tenantCode), requiredLevel)
}

// resolveDeviceAccessScope 负责执行角色权限与设备范围的双层校验。
func (s *DeviceService) resolveDeviceAccessScope(
	ctx context.Context,
	tenantCode string,
	requiredLevel string,
) (*DeviceAccessScope, error) {
	normalizedLevel := normalizeDeviceAccessLevel(requiredLevel)
	if normalizedLevel == "" {
		return nil, fmt.Errorf("设备访问级别不支持")
	}

	subject := deviceAccessSubject{}
	if current, ok := ctx.Value(deviceAccessSubjectContextKey{}).(deviceAccessSubject); ok {
		// 服务端验证后的应用项目主体优先，避免发布操作意外继承发布人的全量设备权限。
		subject = current
	} else if claims, ok := auth.ClaimsFromContext(ctx); ok && claims.UserID > 0 {
		if sessionUser, exists := SessionUserFromContext(ctx); exists && sessionUser.ID == claims.UserID && normalizeTenantCode(sessionUser.TenantCode) == tenantCode {
			// 会话中间件已读取最新账号和角色，服务层只复用本次请求结果，不跨请求缓存动态权限。
			if containsPermissionCode(sessionUser.PermissionCodes, "device.access.manage") {
				return &DeviceAccessScope{Restricted: false}, nil
			}
			subject = deviceAccessSubject{TargetType: "user", TargetID: sessionUser.ID}
		} else {
			var user model.User
			if err := s.db.WithContext(ctx).
				Where("id = ? AND tenant_code = ?", claims.UserID, tenantCode).
				First(&user).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return nil, newAccessError("当前登录用户不属于该工作空间")
				}
				return nil, fmt.Errorf("查询设备访问用户失败: %w", err)
			}
			if user.Status != "active" {
				return nil, newAccessError("当前登录用户已停用")
			}

			var role model.Role
			if err := s.db.WithContext(ctx).
				Where("tenant_code = ? AND code = ?", tenantCode, user.RoleCode).
				First(&role).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return nil, newAccessError("当前工作空间未配置登录用户角色")
				}
				return nil, fmt.Errorf("查询设备访问角色失败: %w", err)
			}
			if containsPermissionCode(splitPermissionCodes(role.PermissionCodes), "device.access.manage") {
				return &DeviceAccessScope{Restricted: false}, nil
			}
			subject = deviceAccessSubject{TargetType: "user", TargetID: user.ID}
		}
	} else {
		// 无外部身份的后台服务和既有内部测试保持全量范围；HTTP 入口仍由认证或发布记录校验负责。
		return &DeviceAccessScope{Restricted: false}, nil
	}

	if subject.TargetID == 0 || normalizeDeviceAccessTargetType(subject.TargetType) == "" {
		return nil, newAccessError("缺少有效的设备访问主体")
	}

	var policies []model.DeviceAccessPolicy
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND target_type = ? AND target_id = ?", tenantCode, subject.TargetType, subject.TargetID).
		Find(&policies).Error; err != nil {
		return nil, fmt.Errorf("查询设备访问范围失败: %w", err)
	}

	requiredRank := deviceAccessLevelRank(normalizedLevel)
	deviceSet := make(map[uint]struct{})
	for _, policy := range policies {
		if deviceAccessLevelRank(policy.AccessLevel) < requiredRank {
			continue
		}
		for _, deviceID := range splitUintIDs(policy.DeviceIDs) {
			deviceSet[deviceID] = struct{}{}
		}
	}

	deviceIDs := make([]uint, 0, len(deviceSet))
	for deviceID := range deviceSet {
		deviceIDs = append(deviceIDs, deviceID)
	}
	sort.Slice(deviceIDs, func(i, j int) bool { return deviceIDs[i] < deviceIDs[j] })
	return &DeviceAccessScope{Restricted: true, DeviceIDs: deviceIDs}, nil
}

// ensureDeviceAccess 负责确认指定设备位于当前调用方要求级别的授权范围内。
func (s *DeviceService) ensureDeviceAccess(
	ctx context.Context,
	tenantCode string,
	deviceID uint,
	requiredLevel string,
) error {
	scope, err := s.resolveDeviceAccessScope(ctx, tenantCode, requiredLevel)
	if err != nil {
		return err
	}
	if !scope.Restricted {
		return nil
	}
	for _, allowedID := range scope.DeviceIDs {
		if allowedID == deviceID {
			return nil
		}
	}
	return newAccessError("当前账号的设备访问策略不允许执行该操作")
}

// deviceAccessLevelRank 负责把访问级别转换为可比较的权限等级。
func deviceAccessLevelRank(level string) int {
	switch normalizeDeviceAccessLevel(level) {
	case deviceAccessLevelView:
		return 1
	case deviceAccessLevelControl:
		return 2
	case deviceAccessLevelManage:
		return 3
	default:
		return 0
	}
}

// containsPermissionCode 负责判断权限集合是否包含指定权限编码。
func containsPermissionCode(permissionCodes []string, expected string) bool {
	for _, permissionCode := range permissionCodes {
		if permissionCode == expected {
			return true
		}
	}
	return false
}
