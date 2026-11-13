package middleware

import (
	"net/http"
	"strings"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	// ContextClaimsKey 用于在 Gin 上下文中存储解析后的 JWT Claims。
	ContextClaimsKey = "auth_claims"
)

// AuthMiddleware 负责校验访问令牌并把 Claims 注入上下文。
func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := strings.TrimSpace(c.GetHeader("Authorization"))
		if authorization == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "缺少 Authorization 头",
			})
			return
		}

		parts := strings.SplitN(authorization, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Authorization 格式非法",
			})
			return
		}

		claims, err := authService.ParseAccessToken(c.Request.Context(), parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": err.Error(),
			})
			return
		}

		c.Set(ContextClaimsKey, claims)
		c.Request = c.Request.WithContext(auth.WithClaims(c.Request.Context(), claims))
		c.Next()
	}
}
