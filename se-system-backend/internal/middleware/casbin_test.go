package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/service"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupDynamicPermissionTest(t *testing.T) (*gin.Engine, *gorm.DB, model.User, model.User) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupDynamicPermissionTest() 打开数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Tenant{}, &model.Role{}, &model.User{}); err != nil {
		t.Fatalf("setupDynamicPermissionTest() 执行迁移失败: %v", err)
	}

	if err := db.Create(&[]model.Tenant{
		{TenantCode: "workspace-a", Name: "工作空间A", WorkspaceName: "工作空间A", Status: "active", OwnerName: "管理员A"},
		{TenantCode: "workspace-b", Name: "工作空间B", WorkspaceName: "工作空间B", Status: "active", OwnerName: "管理员B"},
	}).Error; err != nil {
		t.Fatalf("setupDynamicPermissionTest() 写入工作空间失败: %v", err)
	}
	if err := db.Create(&[]model.Role{
		{TenantCode: "workspace-a", Code: "operator", Name: "操作员A", PermissionCodes: "device.view"},
		{TenantCode: "workspace-b", Code: "operator", Name: "操作员B", PermissionCodes: "device.view"},
	}).Error; err != nil {
		t.Fatalf("setupDynamicPermissionTest() 写入角色失败: %v", err)
	}

	userA := model.User{Username: "operator-a", DisplayName: "操作员A", PasswordHash: "test", RoleCode: "operator", TenantCode: "workspace-a", Status: "active"}
	userB := model.User{Username: "operator-b", DisplayName: "操作员B", PasswordHash: "test", RoleCode: "operator", TenantCode: "workspace-b", Status: "active"}
	if err := db.Create(&[]*model.User{&userA, &userB}).Error; err != nil {
		t.Fatalf("setupDynamicPermissionTest() 写入用户失败: %v", err)
	}

	enforcer, err := casbin.NewEnforcer("../../configs/rbac_model.conf")
	if err != nil {
		t.Fatalf("setupDynamicPermissionTest() 创建权限执行器失败: %v", err)
	}
	if _, err := enforcer.AddPolicy("device.view", "/api/v1/devices", "GET"); err != nil {
		t.Fatalf("setupDynamicPermissionTest() 写入设备查看策略失败: %v", err)
	}
	if _, err := enforcer.AddPolicy("audit.view", "/api/v1/audit/logs", "GET"); err != nil {
		t.Fatalf("setupDynamicPermissionTest() 写入审计查看策略失败: %v", err)
	}

	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret:     "dynamic-permission-test-secret",
		Issuer:     "dynamic-permission-test",
		AccessTTL:  2,
		RefreshTTL: 2,
	})
	authService := service.NewAuthService(db, nil, jwtManager)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		claims, ok := c.Request.Context().Value(testClaimsContextKey{}).(*auth.Claims)
		if ok {
			c.Set(ContextClaimsKey, claims)
			c.Request = c.Request.WithContext(auth.WithClaims(c.Request.Context(), claims))
		}
		c.Next()
	}, CasbinMiddleware(enforcer, authService))
	router.GET("/api/v1/devices", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/api/v1/audit/logs", func(c *gin.Context) { c.Status(http.StatusOK) })

	return router, db, userA, userB
}

type testClaimsContextKey struct{}

func performPermissionRequest(router *gin.Engine, user model.User, path string) int {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	claims := &auth.Claims{UserID: user.ID, Username: user.Username, RoleCode: user.RoleCode, TokenUse: "access"}
	request = request.WithContext(context.WithValue(request.Context(), testClaimsContextKey{}, claims))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestCasbinMiddlewareUsesLatestWorkspaceRolePermissions(t *testing.T) {
	router, db, userA, userB := setupDynamicPermissionTest(t)

	if got := performPermissionRequest(router, userA, "/api/v1/devices"); got != http.StatusOK {
		t.Errorf("device request before role update status = %d, want %d", got, http.StatusOK)
	}
	if got := performPermissionRequest(router, userA, "/api/v1/audit/logs"); got != http.StatusForbidden {
		t.Errorf("audit request before role update status = %d, want %d", got, http.StatusForbidden)
	}

	if err := db.Model(&model.Role{}).
		Where("tenant_code = ? AND code = ?", "workspace-a", "operator").
		Update("permission_codes", "audit.view").Error; err != nil {
		t.Fatalf("Update(workspace-a role permissions) error = %v, want nil", err)
	}

	if got := performPermissionRequest(router, userA, "/api/v1/devices"); got != http.StatusForbidden {
		t.Errorf("device request after role update status = %d, want %d", got, http.StatusForbidden)
	}
	if got := performPermissionRequest(router, userA, "/api/v1/audit/logs"); got != http.StatusOK {
		t.Errorf("audit request after role update status = %d, want %d", got, http.StatusOK)
	}
	if got := performPermissionRequest(router, userB, "/api/v1/devices"); got != http.StatusOK {
		t.Errorf("other workspace device request after role update status = %d, want %d", got, http.StatusOK)
	}
}

func TestCasbinMiddlewareRejectsDisabledUserWithExistingClaims(t *testing.T) {
	router, db, userA, _ := setupDynamicPermissionTest(t)
	if err := db.Model(&model.User{}).Where("id = ?", userA.ID).Update("status", "disabled").Error; err != nil {
		t.Fatalf("Update(user status) error = %v, want nil", err)
	}

	if got := performPermissionRequest(router, userA, "/api/v1/devices"); got != http.StatusUnauthorized {
		t.Errorf("disabled user request status = %d, want %d", got, http.StatusUnauthorized)
	}
}
