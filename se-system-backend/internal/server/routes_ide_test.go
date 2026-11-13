package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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

type onlineIDESessionTicketResponse struct {
	Data struct {
		Ticket string `json:"ticket"`
	} `json:"data"`
}

// setupOnlineIDERouteTest 负责构造带真实 SQLite、Redis 语义和模拟 code-server 的在线 IDE 路由测试环境。
func setupOnlineIDERouteTest(t *testing.T) (*gin.Engine, string, *httptest.Server) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupOnlineIDERouteTest() 打开测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Tenant{}, &model.Role{}, &model.User{}); err != nil {
		t.Fatalf("setupOnlineIDERouteTest() 迁移测试表失败: %v", err)
	}

	tenant := model.Tenant{
		TenantCode:    "ide-test-room",
		Name:          "在线 IDE 测试项目组",
		WorkspaceName: "在线 IDE 测试工作空间",
		Status:        "active",
		OwnerName:     "测试管理员",
	}
	role := model.Role{
		TenantCode:      tenant.TenantCode,
		Code:            "developer",
		Name:            "开发者",
		PermissionCodes: "app.view",
	}
	user := model.User{
		Username:     "ide-route-user",
		DisplayName:  "在线 IDE 测试用户",
		PasswordHash: "test",
		RoleCode:     role.Code,
		TenantCode:   tenant.TenantCode,
		Status:       "active",
	}
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatalf("setupOnlineIDERouteTest() 写入测试工作空间失败: %v", err)
	}
	if err := db.Create(&role).Error; err != nil {
		t.Fatalf("setupOnlineIDERouteTest() 写入测试角色失败: %v", err)
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("setupOnlineIDERouteTest() 写入测试用户失败: %v", err)
	}

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() {
		_ = redisClient.Close()
	})

	jwtManager := auth.NewJWTManager(config.JWTConfig{
		Secret:     "online-ide-route-test-secret",
		Issuer:     "online-ide-route-test",
		AccessTTL:  time.Hour,
		RefreshTTL: 24 * time.Hour,
	})
	tokenPair, err := jwtManager.GenerateTokenPair(user.ID, user.Username, user.RoleCode)
	if err != nil {
		t.Fatalf("setupOnlineIDERouteTest() 签发测试令牌失败: %v", err)
	}
	authService := service.NewAuthService(db, redisClient, jwtManager)

	// 模拟 code-server 登录和工作台资源，验证上游 Cookie 仅由平台后端代管。
	upstreamServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/login":
			if request.Method == http.MethodGet {
				writer.WriteHeader(http.StatusOK)
				_, _ = writer.Write([]byte("在线 IDE 登录页"))
				return
			}
			if request.Method != http.MethodPost {
				http.Error(writer, "登录方法非法", http.StatusMethodNotAllowed)
				return
			}
			if err := request.ParseForm(); err != nil || request.Form.Get("password") != "ide-test-password" {
				http.Error(writer, "在线 IDE 密码错误", http.StatusUnauthorized)
				return
			}
			http.SetCookie(writer, &http.Cookie{Name: "code-server-session", Value: "upstream-session"})
			writer.Header().Set("Location", "/")
			writer.WriteHeader(http.StatusFound)
		default:
			cookie, err := request.Cookie("code-server-session")
			if err != nil || cookie.Value != "upstream-session" {
				http.Error(writer, "缺少上游会话", http.StatusUnauthorized)
				return
			}
			http.SetCookie(writer, &http.Cookie{Name: "code-server-session", Value: "不得透传"})
			writer.WriteHeader(http.StatusOK)
			_, _ = writer.Write([]byte("VS Code 工作台"))
		}
	}))
	t.Cleanup(upstreamServer.Close)

	handler := &apiHandler{
		cfg: config.Config{IDE: config.IDEConfig{
			BaseURL:       upstreamServer.URL,
			Password:      "ide-test-password",
			WorkspacePath: "/home/coder/project/ide-workspace",
		}},
		services: Services{Auth: authService},
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	authMiddleware := middleware.AuthMiddleware(authService)
	router.GET("/api/v1/ide/status", authMiddleware, handler.getOnlineIDEStatus)
	router.POST("/api/v1/ide/session-ticket", authMiddleware, handler.createOnlineIDESessionTicket)
	router.GET("/api/v1/ide/session-init", handler.initOnlineIDESession)
	router.Any("/api/v1/ide/proxy/*path", handler.proxyOnlineIDE)

	return router, tokenPair.AccessToken, upstreamServer
}

