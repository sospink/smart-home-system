package middleware

import (
	"net/http"

	"smart-home-system/se-system-backend/internal/auth"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
)

// CasbinMiddleware 负责基于角色编码执行接口访问控制。
func CasbinMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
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

		allowed, err := enforcer.Enforce(claims.RoleCode, c.Request.URL.Path, c.Request.Method)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"message": "权限校验失败",
			})
			return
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
