package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/middleware"
	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/service"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type sessionResponseBody struct {
	Message string           `json:"message"`
	Data    service.AuthUser `json:"data"`
}

func setupSessionRouteTest(t *testing.T, permissionCodes string) (*gin.Engine, *gorm.DB, model.User, string) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开当前会话测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Tenant{}, &model.Role{}, &model.User{}); err != nil {
		t.Fatalf("迁移当前会话测试表失败: %v", err)
	}

	tenant := model.Tenant{
		TenantCode:    "session-room",
		Name:          "会话项目组",
		WorkspaceName: "会话工作空间",
		Status:        "active",
		OwnerName:     "会话管理员",
	}
	role := model.Role{
		TenantCode:      tenant.TenantCode,
		Code:            "operator",
		Name:            "操作员",
		PermissionCodes: permissionCodes,
	}
	user := model.User{
		Username:     "session-operator",
		DisplayName:  "会话操作员",
		PasswordHash: "test",
		RoleCode:     role.Code,
		TenantCode:   tenant.TenantCode,
		Status:       "active",
	}
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatalf("写入当前会话测试工作空间失败: %v", err)
	}
	if err := db.Create(&role).Error; err != nil {
		t.Fatalf("写入当前会话测试角色失败: %v", err)
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("写入当前会话测试用户失败: %v", err)
	}

	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret:     "session-route-test-secret",
		Issuer:     "session-route-test",
		AccessTTL:  time.Hour,
		RefreshTTL: 24 * time.Hour,
	})
	tokenPair, err := jwtManager.GenerateTokenPair(user.ID, user.Username, user.RoleCode)
	if err != nil {
		t.Fatalf("签发当前会话测试令牌失败: %v", err)
	}
	authService := service.NewAuthService(db, nil, jwtManager)
	handler := &apiHandler{services: Services{Auth: authService}}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/auth/session", middleware.AuthMiddleware(authService), handler.getSession)
	router.GET("/api/v1/ws/device-status", handler.connectDeviceStatusStream)

	return router, db, user, tokenPair.AccessToken
}