// createOnlineIDETestTicket 负责通过正式 HTTP 路由签发测试票据。
func createOnlineIDETestTicket(t *testing.T, router *gin.Engine, accessToken string) string {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/v1/ide/session-ticket", nil)
	request.Header.Set("Authorization", "Bearer "+accessToken)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("createOnlineIDETestTicket() 状态码 = %d，期望 %d，响应 %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var body onlineIDESessionTicketResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("createOnlineIDETestTicket() 解析响应失败: %v", err)
	}
	if strings.TrimSpace(body.Data.Ticket) == "" {
		t.Fatal("createOnlineIDETestTicket() 返回空票据，期望非空票据")
	}
	return body.Data.Ticket
}

func TestOnlineIDEStatusRequiresLoginAndHidesServerDetails(t *testing.T) {
	router, accessToken, _ := setupOnlineIDERouteTest(t)

	unauthorizedRequest := httptest.NewRequest(http.MethodGet, "/api/v1/ide/status", nil)
	unauthorizedRecorder := httptest.NewRecorder()
	router.ServeHTTP(unauthorizedRecorder, unauthorizedRequest)
	if unauthorizedRecorder.Code != http.StatusUnauthorized {
		t.Errorf("getOnlineIDEStatus(未登录) 状态码 = %d，期望 %d", unauthorizedRecorder.Code, http.StatusUnauthorized)
	}

	authorizedRequest := httptest.NewRequest(http.MethodGet, "/api/v1/ide/status", nil)
	authorizedRequest.Header.Set("Authorization", "Bearer "+accessToken)
	authorizedRecorder := httptest.NewRecorder()
	router.ServeHTTP(authorizedRecorder, authorizedRequest)
	if authorizedRecorder.Code != http.StatusOK {
		t.Fatalf("getOnlineIDEStatus(已登录) 状态码 = %d，期望 %d", authorizedRecorder.Code, http.StatusOK)
	}
	responseText := authorizedRecorder.Body.String()
	for _, forbiddenText := range []string{"workspace_path", "/home/coder", "base_url", "ide-test-password"} {
		if strings.Contains(responseText, forbiddenText) {
			t.Errorf("getOnlineIDEStatus(已登录) 响应包含服务端敏感信息 %q，响应 %s", forbiddenText, responseText)
		}
	}
	var statusBody struct {
		Data struct {
			Configured    bool   `json:"configured"`
			Available     bool   `json:"available"`
			StatusMessage string `json:"status_message"`
		} `json:"data"`
	}
	if err := json.Unmarshal(authorizedRecorder.Body.Bytes(), &statusBody); err != nil {
		t.Fatalf("getOnlineIDEStatus(已登录) 解析状态响应失败: %v", err)
	}
	if !statusBody.Data.Configured || !statusBody.Data.Available {
		t.Errorf("getOnlineIDEStatus(已登录) 状态 = configured:%v available:%v，期望均为 true", statusBody.Data.Configured, statusBody.Data.Available)
	}
	if statusBody.Data.StatusMessage != "在线 IDE 服务可用" {
		t.Errorf("getOnlineIDEStatus(已登录) 状态说明 = %q，期望在线 IDE 服务可用", statusBody.Data.StatusMessage)
	}
}

