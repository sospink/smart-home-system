package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupAuditMiddlewareTest 负责创建审计中间件测试所需的内存数据库和路由。
func setupAuditMiddlewareTest(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupAuditMiddlewareTest() 打开数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.AuditLog{}); err != nil {
		t.Fatalf("setupAuditMiddlewareTest() 执行迁移失败: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(AuditMiddleware(service.NewAuditService(db, nil)))
	router.POST("/api/goview/datasources/query", func(c *gin.Context) {
		// GoView 编辑态和发布态查询均属于高频轮询，成功请求跳过审计，失败请求仍留痕。
		SkipSuccessfulAudit(c)
		switch c.GetHeader("X-Test-Scenario") {
		case "published-success":
			SetAuditResponse(c, 200, "")
			c.JSON(http.StatusOK, gin.H{"code": 200})
		case "published-failure":
			SetAuditResponse(c, 400, "GoView 业务失败 400 | 测试数据源不存在")
			c.JSON(http.StatusOK, gin.H{"code": 400})
		case "edit-failure":
			SetAuditResponse(c, 403, "GoView 业务失败 403 | 当前项目无访问权限")
			c.JSON(http.StatusOK, gin.H{"code": 403})
		default:
			SetAuditResponse(c, 200, "")
			c.JSON(http.StatusOK, gin.H{"code": 200})
		}
	})
	router.POST("/api/v1/auth/login", func(c *gin.Context) {
		// 模拟登录处理器只在凭据校验成功后写入服务端可信工作空间。
		if c.GetHeader("X-Test-Scenario") == "login-success" {
			SetAuditTenant(c, "sample-room-b")
		}
		c.JSON(http.StatusOK, gin.H{"message": "测试登录完成"})
	})

	return router, db
}

// performAuditLoginRequest 负责验证客户端租户头不会覆盖服务端可信工作空间。
func performAuditLoginRequest(t *testing.T, router *gin.Engine, scenario string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	request.Header.Set("X-Test-Scenario", scenario)
	request.Header.Set("X-Workspace-ID", "client-forged-workspace")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/login (%s) status = %d, want %d", scenario, recorder.Code, http.StatusOK)
	}
}

// performAuditMiddlewareRequest 负责发送指定测试场景的数据源查询请求。
func performAuditMiddlewareRequest(t *testing.T, router *gin.Engine, scenario string) {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/goview/datasources/query", nil)
	request.Header.Set("X-Test-Scenario", scenario)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST /api/goview/datasources/query (%s) status = %d, want %d", scenario, recorder.Code, http.StatusOK)
	}
}

func TestAuditMiddlewareSkipsSuccessfulGoviewPollingAndKeepsFailures(t *testing.T) {
	router, db := setupAuditMiddlewareTest(t)

	performAuditMiddlewareRequest(t, router, "published-success")
	performAuditMiddlewareRequest(t, router, "edit-success")
	performAuditMiddlewareRequest(t, router, "published-failure")
	performAuditMiddlewareRequest(t, router, "edit-failure")

	var logs []model.AuditLog
	if err := db.Order("id ASC").Find(&logs).Error; err != nil {
		t.Fatalf("Find(AuditLog) error = %v, want nil", err)
	}
	if len(logs) != 2 {
		t.Fatalf("AuditLog count = %d, want 2", len(logs))
	}
	for index, logItem := range logs {
		if logItem.Action != "查询GoView平台数据源" {
			t.Errorf("AuditLog[%d].Action = %q, want %q", index, logItem.Action, "查询GoView平台数据源")
		}
		if logItem.Path != "/api/goview/datasources/query" {
			t.Errorf("AuditLog[%d].Path = %q, want %q", index, logItem.Path, "/api/goview/datasources/query")
		}
	}
	if logs[0].StatusCode != 400 {
		t.Errorf("published failure AuditLog.StatusCode = %d, want 400", logs[0].StatusCode)
	}
	if logs[0].Detail != "GoView 业务失败 400 | 测试数据源不存在" {
		t.Errorf("published failure AuditLog.Detail = %q, want %q", logs[0].Detail, "GoView 业务失败 400 | 测试数据源不存在")
	}
	if logs[1].StatusCode != 403 {
		t.Errorf("edit failure AuditLog.StatusCode = %d, want 403", logs[1].StatusCode)
	}
	if logs[1].Detail != "GoView 业务失败 403 | 当前项目无访问权限" {
		t.Errorf("edit failure AuditLog.Detail = %q, want %q", logs[1].Detail, "GoView 业务失败 403 | 当前项目无访问权限")
	}
}

func TestAuditMiddlewareUsesOnlyTrustedLoginWorkspace(t *testing.T) {
	router, db := setupAuditMiddlewareTest(t)
	performAuditLoginRequest(t, router, "login-success")
	performAuditLoginRequest(t, router, "login-without-trusted-tenant")

	var logs []model.AuditLog
	if err := db.Order("id ASC").Find(&logs).Error; err != nil {
		t.Fatalf("Find(AuditLog) error = %v, want nil", err)
	}
	if len(logs) != 2 {
		t.Fatalf("AuditLog count = %d, want 2", len(logs))
	}
	if logs[0].TenantCode != "sample-room-b" {
		t.Errorf("trusted login tenant = %q, want sample-room-b", logs[0].TenantCode)
	}
	if logs[0].Detail != "响应状态码 200 | 工作空间 sample-room-b" {
		t.Errorf("trusted login detail = %q, want trusted workspace detail", logs[0].Detail)
	}
	if logs[1].TenantCode != "sample-room-a" {
		t.Errorf("untrusted login tenant = %q, want default sample-room-a", logs[1].TenantCode)
	}
	if strings.Contains(logs[1].Detail, "client-forged-workspace") {
		t.Errorf("untrusted login detail leaked forged workspace: %q", logs[1].Detail)
	}
}