func performSessionRequest(router *gin.Engine, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestGetSessionReturnsLatestRolePermissionsWithExistingToken(t *testing.T) {
	router, db, _, accessToken := setupSessionRouteTest(t, "device.view")

	firstRecorder := performSessionRequest(router, accessToken)
	if firstRecorder.Code != http.StatusOK {
		t.Fatalf("首次查询当前会话状态 = %d，期望 %d，响应 %s", firstRecorder.Code, http.StatusOK, firstRecorder.Body.String())
	}

	if err := db.Model(&model.Role{}).
		Where("tenant_code = ? AND code = ?", "session-room", "operator").
		Update("permission_codes", "audit.view,user.manage").Error; err != nil {
		t.Fatalf("更新当前会话测试角色权限失败: %v", err)
	}

	secondRecorder := performSessionRequest(router, accessToken)
	if secondRecorder.Code != http.StatusOK {
		t.Fatalf("权限更新后查询当前会话状态 = %d，期望 %d，响应 %s", secondRecorder.Code, http.StatusOK, secondRecorder.Body.String())
	}
	var body sessionResponseBody
	if err := json.Unmarshal(secondRecorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("解析当前会话响应失败: %v", err)
	}
	if len(body.Data.PermissionCodes) != 2 || body.Data.PermissionCodes[0] != "audit.view" || body.Data.PermissionCodes[1] != "user.manage" {
		t.Errorf("权限更新后的当前会话权限 = %v，期望 [audit.view user.manage]", body.Data.PermissionCodes)
	}
}

func TestGetSessionRejectsMissingTokenAndDisabledUser(t *testing.T) {
	router, db, user, accessToken := setupSessionRouteTest(t, "device.view")

	if recorder := performSessionRequest(router, ""); recorder.Code != http.StatusUnauthorized {
		t.Errorf("缺少令牌时当前会话状态 = %d，期望 %d", recorder.Code, http.StatusUnauthorized)
	}
	if err := db.Model(&model.User{}).Where("id = ?", user.ID).Update("status", "disabled").Error; err != nil {
		t.Fatalf("停用当前会话测试用户失败: %v", err)
	}
	if recorder := performSessionRequest(router, accessToken); recorder.Code != http.StatusUnauthorized {
		t.Errorf("停用用户持旧令牌查询当前会话状态 = %d，期望 %d", recorder.Code, http.StatusUnauthorized)
	}
}

// TestLogoutRouteRevokesCurrentAccessToken 验证主平台注销路由会立刻拒绝旧访问令牌。
func TestLogoutRouteRevokesCurrentAccessToken(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开注销路由测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Tenant{}, &model.Role{}, &model.User{}); err != nil {
		t.Fatalf("迁移注销路由测试数据表失败: %v", err)
	}
	tenant := model.Tenant{TenantCode: "logout-route-room", Name: "注销路由", WorkspaceName: "注销路由工作空间", Status: "active"}
	role := model.Role{TenantCode: tenant.TenantCode, Code: "admin", Name: "管理员", PermissionCodes: "device.view"}
	user := model.User{Username: "logout-route-user", DisplayName: "注销路由用户", PasswordHash: "test", RoleCode: role.Code, TenantCode: tenant.TenantCode, Status: "active"}
	for _, record := range []any{&tenant, &role, &user} {
		if err := db.Create(record).Error; err != nil {
			t.Fatalf("写入注销路由测试数据失败: %v", err)
		}
	}

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret: "logout-route-test-secret", Issuer: "logout-route-test",
		AccessTTL: time.Hour, RefreshTTL: 24 * time.Hour,
	})
	tokenPair, err := jwtManager.GenerateTokenPair(user.ID, user.Username, user.RoleCode)
	if err != nil {
		t.Fatalf("签发注销路由测试令牌失败: %v", err)
	}
	if err := redisClient.Set(context.Background(), "auth:refresh:"+strconv.FormatUint(uint64(user.ID), 10), tokenPair.RefreshToken, 24*time.Hour).Err(); err != nil {
		t.Fatalf("写入注销路由刷新令牌失败: %v", err)
	}

	authService := service.NewAuthService(db, redisClient, jwtManager)
	handler := &apiHandler{services: Services{Auth: authService}}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	authMiddleware := middleware.AuthMiddleware(authService)
	router.POST("/api/v1/auth/logout", authMiddleware, handler.logout)
	router.GET("/api/v1/auth/session", authMiddleware, handler.getSession)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewBufferString(`{"refresh_token":"`+tokenPair.RefreshToken+`"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+tokenPair.AccessToken)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("注销路由状态 = %d，期望 %d，响应 %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if sessionRecorder := performSessionRequest(router, tokenPair.AccessToken); sessionRecorder.Code != http.StatusUnauthorized {
		t.Fatalf("注销后旧访问令牌状态 = %d，期望 %d", sessionRecorder.Code, http.StatusUnauthorized)
	}
}

func TestDeviceStatusStreamRejectsRoleWithoutDevicePermission(t *testing.T) {
	router, _, _, accessToken := setupSessionRouteTest(t, "audit.view")
	request := httptest.NewRequest(http.MethodGet, "/api/v1/ws/device-status?token="+url.QueryEscape(accessToken), nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("缺少设备权限时状态流响应 = %d，期望 %d，响应 %s", recorder.Code, http.StatusForbidden, recorder.Body.String())
	}
}

func TestContainsAnyPermission(t *testing.T) {
	tests := []struct {
		name        string
		permissions []string
		expected    []string
		want        bool
	}{
		{name: "具备查看权限", permissions: []string{"device.view"}, expected: []string{"device.manage", "device.view"}, want: true},
		{name: "具备管理权限", permissions: []string{"device.manage"}, expected: []string{"device.manage", "device.view"}, want: true},
		{name: "无设备权限", permissions: []string{"audit.view"}, expected: []string{"device.manage", "device.view"}, want: false},
		{name: "权限集合为空", permissions: nil, expected: []string{"device.view"}, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := containsAnyPermission(test.permissions, test.expected...); got != test.want {
				t.Errorf("containsAnyPermission(%v, %v) = %v，期望 %v", test.permissions, test.expected, got, test.want)
			}
		})
	}
}