// TestOnlineIDEStatusReportsUnavailable 负责验证仅配置地址但上游离线时不会被误报为可用。
func TestOnlineIDEStatusReportsUnavailable(t *testing.T) {
	router, accessToken, upstreamServer := setupOnlineIDERouteTest(t)
	upstreamServer.Close()

	request := httptest.NewRequest(http.MethodGet, "/api/v1/ide/status", nil)
	request.Header.Set("Authorization", "Bearer "+accessToken)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("getOnlineIDEStatus(上游离线) 状态码 = %d，期望 %d", recorder.Code, http.StatusOK)
	}

	var body struct {
		Data struct {
			Configured    bool   `json:"configured"`
			Available     bool   `json:"available"`
			StatusMessage string `json:"status_message"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("getOnlineIDEStatus(上游离线) 解析响应失败: %v", err)
	}
	if !body.Data.Configured || body.Data.Available {
		t.Errorf("getOnlineIDEStatus(上游离线) 状态 = configured:%v available:%v，期望 true/false", body.Data.Configured, body.Data.Available)
	}
	if body.Data.StatusMessage != "在线 IDE 服务暂不可达" {
		t.Errorf("getOnlineIDEStatus(上游离线) 状态说明 = %q，期望在线 IDE 服务暂不可达", body.Data.StatusMessage)
	}
}

func TestOnlineIDESessionTicketCanOnlyBeConsumedOnce(t *testing.T) {
	router, accessToken, _ := setupOnlineIDERouteTest(t)
	ticket := createOnlineIDETestTicket(t, router, accessToken)
	entryURL := "/api/v1/ide/session-init?ticket=" + url.QueryEscape(ticket)

	firstRequest := httptest.NewRequest(http.MethodGet, entryURL, nil)
	firstRecorder := httptest.NewRecorder()
	router.ServeHTTP(firstRecorder, firstRequest)
	if firstRecorder.Code != http.StatusFound {
		t.Fatalf("initOnlineIDESession(首次消费) 状态码 = %d，期望 %d，响应 %s", firstRecorder.Code, http.StatusFound, firstRecorder.Body.String())
	}
	if location := firstRecorder.Header().Get("Location"); !strings.HasPrefix(location, "/api/v1/ide/proxy/?folder=") {
		t.Errorf("initOnlineIDESession(首次消费) 跳转地址 = %q，期望同源代理地址", location)
	}

	secondRequest := httptest.NewRequest(http.MethodGet, entryURL, nil)
	secondRecorder := httptest.NewRecorder()
	router.ServeHTTP(secondRecorder, secondRequest)
	if secondRecorder.Code != http.StatusUnauthorized {
		t.Errorf("initOnlineIDESession(二次消费) 状态码 = %d，期望 %d", secondRecorder.Code, http.StatusUnauthorized)
	}
}

func TestOnlineIDEProxyRequiresPlatformSessionAndHidesUpstreamCookie(t *testing.T) {
	router, accessToken, _ := setupOnlineIDERouteTest(t)

	missingSessionRequest := httptest.NewRequest(http.MethodGet, "/api/v1/ide/proxy/", nil)
	missingSessionRecorder := httptest.NewRecorder()
	router.ServeHTTP(missingSessionRecorder, missingSessionRequest)
	if missingSessionRecorder.Code != http.StatusUnauthorized {
		t.Errorf("proxyOnlineIDE(缺少代理会话) 状态码 = %d，期望 %d", missingSessionRecorder.Code, http.StatusUnauthorized)
	}

	ticket := createOnlineIDETestTicket(t, router, accessToken)
	initRequest := httptest.NewRequest(http.MethodGet, "/api/v1/ide/session-init?ticket="+url.QueryEscape(ticket), nil)
	initRecorder := httptest.NewRecorder()
	router.ServeHTTP(initRecorder, initRequest)
	initResponse := initRecorder.Result()
	defer initResponse.Body.Close()
	var platformCookie *http.Cookie
	for _, cookie := range initResponse.Cookies() {
		if cookie.Name == onlineIDEProxySessionCookieName {
			platformCookie = cookie
			break
		}
	}
	if platformCookie == nil {
		t.Fatal("initOnlineIDESession() 未返回平台代理 Cookie，期望返回 HttpOnly 会话 Cookie")
	}
	if !platformCookie.HttpOnly || platformCookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("initOnlineIDESession() 平台代理 Cookie 安全属性 = HttpOnly:%v SameSite:%v，期望 HttpOnly:true SameSite:Strict", platformCookie.HttpOnly, platformCookie.SameSite)
	}

	proxyRequest := httptest.NewRequest(http.MethodGet, "/api/v1/ide/proxy/", nil)
	proxyHTTPServer := httptest.NewServer(router)
	defer proxyHTTPServer.Close()
	proxyRequest, err := http.NewRequest(http.MethodGet, proxyHTTPServer.URL+"/api/v1/ide/proxy/", nil)
	if err != nil {
		t.Fatalf("proxyOnlineIDE(有效代理会话) 创建请求失败: %v", err)
	}
	proxyRequest.AddCookie(platformCookie)
	proxyResponse, err := proxyHTTPServer.Client().Do(proxyRequest)
	if err != nil {
		t.Fatalf("proxyOnlineIDE(有效代理会话) 请求失败: %v", err)
	}
	defer proxyResponse.Body.Close()
	responseBody, err := io.ReadAll(proxyResponse.Body)
	if err != nil {
		t.Fatalf("proxyOnlineIDE(有效代理会话) 读取响应失败: %v", err)
	}
	if proxyResponse.StatusCode != http.StatusOK {
		t.Fatalf("proxyOnlineIDE(有效代理会话) 状态码 = %d，期望 %d，响应 %s", proxyResponse.StatusCode, http.StatusOK, responseBody)
	}
	if body := string(responseBody); body != "VS Code 工作台" {
		t.Errorf("proxyOnlineIDE(有效代理会话) 响应体 = %q，期望 %q", body, "VS Code 工作台")
	}
	if setCookie := proxyResponse.Header.Get("Set-Cookie"); setCookie != "" {
		t.Errorf("proxyOnlineIDE(有效代理会话) 透传 Set-Cookie = %q，期望为空", setCookie)
	}
}
