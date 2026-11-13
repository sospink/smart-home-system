package middleware

import (
	"net/http"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/service"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
)

// CasbinMiddleware 负责基于当前工作空间中的最新角色权限执行接口访问控制。
func CasbinMiddleware(enforcer *casbin.Enforcer, authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get(ContextClaimsKey)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "未找到认证上下文",
			})
			return
		}

		claims, ok := value.(*auth.Claims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "认证上下文类型非法",
			})
			return
		}

		// 每次请求读取当前工作空间的最新角色权限，使角色编辑、工作空间切换和账号停用立即生效。
		sessionUser, err := authService.GetSessionUser(c.Request.Context(), claims.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "当前登录用户、角色或工作空间已失效，请重新登录",
			})
			return
		}
		// 后续服务层统一读取数据库中的最新角色，避免继续信任 Token 签发时的旧角色编码。
		claims.RoleCode = sessionUser.RoleCode
		requestContext := auth.WithClaims(c.Request.Context(), claims)
		requestContext = service.WithSessionUser(requestContext, sessionUser)
		c.Request = c.Request.WithContext(requestContext)
		SetAuditTenant(c, sessionUser.TenantCode)

		allowed := false
		for _, permissionCode := range sessionUser.PermissionCodes {
			permissionAllowed, enforceErr := enforcer.Enforce(permissionCode, c.Request.URL.Path, c.Request.Method)
			if enforceErr != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"message": "权限校验失败",
				})
				return
			}
			if permissionAllowed {
				allowed = true
				break
			}
		}

		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "当前角色无权访问该接口",
			})
			return
		}

		c.Next()
	}
}
