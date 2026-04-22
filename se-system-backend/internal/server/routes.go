package server

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/middleware"
	"smart-home-system/se-system-backend/internal/realtime"
	"smart-home-system/se-system-backend/internal/service"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Services 汇总当前 HTTP 层需要依赖的服务。
type Services struct {
	Auth            *service.AuthService
	Amis            *service.AmisService
	Goview          *service.GoviewService
	Roles           *service.RoleService
	Tenants         *service.TenantService
	Users           *service.UserService
	Devices         *service.DeviceService
	DeviceGateway   *service.DeviceGatewayService
	DeviceModels    *service.DeviceModelService
	DeviceAccess    *service.DeviceAccessService
	APIPlatform     *service.APIPlatformService
	BaaSDatabase    *service.BaaSDatabaseService
	BaaSFunctions   *service.BaaSFunctionService
	BaaSStorage     *service.BaaSStorageService
	BaaSScheduler   *service.BaaSSchedulerService
	BaaSDeploy      *service.BaaSDeployService
	Data            *service.DataService
	Projects        *service.ProjectService
	Templates       *service.TemplateService
	ProjectVersions *service.ProjectVersionService
	Packages        *service.AppPackageService
	Releases        *service.AppReleaseService
	Audits          *service.AuditService
	DeviceStatus    *realtime.DeviceStatusHub
}

const goviewSessionCookieName = "goview_session"
const amisSessionCookieName = "amis_session"

// goviewOK 负责返回 GoView 规范的成功响应。
func goviewOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"data":    data,
		"message": "success",
	})
}

// goviewFail 负责返回 GoView 规范的失败响应。
func goviewFail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, gin.H{
		"code":    code,
		"data":    nil,
		"message": message,
	})
}

// RegisterAPIRoutes 负责注册 API 路由。
func RegisterAPIRoutes(
	router *gin.Engine,
	cfg config.Config,
	services Services,
	auditMiddleware gin.HandlerFunc,
	authMiddleware gin.HandlerFunc,
	casbinMiddleware gin.HandlerFunc,
) {
	handler := &apiHandler{
		cfg:      cfg,
		services: services,
		upgrader: websocket.Upgrader{
			HandshakeTimeout: cfg.WebSocket.HandshakeTimeout,
			CheckOrigin: func(*http.Request) bool {
				return true
			},
		},
	}

	api := router.Group("/api/v1")
	api.Use(auditMiddleware)
	{
		authGroup := api.Group("/auth")
		authGroup.POST("/login", handler.login)
		authGroup.POST("/refresh", handler.refresh)
	}

	if cfg.WebSocket.EnableStatusChannel {
		api.GET("/ws/device-status", handler.connectDeviceStatusStream)
	}
	api.GET("/ide/session-init", handler.initOnlineIDESession)
	api.Any("/h5/proxy", handler.proxyH5ReadOnlyData)

	protected := api.Group("")
	protected.Use(authMiddleware, casbinMiddleware)
	{
		protected.GET("/roles", handler.listRoles)
		protected.POST("/roles", handler.createRole)
		protected.PUT("/roles/:id", handler.updateRole)

		protected.GET("/tenants", handler.listTenants)
		protected.POST("/tenants", handler.createTenant)
		protected.PUT("/tenants/:id", handler.updateTenant)
		protected.POST("/tenants/:id/switch", handler.switchTenant)

		protected.GET("/users", handler.listUsers)
		protected.POST("/users", handler.createUser)
		protected.PATCH("/users/:id/status", handler.updateUserStatus)
		protected.POST("/users/:id/reset-password", handler.resetUserPassword)
		protected.DELETE("/users/:id", handler.deleteUser)

		protected.GET("/devices", handler.listDevices)
		protected.GET("/devices/:id", handler.getDevice)
		protected.POST("/devices", handler.createDevice)
		protected.PUT("/devices/:id", handler.updateDevice)
		protected.POST("/devices/:id/control", handler.controlDevice)
		protected.DELETE("/devices/:id", handler.deleteDevice)
		protected.GET("/device-gateway/overview", handler.getDeviceGatewayOverview)
		protected.PUT("/device-gateway/:id", handler.updateDeviceGateway)
		protected.GET("/device-models", handler.listDeviceModels)
		protected.POST("/device-models", handler.createDeviceModel)
		protected.PUT("/device-models/:id", handler.updateDeviceModel)
		protected.DELETE("/device-models/:id", handler.deleteDeviceModel)

		protected.GET("/api-platform/overview", handler.getAPIPlatformOverview)
		protected.GET("/api-platform/rest", handler.listAPIPlatformREST)
		protected.GET("/api-platform/websocket", handler.getAPIPlatformWebSocket)
		protected.GET("/api-platform/mqtt", handler.getAPIPlatformMQTT)
		protected.GET("/api-platform/docs", handler.getAPIPlatformDocs)
		protected.POST("/api-platform/debugger/execute", handler.executeAPIPlatformDebugger)
		protected.POST("/api-platform/websocket/session", handler.openAPIPlatformWebSocketSession)
		protected.POST("/api-platform/mqtt/session", handler.executeAPIPlatformMQTTSession)

		protected.GET("/baas/summary", handler.getBaaSSummary)
		protected.GET("/baas/functions", handler.listBaaSFunctions)
		protected.POST("/baas/functions", handler.createBaaSFunction)
		protected.PUT("/baas/functions/:id", handler.updateBaaSFunction)
		protected.DELETE("/baas/functions/:id", handler.deleteBaaSFunction)
		protected.POST("/baas/functions/:id/run", handler.runBaaSFunction)
		protected.GET("/baas/deploy/profiles", handler.getBaaSDeployProfiles)
		protected.GET("/baas/deploy/export", handler.exportBaaSDeployProfile)
		protected.GET("/baas/collections", handler.listBaaSCollections)
		protected.POST("/baas/collections", handler.createBaaSCollection)
		protected.PUT("/baas/collections/:id", handler.updateBaaSCollection)
		protected.DELETE("/baas/collections/:id", handler.deleteBaaSCollection)
		protected.GET("/baas/records", handler.listBaaSRecords)
		protected.POST("/baas/records", handler.createBaaSRecord)
		protected.PUT("/baas/records/:id", handler.updateBaaSRecord)
		protected.DELETE("/baas/records/:id", handler.deleteBaaSRecord)
		protected.GET("/baas/storage/files", handler.listBaaSFiles)
		protected.POST("/baas/storage/files/upload", handler.uploadBaaSFile)
		protected.GET("/baas/storage/files/:id/download", handler.downloadBaaSFile)
		protected.DELETE("/baas/storage/files/:id", handler.deleteBaaSFile)
		protected.GET("/baas/scheduler/tasks", handler.listBaaSTasks)
		protected.POST("/baas/scheduler/tasks", handler.createBaaSTask)
		protected.PUT("/baas/scheduler/tasks/:id", handler.updateBaaSTask)
		protected.DELETE("/baas/scheduler/tasks/:id", handler.deleteBaaSTask)
		protected.POST("/baas/scheduler/tasks/:id/run", handler.runBaaSTaskNow)

		protected.GET("/data/collection/summary", handler.getDataCollectionSummary)
		protected.GET("/data/collection/rules", handler.listDataCollectionRules)
		protected.POST("/data/collection/rules", handler.createDataCollectionRule)
		protected.PUT("/data/collection/rules/:id", handler.updateDataCollectionRule)
		protected.DELETE("/data/collection/rules/:id", handler.deleteDataCollectionRule)
		protected.GET("/data/collection/logs", handler.listDataCollectionLogs)
		protected.GET("/data/timeseries/overview", handler.getDataTimeseriesOverview)
		protected.GET("/data/query", handler.queryData)
		protected.GET("/data/analytics", handler.getDataAnalytics)
		protected.GET("/data/visualization", handler.getDataVisualization)
		protected.GET("/data/export", handler.exportData)

		protected.GET("/device-access/policies", handler.listDeviceAccessPolicies)
		protected.POST("/device-access/policies", handler.createDeviceAccessPolicy)
		protected.PUT("/device-access/policies/:id", handler.updateDeviceAccessPolicy)
		protected.DELETE("/device-access/policies/:id", handler.deleteDeviceAccessPolicy)

		protected.GET("/projects", handler.listProjects)
		protected.POST("/projects", handler.createProject)
		protected.POST("/projects/import", handler.importProjects)
		protected.PUT("/projects/:id", handler.updateProject)
		protected.DELETE("/projects/:id", handler.deleteProject)
		protected.GET("/projects/:id/export", handler.exportProject)
		protected.GET("/projects/:id/versions", handler.listProjectVersions)
		protected.POST("/projects/:id/versions", handler.createProjectVersion)
		protected.GET("/projects/:id/versions/compare", handler.compareProjectVersions)
		protected.POST("/projects/:id/versions/:versionId/rollback", handler.rollbackProjectVersion)
		protected.GET("/templates", handler.listTemplates)
		protected.GET("/templates/scaffold/options", handler.listTemplateScaffoldOptions)
		protected.POST("/templates/scaffold/generate", handler.generateTemplateScaffold)
		protected.GET("/templates/:code", handler.getTemplateDetail)
		protected.POST("/templates/:code/import", handler.importTemplate)
		protected.GET("/packages", handler.listPackages)
		protected.POST("/packages", handler.createPackage)
		protected.GET("/packages/:code/download", handler.downloadPackage)
		protected.GET("/releases", handler.listReleases)
		protected.POST("/releases", handler.createRelease)
		protected.POST("/apps/projects/:id/quick-publish", handler.quickPublishProject)

		protected.GET("/audit/logs", handler.listAuditLogs)
	}

	goviewPublic := router.Group("/api/goview")
	goviewPublic.Use(auditMiddleware)
	{
		sys := goviewPublic.Group("/sys")
		sys.POST("/login", handler.goviewLogin)
		sys.GET("/logout", handler.goviewLogout)
		sys.GET("/getOssInfo", handler.goviewGetOssInfo)
		sys.POST("/register", handler.goviewRegister)
		sys.POST("/sso-login", handler.goviewSSOLogin)
		sys.GET("/session", handler.goviewGetSession)

		goviewPublic.GET("/project/getData", handler.goviewGetProjectData)
	}

	goviewSSO := router.Group("/api/goview")
	goviewSSO.Use(auditMiddleware, authMiddleware)
	{
		sys := goviewSSO.Group("/sys")
		sys.POST("/sso-ticket", handler.goviewCreateSSOTicket)
	}

	goviewProtected := router.Group("/api/goview")
	goviewProtected.Use(auditMiddleware, handler.goviewAuthMiddleware())
	{
		projectGroup := goviewProtected.Group("/project")
		projectGroup.POST("/create", handler.goviewCreateProject)
		projectGroup.POST("/edit", handler.goviewEditProject)
		projectGroup.DELETE("/delete", handler.goviewDeleteProject)
		projectGroup.GET("/list", handler.goviewListProjects)
		projectGroup.PUT("/publish", handler.goviewPublishProject)
		projectGroup.POST("/upload", handler.goviewUploadFile)
		projectGroup.POST("/save/data", handler.goviewSaveProjectData)
	}

	router.Static("/static/uploads/goview", "./static/uploads/goview")
	router.Static("/amis-sdk", "./static/amis-sdk")
	router.GET("/h5/:releaseCode", handler.serveH5Page)

	amisPublic := router.Group("/api/amis")
	amisPublic.Use(auditMiddleware)
	{
		sys := amisPublic.Group("/sys")
		sys.POST("/sso-login", handler.amisSSOLogin)
		sys.GET("/session", handler.amisGetSession)
	}

	amisSSO := router.Group("/api/amis")
	amisSSO.Use(auditMiddleware, authMiddleware)
	{
		sys := amisSSO.Group("/sys")
		sys.POST("/sso-ticket", handler.amisCreateSSOTicket)
	}

	amisProtected := router.Group("/api/amis")
	amisProtected.Use(auditMiddleware, handler.amisAuthMiddleware())
	{
		projectGroup := amisProtected.Group("/project")
		projectGroup.GET("/page", handler.amisGetProjectPage)
		projectGroup.POST("/page/save", handler.amisSaveProjectPage)
		projectGroup.POST("/page/reset", handler.amisResetProjectPage)
	}
}

// NewAuthzMiddleware 负责构造 HTTP 层使用的 Casbin 中间件。
func NewAuthzMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return middleware.CasbinMiddleware(enforcer)
}

type apiHandler struct {
	cfg      config.Config
	services Services
	upgrader websocket.Upgrader
}

// writeServiceError 负责把服务层错误统一映射为 HTTP 响应，避免跨租户访问被误判为 400。
func writeServiceError(c *gin.Context, err error, defaultStatus int) {
	statusCode := defaultStatus
	if service.IsAccessError(err) {
		statusCode = http.StatusForbidden
	}

	c.JSON(statusCode, gin.H{
		"message": err.Error(),
	})
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type listQuery struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	Keyword    string `form:"keyword"`
	RoleCode   string `form:"roleCode"`
	Status     string `form:"status"`
	Category   string `form:"category"`
	TenantCode string `form:"tenantCode"`
}

type createUserRequest struct {
	Username    string `json:"username" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	Email       string `json:"email"`
	Password    string `json:"password" binding:"required,min=8"`
	RoleCode    string `json:"role_code" binding:"required"`
	TenantCode  string `json:"tenant_code"`
}

type roleRequest struct {
	Code            string   `json:"code" binding:"required"`
	Name            string   `json:"name" binding:"required"`
	Description     string   `json:"description"`
	PermissionCodes []string `json:"permission_codes"`
}

type tenantRequest struct {
	TenantCode    string `json:"tenant_code" binding:"required"`
	Name          string `json:"name" binding:"required"`
	WorkspaceName string `json:"workspace_name" binding:"required"`
	Status        string `json:"status"`
	OwnerName     string `json:"owner_name"`
	MemberCount   int    `json:"member_count"`
	ProjectCount  int    `json:"project_count"`
	Description   string `json:"description"`
}

type templateListQuery struct {
	Keyword  string `form:"keyword"`
	Category string `form:"category"`
}

type templateImportRequest struct {
	ProjectName string `json:"project_name"`
	ProjectCode string `json:"project_code"`
	TargetType  string `json:"target_type"`
	OwnerName   string `json:"owner_name"`
	Description string `json:"description"`
}

type templateScaffoldRequest struct {
	TemplateCode    string `json:"template_code" binding:"required"`
	ProjectName     string `json:"project_name"`
	ProjectCode     string `json:"project_code"`
	TargetType      string `json:"target_type"`
	PackageManager  string `json:"package_manager"`
	IncludeReadme   bool   `json:"include_readme"`
	IncludeMockData bool   `json:"include_mock_data"`
}

type apiPlatformDebuggerExecuteRequest struct {
	EntryID     string            `json:"entry_id" binding:"required"`
	Method      string            `json:"method"`
	PathParams  map[string]string `json:"path_params"`
	QueryParams map[string]string `json:"query_params"`
	Headers     map[string]string `json:"headers"`
	BodyText    string            `json:"body_text"`
}

type apiPlatformRealtimeSessionRequest struct {
	EntryID string `json:"entry_id" binding:"required"`
	Action  string `json:"action"`
}

type apiPlatformMQTTSessionRequest struct {
	EntryID string `json:"entry_id" binding:"required"`
	Action  string `json:"action"`
	Payload string `json:"payload"`
}

type tenantListQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
	Status   string `form:"status"`
}

type updateUserStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

type deviceRequest struct {
	Name        string `json:"name" binding:"required"`
	ProductKey  string `json:"product_key" binding:"required"`
	Category    string `json:"category" binding:"required"`
	TenantCode  string `json:"tenant_code"`
	GroupName   string `json:"group_name"`
	Tags        string `json:"tags"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

type deviceControlRequest struct {
	Command string `json:"command" binding:"required"`
}

type deviceGatewayRequest struct {
	Name        string `json:"name" binding:"required"`
	Status      string `json:"status"`
	Host        string `json:"host" binding:"required"`
	Port        int    `json:"port"`
	Description string `json:"description"`
}

type deviceModelRequest struct {
	Name          string   `json:"name" binding:"required"`
	ModelCode     string   `json:"model_code" binding:"required"`
	Category      string   `json:"category" binding:"required"`
	PropertyCodes []string `json:"property_codes"`
	FunctionCodes []string `json:"function_codes"`
	EventCodes    []string `json:"event_codes"`
	Description   string   `json:"description"`
}

type deviceModelListQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
	Category string `form:"category"`
}

type baasCollectionRequest struct {
	Name           string `json:"name" binding:"required"`
	CollectionCode string `json:"collection_code"`
	Description    string `json:"description"`
	SchemaJSON     string `json:"schema_json"`
	StorageQuotaGB int    `json:"storage_quota_gb"`
}

type baasFunctionListQuery struct {
	Page        int    `form:"page"`
	PageSize    int    `form:"pageSize"`
	Keyword     string `form:"keyword"`
	Runtime     string `form:"runtime"`
	Status      string `form:"status"`
	TriggerType string `form:"triggerType"`
}

type baasFunctionRequest struct {
	Name           string `json:"name" binding:"required"`
	FunctionCode   string `json:"function_code"`
	Runtime        string `json:"runtime" binding:"required"`
	Status         string `json:"status"`
	TriggerType    string `json:"trigger_type"`
	TimeoutSeconds int    `json:"timeout_seconds" binding:"required"`
	EntryHandler   string `json:"entry_handler"`
	Description    string `json:"description"`
	SourceCode     string `json:"source_code" binding:"required"`
	CreatedBy      string `json:"created_by"`
}

type baasFunctionRunRequest struct {
	PayloadJSON string `json:"payload_json"`
}

type baasDeployExportQuery struct {
	Target string `form:"target" binding:"required"`
	Type   string `form:"type" binding:"required"`
}

type baasCollectionListQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
}

type baasRecordRequest struct {
	CollectionID uint   `json:"collection_id" binding:"required"`
	RecordKey    string `json:"record_key"`
	Title        string `json:"title" binding:"required"`
	PayloadJSON  string `json:"payload_json" binding:"required"`
}

type baasRecordListQuery struct {
	CollectionID uint   `form:"collectionId" binding:"required"`
	Page         int    `form:"page"`
	PageSize     int    `form:"pageSize"`
	Keyword      string `form:"keyword"`
}

type baasStorageListQuery struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	Keyword    string `form:"keyword"`
	Category   string `form:"category"`
	BucketName string `form:"bucketName"`
}

type baasSchedulerTaskRequest struct {
	Name            string `json:"name" binding:"required"`
	TaskCode        string `json:"task_code"`
	TaskType        string `json:"task_type" binding:"required"`
	Status          string `json:"status"`
	IntervalMinutes int    `json:"interval_minutes" binding:"required"`
	TargetValue     string `json:"target_value"`
	ActionSummary   string `json:"action_summary"`
	CreatedBy       string `json:"created_by"`
}

type baasSchedulerTaskListQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
	TaskType string `form:"taskType"`
	Status   string `form:"status"`
}

type deviceAccessPolicyRequest struct {
	TenantCode  string `json:"tenant_code"`
	TargetType  string `json:"target_type" binding:"required"`
	TargetID    uint   `json:"target_id" binding:"required"`
	AccessLevel string `json:"access_level" binding:"required"`
	DeviceIDs   []uint `json:"device_ids" binding:"required,min=1"`
	Description string `json:"description"`
	CreatedBy   string `json:"created_by"`
}

type deviceAccessPolicyListQuery struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	Keyword    string `form:"keyword"`
	TenantCode string `form:"tenantCode"`
	TargetType string `form:"targetType"`
}

type projectRequest struct {
	Name           string `json:"name" binding:"required"`
	ProjectCode    string `json:"project_code" binding:"required"`
	TargetType     string `json:"target_type" binding:"required"`
	Status         string `json:"status"`
	TemplateName   string `json:"template_name"`
	ModuleCount    int    `json:"module_count"`
	ComponentCount int    `json:"component_count"`
	OwnerName      string `json:"owner_name"`
	Description    string `json:"description"`
	EntryPath      string `json:"entry_path"`
	Domain         string `json:"domain"`
	LatestVersion  string `json:"latest_version"`
}

type projectImportRequest struct {
	projectRequest
	LowCodePage *service.AmisProjectImportPayload `json:"low_code_page"`
}

type importProjectsRequest struct {
	Projects []projectImportRequest `json:"projects" binding:"required,min=1"`
}

type projectVersionRequest struct {
	VersionCode string `json:"version_code"`
	VersionName string `json:"version_name" binding:"required"`
	ChangeLog   string `json:"change_log"`
	CreatedBy   string `json:"created_by"`
}

type compareProjectVersionsQuery struct {
	LeftVersionID  int `form:"leftVersionId" binding:"required"`
	RightVersionID int `form:"rightVersionId" binding:"required"`
}

type packageRequest struct {
	ProjectID  uint   `json:"project_id" binding:"required"`
	VersionID  *uint  `json:"version_id"`
	TargetType string `json:"target_type"`
	CreatedBy  string `json:"created_by"`
	Summary    string `json:"summary"`
}

type packageListQuery struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
	ProjectID uint   `form:"projectId"`
	Status    string `form:"status"`
	Keyword   string `form:"keyword"`
}

type releaseRequest struct {
	ProjectID     uint   `json:"project_id" binding:"required"`
	PackageID     *uint  `json:"package_id"`
	PublishTarget string `json:"publish_target"`
	Environment   string `json:"environment"`
	PublishedBy   string `json:"published_by"`
	Summary       string `json:"summary"`
}

type quickPublishRequest struct {
	Version     string `json:"version"`
	Environment string `json:"environment"`
	Summary     string `json:"summary"`
	PublishedBy string `json:"published_by"`
}

type releaseListQuery struct {
	Page          int    `form:"page"`
	PageSize      int    `form:"pageSize"`
	ProjectID     uint   `form:"projectId"`
	Status        string `form:"status"`
	PublishTarget string `form:"publishTarget"`
	Keyword       string `form:"keyword"`
}

type dataCollectionRuleQuery struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	Keyword    string `form:"keyword"`
	Status     string `form:"status"`
	SourceType string `form:"sourceType"`
}

type dataCollectionRuleRequest struct {
	Name            string   `json:"name" binding:"required"`
	RuleCode        string   `json:"rule_code"`
	SourceType      string   `json:"source_type" binding:"required"`
	MetricTypes     []string `json:"metric_types"`
	TenantCode      string   `json:"tenant_code"`
	DeviceIDs       []uint   `json:"device_ids"`
	IntervalSeconds int      `json:"interval_seconds"`
	Status          string   `json:"status"`
	CreatedBy       string   `json:"created_by"`
}

type dataCollectionLogQuery struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	Keyword    string `form:"keyword"`
	SourceType string `form:"sourceType"`
	DeviceID   uint   `form:"deviceId"`
}

type dataQueryRequest struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	DeviceID   uint   `form:"deviceId"`
	SourceType string `form:"sourceType"`
	MetricType string `form:"metricType"`
	Keyword    string `form:"keyword"`
	StartAt    string `form:"startAt"`
	EndAt      string `form:"endAt"`
	Format     string `form:"format"`
}

type goviewLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type goviewRegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
}

type goviewSSOLoginRequest struct {
	Ticket string `json:"ticket" binding:"required"`
}

type amisSSOLoginRequest struct {
	Ticket string `json:"ticket" binding:"required"`
}

type amisProjectPageQuery struct {
	ProjectID uint `form:"projectId" binding:"required"`
}

type amisProjectPageSaveRequest struct {
	ProjectID  uint   `json:"project_id" binding:"required"`
	SchemaJSON string `json:"schema_json" binding:"required"`
}

type amisProjectPageResetRequest struct {
	ProjectID uint `json:"project_id" binding:"required"`
}

type goviewProjectCreateRequest struct {
	ProjectName string `json:"projectName" binding:"required"`
	Remarks     string `json:"remarks"`
	IndexImage  string `json:"indexImage"`
}

type goviewProjectEditRequest struct {
	ID          string  `json:"id" binding:"required"`
	ProjectName *string `json:"projectName"`
	Remarks     *string `json:"remarks"`
	IndexImage  *string `json:"indexImage"`
}

type goviewProjectPublishRequest struct {
	ID    string `json:"id" binding:"required"`
	State int16  `json:"state"`
}

type goviewProjectListQuery struct {
	Page     int `form:"page"`
	PageSize int `form:"pageSize"`
	Limit    int `form:"limit"`
}

func (h *apiHandler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "登录参数非法",
			"error":   err.Error(),
		})
		return
	}

	tokenPair, user, err := h.services.Auth.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"data": gin.H{
			"token": tokenPair,
			"user":  user,
		},
	})
}

func (h *apiHandler) refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "刷新令牌参数非法",
			"error":   err.Error(),
		})
		return
	}

	tokenPair, err := h.services.Auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "刷新令牌成功",
		"data":    tokenPair,
	})
}

// goviewAuthMiddleware 负责兼容 GoView Header、GoView Cookie 以及主平台 Bearer 三种鉴权来源。
func (h *apiHandler) goviewAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			tokenString string
			claims      *auth.Claims
			err         error
		)

		// 优先读取 GoView 自己的 Header，保持原生设计器请求兼容。
		tokenString = strings.TrimSpace(c.GetHeader("goview-token"))
		if tokenString == "" {
			// 若 Header 不存在，则回退到 GoView 单点登录 Cookie。
			tokenString, _ = c.Cookie(goviewSessionCookieName)
			tokenString = strings.TrimSpace(tokenString)
		}
		if tokenString == "" {
			// 主平台入口页仍沿用 Bearer Token，这里额外兜底兼容。
			authorization := strings.TrimSpace(c.GetHeader("Authorization"))
			parts := strings.SplitN(authorization, " ", 2)
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				tokenString = strings.TrimSpace(parts[1])
			}
		}

		if tokenString == "" {
			goviewFail(c, 401, "未登录或 Token 已过期")
			c.Abort()
			return
		}

		claims, err = h.services.Auth.ParseAccessToken(tokenString)
		if err != nil {
			goviewFail(c, 401, "未登录或 Token 已过期")
			c.Abort()
			return
		}

		c.Set(middleware.ContextClaimsKey, claims)
		c.Set("goview_user_id", claims.UserID)
		c.Request = c.Request.WithContext(auth.WithClaims(c.Request.Context(), claims))
		c.Next()
	}
}

// amisAuthMiddleware 负责兼容 Amis Header、Amis Cookie 与主平台 Bearer 三种鉴权来源。
func (h *apiHandler) amisAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			tokenString string
			claims      *auth.Claims
			err         error
		)

		// 优先读取 Amis 自己的 Header，兼容子系统内部请求。
		tokenString = strings.TrimSpace(c.GetHeader("amis-token"))
		if tokenString == "" {
			// 若 Header 不存在，则回退到 Amis 单点登录 Cookie。
			tokenString, _ = c.Cookie(amisSessionCookieName)
			tokenString = strings.TrimSpace(tokenString)
		}
		if tokenString == "" {
			// 主平台入口页仍沿用 Bearer Token，这里额外兜底兼容。
			authorization := strings.TrimSpace(c.GetHeader("Authorization"))
			parts := strings.SplitN(authorization, " ", 2)
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				tokenString = strings.TrimSpace(parts[1])
			}
		}

		if tokenString == "" {
			goviewFail(c, 401, "未登录或 Token 已过期")
			c.Abort()
			return
		}

		claims, err = h.services.Auth.ParseAccessToken(tokenString)
		if err != nil {
			goviewFail(c, 401, "未登录或 Token 已过期")
			c.Abort()
			return
		}

		c.Set(middleware.ContextClaimsKey, claims)
		c.Set("amis_user_id", claims.UserID)
		c.Request = c.Request.WithContext(auth.WithClaims(c.Request.Context(), claims))
		c.Next()
	}
}

// goviewLogin 负责处理 GoView 原生登录请求，并同步写入 GoView 会话 Cookie。
func (h *apiHandler) goviewLogin(c *gin.Context) {
	var req goviewLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "GoView 登录参数非法")
		return
	}

	result, err := h.services.Goview.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		goviewFail(c, 401, err.Error())
		return
	}

	h.setGoviewSessionCookie(c, result.Token.TokenValue)
	goviewOK(c, result)
}

// goviewLogout 负责清除 GoView 会话 Cookie。
func (h *apiHandler) goviewLogout(c *gin.Context) {
	h.clearGoviewSessionCookie(c)
	goviewOK(c, gin.H{})
}

// goviewGetOssInfo 负责返回 GoView 上传文件访问基地址。
func (h *apiHandler) goviewGetOssInfo(c *gin.Context) {
	goviewOK(c, h.services.Goview.GetOssInfo(buildRequestBaseURL(c)))
}

// goviewRegister 负责提供 GoView 独立登录页的注册兜底能力。
func (h *apiHandler) goviewRegister(c *gin.Context) {
	var req goviewRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "GoView 注册参数非法")
		return
	}

	user, err := h.services.Goview.Register(c.Request.Context(), service.GoviewRegisterInput{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
	})
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"nickname": user.DisplayName,
	})
}

// goviewCreateSSOTicket 负责为当前主平台登录用户签发一次性 GoView SSO 票据。
func (h *apiHandler) goviewCreateSSOTicket(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok || claims.UserID == 0 {
		goviewFail(c, 401, "当前主平台登录态无效，无法签发 GoView 单点登录票据")
		return
	}

	ticket, err := h.services.Goview.CreateSSOTicket(c.Request.Context(), claims.UserID)
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, gin.H{
		"ticket":    ticket,
		"expiresIn": 120,
	})
}

// goviewSSOLogin 负责消费主平台签发的 SSO 票据，并建立 GoView 会话。
func (h *apiHandler) goviewSSOLogin(c *gin.Context) {
	var req goviewSSOLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "GoView 单点登录参数非法")
		return
	}

	userID, err := h.services.Goview.ConsumeSSOTicket(c.Request.Context(), req.Ticket)
	if err != nil {
		goviewFail(c, 401, err.Error())
		return
	}

	result, err := h.services.Goview.LoginByUserID(c.Request.Context(), userID)
	if err != nil {
		goviewFail(c, 401, err.Error())
		return
	}

	h.setGoviewSessionCookie(c, result.Token.TokenValue)
	goviewOK(c, result)
}

// goviewGetSession 负责基于 GoView Cookie 恢复当前登录会话。
func (h *apiHandler) goviewGetSession(c *gin.Context) {
	tokenString, err := c.Cookie(goviewSessionCookieName)
	if err != nil || strings.TrimSpace(tokenString) == "" {
		goviewFail(c, 401, "当前不存在有效的 GoView 会话")
		return
	}

	result, err := h.services.Goview.BuildSessionResult(c.Request.Context(), tokenString)
	if err != nil {
		h.clearGoviewSessionCookie(c)
		goviewFail(c, 401, "当前 GoView 会话已失效，请重新登录")
		return
	}

	goviewOK(c, result)
}

// amisCreateSSOTicket 负责为当前主平台登录用户签发一次性 Amis SSO 票据。
func (h *apiHandler) amisCreateSSOTicket(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok || claims.UserID == 0 {
		goviewFail(c, 401, "当前主平台登录态无效，无法签发 Amis 单点登录票据")
		return
	}

	ticket, err := h.services.Amis.CreateSSOTicket(c.Request.Context(), claims.UserID)
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, gin.H{
		"ticket":    ticket,
		"expiresIn": 120,
	})
}

// amisSSOLogin 负责消费主平台签发的 SSO 票据，并建立 Amis 会话。
func (h *apiHandler) amisSSOLogin(c *gin.Context) {
	var req amisSSOLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "Amis 单点登录参数非法")
		return
	}

	userID, err := h.services.Amis.ConsumeSSOTicket(c.Request.Context(), req.Ticket)
	if err != nil {
		goviewFail(c, 401, err.Error())
		return
	}

	result, err := h.services.Amis.LoginByUserID(c.Request.Context(), userID)
	if err != nil {
		goviewFail(c, 401, err.Error())
		return
	}

	h.setAmisSessionCookie(c, result.Token.TokenValue)
	goviewOK(c, result)
}

// amisGetSession 负责基于 Amis Cookie 恢复当前登录会话。
func (h *apiHandler) amisGetSession(c *gin.Context) {
	tokenString, err := c.Cookie(amisSessionCookieName)
	if err != nil || strings.TrimSpace(tokenString) == "" {
		goviewFail(c, 401, "当前不存在有效的 Amis 会话")
		return
	}

	result, err := h.services.Amis.BuildSessionResult(c.Request.Context(), tokenString)
	if err != nil {
		h.clearAmisSessionCookie(c)
		goviewFail(c, 401, "当前 Amis 会话已失效，请重新登录")
		return
	}

	goviewOK(c, result)
}

// amisGetProjectPage 负责返回指定应用项目对应的 Amis 页面配置。
func (h *apiHandler) amisGetProjectPage(c *gin.Context) {
	var query amisProjectPageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		goviewFail(c, 400, "查询 Amis 页面参数非法")
		return
	}

	result, err := h.services.Amis.GetProjectPage(c.Request.Context(), query.ProjectID)
	if err != nil {
		if service.IsAccessError(err) {
			goviewFail(c, 403, err.Error())
			return
		}
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, result)
}

// amisSaveProjectPage 负责保存指定应用项目的 Amis 页面配置。
func (h *apiHandler) amisSaveProjectPage(c *gin.Context) {
	var req amisProjectPageSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "保存 Amis 页面参数非法")
		return
	}

	result, err := h.services.Amis.SaveProjectPage(c.Request.Context(), service.AmisProjectPageSaveInput{
		ProjectID:  req.ProjectID,
		SchemaJSON: req.SchemaJSON,
		UpdatedBy:  h.currentAmisDisplayName(c),
	})
	if err != nil {
		if service.IsAccessError(err) {
			goviewFail(c, 403, err.Error())
			return
		}
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, result)
}

// amisResetProjectPage 负责把指定应用项目恢复为默认页面。
func (h *apiHandler) amisResetProjectPage(c *gin.Context) {
	var req amisProjectPageResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "重置 Amis 页面参数非法")
		return
	}

	result, err := h.services.Amis.ResetProjectPage(c.Request.Context(), req.ProjectID, h.currentAmisDisplayName(c))
	if err != nil {
		if service.IsAccessError(err) {
			goviewFail(c, 403, err.Error())
			return
		}
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, result)
}

// goviewCreateProject 负责创建 GoView 大屏项目。
func (h *apiHandler) goviewCreateProject(c *gin.Context) {
	var req goviewProjectCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "创建 GoView 项目参数非法")
		return
	}

	project, err := h.services.Goview.CreateProject(c.Request.Context(), service.GoviewProjectCreateInput{
		ProjectName: req.ProjectName,
		Remarks:     req.Remarks,
		IndexImage:  req.IndexImage,
	}, currentGoviewUserID(c))
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, project)
}

// goviewEditProject 负责保存 GoView 项目基础信息。
func (h *apiHandler) goviewEditProject(c *gin.Context) {
	var req goviewProjectEditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "保存 GoView 项目参数非法")
		return
	}

	project, err := h.services.Goview.EditProject(c.Request.Context(), service.GoviewProjectEditInput{
		ID:          req.ID,
		ProjectName: req.ProjectName,
		Remarks:     req.Remarks,
		IndexImage:  req.IndexImage,
	}, currentGoviewUserID(c))
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, project)
}

// goviewDeleteProject 负责软删除 GoView 项目。
func (h *apiHandler) goviewDeleteProject(c *gin.Context) {
	projectID := strings.TrimSpace(strings.Split(c.Query("ids"), ",")[0])
	project, err := h.services.Goview.DeleteProject(c.Request.Context(), projectID, currentGoviewUserID(c))
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, project)
}

// goviewListProjects 负责返回 GoView 项目分页列表。
func (h *apiHandler) goviewListProjects(c *gin.Context) {
	var query goviewProjectListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		goviewFail(c, 400, "查询 GoView 项目列表参数非法")
		return
	}

	pageSize := query.PageSize
	if pageSize == 0 {
		pageSize = query.Limit
	}

	userID := currentGoviewUserID(c)
	result, err := h.services.Goview.ListProjects(c.Request.Context(), service.GoviewProjectListQuery{
		Page:       query.Page,
		PageSize:   pageSize,
		CreateUser: &userID,
	})
	if err != nil {
		goviewFail(c, 500, err.Error())
		return
	}

	goviewOK(c, result)
}

// goviewPublishProject 负责切换 GoView 项目发布状态。
func (h *apiHandler) goviewPublishProject(c *gin.Context) {
	var req goviewProjectPublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		goviewFail(c, 400, "切换 GoView 项目发布状态参数非法")
		return
	}

	project, err := h.services.Goview.PublishProject(c.Request.Context(), service.GoviewPublishInput{
		ID:    req.ID,
		State: req.State,
	}, currentGoviewUserID(c))
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, project)
}

// goviewUploadFile 负责上传 GoView 项目封面图等静态资源。
func (h *apiHandler) goviewUploadFile(c *gin.Context) {
	fileHeader, err := c.FormFile("object")
	if err != nil {
		goviewFail(c, 400, "GoView 上传文件参数非法")
		return
	}

	record, err := h.services.Goview.UploadFile(fileHeader, "./static/uploads/goview")
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, gin.H{
		"id":           record.ID,
		"fileName":     record.FileName,
		"fileSize":     record.FileSize,
		"fileSuffix":   record.FileSuffix,
		"virtualKey":   record.VirtualKey,
		"relativePath": record.RelativePath,
		"absolutePath": record.AbsolutePath,
		"fileurl":      buildRequestBaseURL(c) + "/static/uploads/goview/" + record.FileName,
	})
}

// goviewGetProjectData 负责为 GoView 预览页返回项目数据，保留免登录访问能力。
func (h *apiHandler) goviewGetProjectData(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("projectId"))
	detail, err := h.services.Goview.GetProjectData(c.Request.Context(), projectID)
	if err != nil {
		goviewFail(c, 404, err.Error())
		return
	}

	goviewOK(c, detail)
}

// goviewSaveProjectData 负责保存 GoView 画布 JSON 内容。
func (h *apiHandler) goviewSaveProjectData(c *gin.Context) {
	projectID := strings.TrimSpace(c.PostForm("projectId"))
	content := c.PostForm("content")
	if projectID == "" {
		goviewFail(c, 400, "GoView 项目 ID 不能为空")
		return
	}

	projectData, err := h.services.Goview.SaveProjectData(c.Request.Context(), service.GoviewSaveProjectDataInput{
		ProjectID: projectID,
		Content:   content,
		UserID:    currentGoviewUserID(c),
	})
	if err != nil {
		goviewFail(c, 400, err.Error())
		return
	}

	goviewOK(c, projectData)
}

// currentGoviewUserID 负责从当前请求上下文中读取 GoView 用户 ID。
func currentGoviewUserID(c *gin.Context) uint {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok || claims.UserID == 0 {
		return 0
	}

	return claims.UserID
}

// currentAmisDisplayName 负责读取当前 Amis 会话用户名称，供保存记录写入审计信息。
func (h *apiHandler) currentAmisDisplayName(c *gin.Context) string {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok || claims.UserID == 0 {
		return "系统管理员"
	}

	sessionUser, err := h.services.Auth.GetSessionUser(c.Request.Context(), claims.UserID)
	if err != nil || strings.TrimSpace(sessionUser.DisplayName) == "" {
		return claims.Username
	}

	return sessionUser.DisplayName
}

// setGoviewSessionCookie 负责写入 GoView 子系统自己的 HttpOnly Cookie。
func (h *apiHandler) setGoviewSessionCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     goviewSessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(h.services.Auth.AccessTokenTTLSeconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}

// setAmisSessionCookie 负责写入 Amis 子系统自己的 HttpOnly Cookie。
func (h *apiHandler) setAmisSessionCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     amisSessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(h.services.Auth.AccessTokenTTLSeconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}

// clearGoviewSessionCookie 负责清理失效的 GoView 会话 Cookie。
func (h *apiHandler) clearGoviewSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     goviewSessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}

// clearAmisSessionCookie 负责清理失效的 Amis 会话 Cookie。
func (h *apiHandler) clearAmisSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     amisSessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,
	})
}

// buildRequestBaseURL 负责按当前请求推导静态资源访问根地址。
func buildRequestBaseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if forwardedProto := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")); forwardedProto != "" {
		scheme = forwardedProto
	}

	host := strings.TrimSpace(c.GetHeader("X-Forwarded-Host"))
	if host == "" {
		host = c.Request.Host
	}

	return fmt.Sprintf("%s://%s", scheme, host)
}

func (h *apiHandler) listUsers(c *gin.Context) {
	var query listQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户列表查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	users, err := h.services.Users.ListUsers(c.Request.Context(), service.UserListQuery{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Keyword:    query.Keyword,
		RoleCode:   query.RoleCode,
		Status:     query.Status,
		TenantCode: query.TenantCode,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询用户列表成功",
		"data":    users,
	})
}

// listRoles 负责返回角色权限分页列表。
func (h *apiHandler) listRoles(c *gin.Context) {
	var query listQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "角色列表查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	roles, err := h.services.Roles.ListRoles(c.Request.Context(), service.RoleListQuery{
		Page:     query.Page,
		PageSize: query.PageSize,
		Keyword:  query.Keyword,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询角色列表成功",
		"data":    roles,
	})
}

// createRole 负责创建新的角色定义。
func (h *apiHandler) createRole(c *gin.Context) {
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建角色参数非法",
			"error":   err.Error(),
		})
		return
	}

	role, err := h.services.Roles.CreateRole(c.Request.Context(), service.RoleInput{
		Code:            req.Code,
		Name:            req.Name,
		Description:     req.Description,
		PermissionCodes: req.PermissionCodes,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建角色成功",
		"data":    role,
	})
}

// updateRole 负责更新指定角色的权限配置。
func (h *apiHandler) updateRole(c *gin.Context) {
	roleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "角色 ID 非法",
		})
		return
	}

	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存角色参数非法",
			"error":   err.Error(),
		})
		return
	}

	role, err := h.services.Roles.UpdateRole(c.Request.Context(), uint(roleID), service.RoleInput{
		Code:            req.Code,
		Name:            req.Name,
		Description:     req.Description,
		PermissionCodes: req.PermissionCodes,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存角色成功",
		"data":    role,
	})
}

// listTenants 负责返回多租户工作空间分页列表。
func (h *apiHandler) listTenants(c *gin.Context) {
	var query tenantListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "租户列表查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	tenants, err := h.services.Tenants.ListTenants(c.Request.Context(), service.TenantListQuery{
		Page:     query.Page,
		PageSize: query.PageSize,
		Keyword:  query.Keyword,
		Status:   query.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询租户列表成功",
		"data":    tenants,
	})
}

// createTenant 负责创建新的租户工作空间。
func (h *apiHandler) createTenant(c *gin.Context) {
	var req tenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建租户参数非法",
			"error":   err.Error(),
		})
		return
	}

	tenant, err := h.services.Tenants.CreateTenant(c.Request.Context(), service.TenantInput{
		TenantCode:    req.TenantCode,
		Name:          req.Name,
		WorkspaceName: req.WorkspaceName,
		Status:        req.Status,
		OwnerName:     req.OwnerName,
		MemberCount:   req.MemberCount,
		ProjectCount:  req.ProjectCount,
		Description:   req.Description,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建租户成功",
		"data":    tenant,
	})
}

// updateTenant 负责保存指定租户工作空间配置。
func (h *apiHandler) updateTenant(c *gin.Context) {
	tenantID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "租户 ID 非法",
		})
		return
	}

	var req tenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存租户参数非法",
			"error":   err.Error(),
		})
		return
	}

	tenant, err := h.services.Tenants.UpdateTenant(c.Request.Context(), uint(tenantID), service.TenantInput{
		TenantCode:    req.TenantCode,
		Name:          req.Name,
		WorkspaceName: req.WorkspaceName,
		Status:        req.Status,
		OwnerName:     req.OwnerName,
		MemberCount:   req.MemberCount,
		ProjectCount:  req.ProjectCount,
		Description:   req.Description,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存租户成功",
		"data":    tenant,
	})
}

// switchTenant 负责切换当前激活的多租户工作空间。
func (h *apiHandler) switchTenant(c *gin.Context) {
	tenantID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "租户 ID 非法",
		})
		return
	}

	tenant, err := h.services.Tenants.SwitchTenant(c.Request.Context(), uint(tenantID))
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	claimsValue, exists := c.Get(middleware.ContextClaimsKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "缺少认证上下文",
		})
		return
	}
	claims, ok := claimsValue.(*auth.Claims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "认证上下文类型非法",
		})
		return
	}

	currentUser, err := h.services.Auth.GetSessionUser(c.Request.Context(), claims.UserID)
	if err != nil {
		writeServiceError(c, err, http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "切换当前工作空间成功",
		"data": gin.H{
			"tenant": tenant,
			"user":   currentUser,
		},
	})
	c.Set("audit_detail_override", fmt.Sprintf("工作空间切换成功，当前工作空间已切换为 %s", tenant.TenantCode))
}

func (h *apiHandler) createUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建用户参数非法",
			"error":   err.Error(),
		})
		return
	}

	user, err := h.services.Users.CreateUser(c.Request.Context(), service.CreateUserInput{
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Email:       req.Email,
		Password:    req.Password,
		RoleCode:    req.RoleCode,
		TenantCode:  req.TenantCode,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建用户成功",
		"data":    user,
	})
}

func (h *apiHandler) updateUserStatus(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户 ID 非法",
		})
		return
	}

	var req updateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户状态参数非法",
			"error":   err.Error(),
		})
		return
	}

	user, err := h.services.Users.UpdateStatus(
		c.Request.Context(),
		uint(userID),
		req.Status,
	)
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "更新用户状态成功",
		"data":    user,
	})
}

func (h *apiHandler) deleteUser(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户 ID 非法",
		})
		return
	}

	if err := h.services.Users.DeleteUser(c.Request.Context(), uint(userID)); err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除用户成功",
	})
}

func (h *apiHandler) resetUserPassword(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "用户 ID 非法",
		})
		return
	}

	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "重置密码参数非法",
			"error":   err.Error(),
		})
		return
	}

	if err := h.services.Users.ResetPassword(
		c.Request.Context(),
		uint(userID),
		req.NewPassword,
	); err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "重置用户密码成功",
	})
}

func (h *apiHandler) listDevices(c *gin.Context) {
	var query listQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备列表查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	devices, err := h.services.Devices.ListDevices(c.Request.Context(), service.DeviceListQuery{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Keyword:    query.Keyword,
		Status:     query.Status,
		Category:   query.Category,
		TenantCode: query.TenantCode,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询设备列表成功",
		"data":    devices,
	})
}

func (h *apiHandler) getDevice(c *gin.Context) {
	deviceID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备 ID 非法",
		})
		return
	}

	device, err := h.services.Devices.GetDevice(c.Request.Context(), uint(deviceID))
	if err != nil {
		writeServiceError(c, err, http.StatusNotFound)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询设备详情成功",
		"data":    device,
	})
}

func (h *apiHandler) createDevice(c *gin.Context) {
	var req deviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建设备参数非法",
			"error":   err.Error(),
		})
		return
	}

	device, err := h.services.Devices.CreateDevice(c.Request.Context(), service.DeviceInput{
		Name:        req.Name,
		ProductKey:  req.ProductKey,
		Category:    req.Category,
		TenantCode:  req.TenantCode,
		GroupName:   req.GroupName,
		Tags:        req.Tags,
		Status:      req.Status,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建设备成功",
		"data":    device,
	})
}

func (h *apiHandler) updateDevice(c *gin.Context) {
	deviceID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备 ID 非法",
		})
		return
	}

	var req deviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "更新设备参数非法",
			"error":   err.Error(),
		})
		return
	}

	device, err := h.services.Devices.UpdateDevice(c.Request.Context(), uint(deviceID), service.DeviceInput{
		Name:        req.Name,
		ProductKey:  req.ProductKey,
		Category:    req.Category,
		TenantCode:  req.TenantCode,
		GroupName:   req.GroupName,
		Tags:        req.Tags,
		Status:      req.Status,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "更新设备成功",
		"data":    device,
	})
}

func (h *apiHandler) controlDevice(c *gin.Context) {
	deviceID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备 ID 非法",
		})
		return
	}

	var req deviceControlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备控制参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.Devices.ControlDevice(c.Request.Context(), uint(deviceID), service.DeviceControlInput{
		Command: req.Command,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "设备远程控制成功",
		"data":    result,
	})
}

func (h *apiHandler) deleteDevice(c *gin.Context) {
	deviceID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备 ID 非法",
		})
		return
	}

	if err := h.services.Devices.DeleteDevice(c.Request.Context(), uint(deviceID)); err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除设备成功",
	})
}

func (h *apiHandler) getDeviceGatewayOverview(c *gin.Context) {
	overview, err := h.services.DeviceGateway.GetOverview(c.Request.Context())
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询设备接入网关成功",
		"data":    overview,
	})
}

func (h *apiHandler) updateDeviceGateway(c *gin.Context) {
	gatewayID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "网关 ID 非法",
		})
		return
	}

	var req deviceGatewayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存网关参数非法",
			"error":   err.Error(),
		})
		return
	}

	overview, err := h.services.DeviceGateway.UpdateGateway(c.Request.Context(), uint(gatewayID), service.DeviceGatewayInput{
		Name:        req.Name,
		Status:      req.Status,
		Host:        req.Host,
		Port:        req.Port,
		Description: req.Description,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存设备接入网关成功",
		"data":    overview,
	})
}

func (h *apiHandler) listDeviceModels(c *gin.Context) {
	var query deviceModelListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备模型筛选参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.DeviceModels.ListDeviceModels(c.Request.Context(), service.DeviceModelListQuery{
		Page:     query.Page,
		PageSize: query.PageSize,
		Keyword:  query.Keyword,
		Category: query.Category,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询设备模型列表成功",
		"data":    result,
	})
}

func (h *apiHandler) createDeviceModel(c *gin.Context) {
	var req deviceModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建设备模型参数非法",
			"error":   err.Error(),
		})
		return
	}

	item, err := h.services.DeviceModels.CreateDeviceModel(c.Request.Context(), service.DeviceModelInput{
		Name:          req.Name,
		ModelCode:     req.ModelCode,
		Category:      req.Category,
		PropertyCodes: req.PropertyCodes,
		FunctionCodes: req.FunctionCodes,
		EventCodes:    req.EventCodes,
		Description:   req.Description,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建设备模型成功",
		"data":    item,
	})
}

func (h *apiHandler) updateDeviceModel(c *gin.Context) {
	modelID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备模型 ID 非法",
		})
		return
	}

	var req deviceModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存设备模型参数非法",
			"error":   err.Error(),
		})
		return
	}

	item, err := h.services.DeviceModels.UpdateDeviceModel(c.Request.Context(), uint(modelID), service.DeviceModelInput{
		Name:          req.Name,
		ModelCode:     req.ModelCode,
		Category:      req.Category,
		PropertyCodes: req.PropertyCodes,
		FunctionCodes: req.FunctionCodes,
		EventCodes:    req.EventCodes,
		Description:   req.Description,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存设备模型成功",
		"data":    item,
	})
}

func (h *apiHandler) deleteDeviceModel(c *gin.Context) {
	modelID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备模型 ID 非法",
		})
		return
	}

	if err := h.services.DeviceModels.DeleteDeviceModel(c.Request.Context(), uint(modelID)); err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除设备模型成功",
	})
}

// getAPIPlatformOverview 负责返回 API 开放平台总览页所需统计数据。
func (h *apiHandler) getAPIPlatformOverview(c *gin.Context) {
	// 总览统计由统一服务生成，避免前端在多个 API 页面里重复计算。
	overview := h.services.APIPlatform.GetOverview(c.Request.Context())

	c.JSON(http.StatusOK, gin.H{
		"message": "查询API开放平台总览成功",
		"data":    overview,
	})
}

// listAPIPlatformREST 负责返回 RESTful API 接口目录。
func (h *apiHandler) listAPIPlatformREST(c *gin.Context) {
	// REST 文档数据统一从后端输出，便于总览、文档页与调试工具复用同一份元数据。
	catalog := h.services.APIPlatform.ListRESTEndpoints(c.Request.Context())

	c.JSON(http.StatusOK, gin.H{
		"message": "查询RESTful接口文档成功",
		"data":    catalog,
	})
}

// getAPIPlatformWebSocket 负责返回 WebSocket 接口文档页所需内容。
func (h *apiHandler) getAPIPlatformWebSocket(c *gin.Context) {
	// 文档中包含连接地址、事件列表和接入步骤，便于验收时快速演示。
	document := h.services.APIPlatform.GetWebSocketDocument(c.Request.Context())

	c.JSON(http.StatusOK, gin.H{
		"message": "查询WebSocket接口文档成功",
		"data":    document,
	})
}

// getAPIPlatformMQTT 负责返回 MQTT 接口文档页所需内容。
func (h *apiHandler) getAPIPlatformMQTT(c *gin.Context) {
	// MQTT 文档聚焦 Topic、发布方向和示例报文，用于设备接入和联动说明。
	document := h.services.APIPlatform.GetMQTTDocument(c.Request.Context())

	c.JSON(http.StatusOK, gin.H{
		"message": "查询MQTT接口文档成功",
		"data":    document,
	})
}

// getAPIPlatformDocs 负责返回完整 API 文档页所需章节内容。
func (h *apiHandler) getAPIPlatformDocs(c *gin.Context) {
	// 完整文档页由后端统一组织章节和错误码，便于后续继续扩充说明。
	documentation := h.services.APIPlatform.GetDocumentation(c.Request.Context())

	c.JSON(http.StatusOK, gin.H{
		"message": "查询API文档成功",
		"data":    documentation,
	})
}

// executeAPIPlatformDebugger 负责执行 API 开放平台内部 REST 调试请求。
func (h *apiHandler) executeAPIPlatformDebugger(c *gin.Context) {
	var req apiPlatformDebuggerExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "API 调试请求参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.APIPlatform.ExecuteDebugger(c.Request.Context(), service.APIDebuggerExecuteRequest{
		EntryID:     req.EntryID,
		Method:      req.Method,
		PathParams:  req.PathParams,
		QueryParams: req.QueryParams,
		Headers:     req.Headers,
		BodyText:    req.BodyText,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "API 调试执行成功",
		"data":    result,
	})
}

// openAPIPlatformWebSocketSession 负责创建或关闭 API 开放平台 WebSocket 调试会话。
func (h *apiHandler) openAPIPlatformWebSocketSession(c *gin.Context) {
	var req apiPlatformRealtimeSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "WebSocket 调试会话参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.APIPlatform.OpenWebSocketSession(c.Request.Context(), service.APIWebSocketSessionRequest{
		EntryID: req.EntryID,
		Action:  req.Action,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "WebSocket 调试会话执行成功",
		"data":    result,
	})
}

// executeAPIPlatformMQTTSession 负责执行 API 开放平台 MQTT 平台内调试动作。
func (h *apiHandler) executeAPIPlatformMQTTSession(c *gin.Context) {
	var req apiPlatformMQTTSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "MQTT 调试会话参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.APIPlatform.ExecuteMQTTSession(c.Request.Context(), service.APIMQTTSessionRequest{
		EntryID: req.EntryID,
		Action:  req.Action,
		Payload: req.Payload,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "MQTT 调试动作执行成功",
		"data":    result,
	})
}

// initOnlineIDESession 负责校验当前登录态，并生成自动登录在线 IDE 的中转页。
func (h *apiHandler) initOnlineIDESession(c *gin.Context) {
	accessToken := strings.TrimSpace(c.Query("access_token"))
	if accessToken == "" {
		accessToken = extractAccessToken(c)
	}
	if accessToken == "" {
		c.String(http.StatusUnauthorized, "缺少在线 IDE 访问令牌")
		return
	}

	if _, err := h.services.Auth.ParseAccessToken(accessToken); err != nil {
		c.String(http.StatusUnauthorized, "当前登录态无效，无法打开在线 IDE")
		return
	}

	baseURL := strings.TrimRight(strings.TrimSpace(h.cfg.IDE.BaseURL), "/")
	password := h.cfg.IDE.Password
	if baseURL == "" || password == "" {
		c.String(http.StatusServiceUnavailable, "在线 IDE 尚未配置完成")
		return
	}

	loginURL, err := url.Parse(baseURL + "/login")
	if err != nil {
		c.String(http.StatusInternalServerError, "在线 IDE 登录地址解析失败")
		return
	}
	workspaceURL := baseURL + "/"

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Header("Referrer-Policy", "no-referrer")
	c.String(http.StatusOK, fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <meta name="referrer" content="no-referrer" />
  <title>在线 IDE 自动登录中</title>
  <style>
    body { margin: 0; min-height: 100vh; display: flex; align-items: center; justify-content: center; background: #f5f7fa; color: #1f2937; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; }
    .card { width: min(520px, calc(100vw - 32px)); padding: 28px 24px; border-radius: 18px; background: #fff; box-shadow: 0 12px 32px rgba(15, 23, 42, 0.08); }
    .title { margin: 0 0 12px; font-size: 20px; font-weight: 600; }
    .desc { margin: 0; line-height: 1.8; color: #4b5563; }
    .actions { margin-top: 18px; display: flex; gap: 12px; flex-wrap: wrap; }
    .button { appearance: none; border: 0; border-radius: 10px; padding: 10px 16px; cursor: pointer; font-size: 14px; }
    .button-primary { background: #1677ff; color: #fff; }
    .button-default { background: #eef2ff; color: #1d4ed8; }
  </style>
</head>
<body>
  <div class="card">
    <h1 class="title">正在进入真实在线 IDE</h1>
    <p class="desc">系统正在使用服务端配置的默认密码自动登录公网 IDE。若浏览器阻止自动跳转，请点击下方按钮继续。</p>
    <div class="actions">
      <button class="button button-primary" type="button" onclick="submitLogin()">立即进入在线 IDE</button>
      <button class="button button-default" type="button" onclick="window.location.href='%s'">直接打开 IDE 首页</button>
    </div>
  </div>
  <form id="ide-login-form" action="%s" method="post" style="display:none;">
    <input type="hidden" name="password" value="%s" />
  </form>
  <script>
    function submitLogin() {
      document.getElementById('ide-login-form').submit();
    }
    window.history.replaceState({}, '', '%s');
    window.setTimeout(submitLogin, 120);
  </script>
</body>
</html>`, template.HTMLEscapeString(workspaceURL), template.HTMLEscapeString(loginURL.String()), template.HTMLEscapeString(password), template.HTMLEscapeString(c.Request.URL.Path)))
}

func (h *apiHandler) getBaaSSummary(c *gin.Context) {
	databaseSummary, err := h.services.BaaSDatabase.GetSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	storageSummary, err := h.services.BaaSStorage.GetSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	schedulerSummary, err := h.services.BaaSScheduler.GetSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	functionSummary, err := h.services.BaaSFunctions.GetSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	deployProfiles, err := h.services.BaaSDeploy.GetProfiles(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询 BaaS 服务层总览成功",
		"data": gin.H{
			"database":  databaseSummary,
			"functions": functionSummary,
			"storage":   storageSummary,
			"scheduler": schedulerSummary,
			"deploy": gin.H{
				"local_service_count":  len(deployProfiles.Local.Services),
				"cloud_service_count":  len(deployProfiles.Cloud.Services),
				"max_timeout_seconds":  deployProfiles.Local.MaxFunctionTimeoutSeconds,
				"database_capacity_gb": deployProfiles.Local.DatabaseCapacityGB,
			},
		},
	})
}

func (h *apiHandler) listBaaSFunctions(c *gin.Context) {
	var query baasFunctionListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云函数查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.BaaSFunctions.ListFunctions(c.Request.Context(), service.BaaSFunctionListQuery{
		Page:        query.Page,
		PageSize:    query.PageSize,
		Keyword:     query.Keyword,
		Runtime:     query.Runtime,
		Status:      query.Status,
		TriggerType: query.TriggerType,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询云函数列表成功",
		"data":    result,
	})
}

func (h *apiHandler) createBaaSFunction(c *gin.Context) {
	var req baasFunctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建云函数参数非法",
			"error":   err.Error(),
		})
		return
	}

	function, err := h.services.BaaSFunctions.CreateFunction(c.Request.Context(), service.BaaSFunctionInput{
		Name:           req.Name,
		FunctionCode:   req.FunctionCode,
		Runtime:        req.Runtime,
		Status:         req.Status,
		TriggerType:    req.TriggerType,
		TimeoutSeconds: req.TimeoutSeconds,
		EntryHandler:   req.EntryHandler,
		Description:    req.Description,
		SourceCode:     req.SourceCode,
		CreatedBy:      req.CreatedBy,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建云函数成功",
		"data":    function,
	})
}

func (h *apiHandler) updateBaaSFunction(c *gin.Context) {
	functionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云函数 ID 非法",
		})
		return
	}

	var req baasFunctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存云函数参数非法",
			"error":   err.Error(),
		})
		return
	}

	function, err := h.services.BaaSFunctions.UpdateFunction(c.Request.Context(), uint(functionID), service.BaaSFunctionInput{
		Name:           req.Name,
		FunctionCode:   req.FunctionCode,
		Runtime:        req.Runtime,
		Status:         req.Status,
		TriggerType:    req.TriggerType,
		TimeoutSeconds: req.TimeoutSeconds,
		EntryHandler:   req.EntryHandler,
		Description:    req.Description,
		SourceCode:     req.SourceCode,
		CreatedBy:      req.CreatedBy,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存云函数成功",
		"data":    function,
	})
}

func (h *apiHandler) deleteBaaSFunction(c *gin.Context) {
	functionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云函数 ID 非法",
		})
		return
	}

	if err := h.services.BaaSFunctions.DeleteFunction(c.Request.Context(), uint(functionID)); err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除云函数成功",
	})
}

func (h *apiHandler) runBaaSFunction(c *gin.Context) {
	functionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云函数 ID 非法",
		})
		return
	}

	var req baasFunctionRunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "执行云函数参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.BaaSFunctions.RunFunction(c.Request.Context(), uint(functionID), service.BaaSFunctionRunInput{
		PayloadJSON: req.PayloadJSON,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "执行云函数成功",
		"data":    result,
	})
}

func (h *apiHandler) getBaaSDeployProfiles(c *gin.Context) {
	profiles, err := h.services.BaaSDeploy.GetProfiles(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询本地部署方案成功",
		"data":    profiles,
	})
}

func (h *apiHandler) exportBaaSDeployProfile(c *gin.Context) {
	var query baasDeployExportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "导出本地部署文件参数非法",
			"error":   err.Error(),
		})
		return
	}

	content, contentType, filename, err := h.services.BaaSDeploy.ExportProfileContent(c.Request.Context(), query.Target, query.Type)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.String(http.StatusOK, content)
}

func (h *apiHandler) listBaaSCollections(c *gin.Context) {
	var query baasCollectionListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云端数据库集合查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.BaaSDatabase.ListCollections(c.Request.Context(), service.BaaSCollectionListQuery{
		Page:     query.Page,
		PageSize: query.PageSize,
		Keyword:  query.Keyword,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询云端数据库集合成功",
		"data":    result,
	})
}

func (h *apiHandler) createBaaSCollection(c *gin.Context) {
	var req baasCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建云端数据库集合参数非法",
			"error":   err.Error(),
		})
		return
	}

	collection, err := h.services.BaaSDatabase.CreateCollection(c.Request.Context(), service.BaaSCollectionInput{
		Name:           req.Name,
		CollectionCode: req.CollectionCode,
		Description:    req.Description,
		SchemaJSON:     req.SchemaJSON,
		StorageQuotaGB: req.StorageQuotaGB,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建云端数据库集合成功",
		"data":    collection,
	})
}

func (h *apiHandler) updateBaaSCollection(c *gin.Context) {
	collectionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云端数据库集合 ID 非法",
		})
		return
	}

	var req baasCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存云端数据库集合参数非法",
			"error":   err.Error(),
		})
		return
	}

	collection, err := h.services.BaaSDatabase.UpdateCollection(c.Request.Context(), uint(collectionID), service.BaaSCollectionInput{
		Name:           req.Name,
		CollectionCode: req.CollectionCode,
		Description:    req.Description,
		SchemaJSON:     req.SchemaJSON,
		StorageQuotaGB: req.StorageQuotaGB,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存云端数据库集合成功",
		"data":    collection,
	})
}

func (h *apiHandler) deleteBaaSCollection(c *gin.Context) {
	collectionID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云端数据库集合 ID 非法",
		})
		return
	}

	if err := h.services.BaaSDatabase.DeleteCollection(c.Request.Context(), uint(collectionID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除云端数据库集合成功",
	})
}

func (h *apiHandler) listBaaSRecords(c *gin.Context) {
	var query baasRecordListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云端数据库记录查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.BaaSDatabase.ListRecords(c.Request.Context(), service.BaaSRecordListQuery{
		CollectionID: query.CollectionID,
		Page:         query.Page,
		PageSize:     query.PageSize,
		Keyword:      query.Keyword,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询云端数据库记录成功",
		"data":    result,
	})
}

func (h *apiHandler) createBaaSRecord(c *gin.Context) {
	var req baasRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建云端数据库记录参数非法",
			"error":   err.Error(),
		})
		return
	}

	record, err := h.services.BaaSDatabase.CreateRecord(c.Request.Context(), service.BaaSRecordInput{
		CollectionID: req.CollectionID,
		RecordKey:    req.RecordKey,
		Title:        req.Title,
		Payload:      []byte(req.PayloadJSON),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建云端数据库记录成功",
		"data":    record,
	})
}

func (h *apiHandler) updateBaaSRecord(c *gin.Context) {
	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云端数据库记录 ID 非法",
		})
		return
	}

	var req baasRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存云端数据库记录参数非法",
			"error":   err.Error(),
		})
		return
	}

	record, err := h.services.BaaSDatabase.UpdateRecord(c.Request.Context(), uint(recordID), service.BaaSRecordInput{
		CollectionID: req.CollectionID,
		RecordKey:    req.RecordKey,
		Title:        req.Title,
		Payload:      []byte(req.PayloadJSON),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存云端数据库记录成功",
		"data":    record,
	})
}

func (h *apiHandler) deleteBaaSRecord(c *gin.Context) {
	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "云端数据库记录 ID 非法",
		})
		return
	}

	collectionID, err := strconv.ParseUint(c.Query("collectionId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "删除记录时必须提供 collectionId",
		})
		return
	}

	if err := h.services.BaaSDatabase.DeleteRecord(c.Request.Context(), uint(recordID), uint(collectionID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除云端数据库记录成功",
	})
}

func (h *apiHandler) listBaaSFiles(c *gin.Context) {
	var query baasStorageListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "对象存储文件查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.BaaSStorage.ListFiles(c.Request.Context(), service.BaaSObjectFileListQuery{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Keyword:    query.Keyword,
		Category:   query.Category,
		BucketName: query.BucketName,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询对象存储文件成功",
		"data":    result,
	})
}

func (h *apiHandler) uploadBaaSFile(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "上传对象存储文件参数非法",
			"error":   err.Error(),
		})
		return
	}

	file, err := h.services.BaaSStorage.UploadFile(c.Request.Context(), service.BaaSUploadObjectInput{
		BucketName: c.PostForm("bucket_name"),
		Category:   c.PostForm("category"),
		UploadedBy: c.PostForm("uploaded_by"),
		FileHeader: fileHeader,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "上传对象存储文件成功",
		"data":    file,
	})
}

func (h *apiHandler) downloadBaaSFile(c *gin.Context) {
	fileID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "对象存储文件 ID 非法",
		})
		return
	}

	file, reader, err := h.services.BaaSStorage.OpenFileForDownload(c.Request.Context(), uint(fileID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}
	defer reader.Close()

	contentType := strings.TrimSpace(file.ContentType)
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	c.DataFromReader(
		http.StatusOK,
		file.SizeBytes,
		contentType,
		reader,
		map[string]string{
			"Content-Disposition": fmt.Sprintf(`attachment; filename="%s"`, file.FileName),
		},
	)
}

func (h *apiHandler) deleteBaaSFile(c *gin.Context) {
	fileID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "对象存储文件 ID 非法",
		})
		return
	}

	if err := h.services.BaaSStorage.DeleteFile(c.Request.Context(), uint(fileID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除对象存储文件成功",
	})
}

func (h *apiHandler) listBaaSTasks(c *gin.Context) {
	var query baasSchedulerTaskListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "定时任务查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.BaaSScheduler.ListTasks(c.Request.Context(), service.BaaSScheduledTaskListQuery{
		Page:     query.Page,
		PageSize: query.PageSize,
		Keyword:  query.Keyword,
		TaskType: query.TaskType,
		Status:   query.Status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询定时任务成功",
		"data":    result,
	})
}

func (h *apiHandler) createBaaSTask(c *gin.Context) {
	var req baasSchedulerTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建定时任务参数非法",
			"error":   err.Error(),
		})
		return
	}

	task, err := h.services.BaaSScheduler.CreateTask(c.Request.Context(), service.BaaSScheduledTaskInput{
		Name:            req.Name,
		TaskCode:        req.TaskCode,
		TaskType:        req.TaskType,
		Status:          req.Status,
		IntervalMinutes: req.IntervalMinutes,
		TargetValue:     req.TargetValue,
		ActionSummary:   req.ActionSummary,
		CreatedBy:       req.CreatedBy,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建定时任务成功",
		"data":    task,
	})
}

func (h *apiHandler) updateBaaSTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "定时任务 ID 非法",
		})
		return
	}

	var req baasSchedulerTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存定时任务参数非法",
			"error":   err.Error(),
		})
		return
	}

	task, err := h.services.BaaSScheduler.UpdateTask(c.Request.Context(), uint(taskID), service.BaaSScheduledTaskInput{
		Name:            req.Name,
		TaskCode:        req.TaskCode,
		TaskType:        req.TaskType,
		Status:          req.Status,
		IntervalMinutes: req.IntervalMinutes,
		TargetValue:     req.TargetValue,
		ActionSummary:   req.ActionSummary,
		CreatedBy:       req.CreatedBy,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存定时任务成功",
		"data":    task,
	})
}

func (h *apiHandler) deleteBaaSTask(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "定时任务 ID 非法",
		})
		return
	}

	if err := h.services.BaaSScheduler.DeleteTask(c.Request.Context(), uint(taskID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除定时任务成功",
	})
}

func (h *apiHandler) runBaaSTaskNow(c *gin.Context) {
	taskID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "定时任务 ID 非法",
		})
		return
	}

	task, err := h.services.BaaSScheduler.RunTaskNow(c.Request.Context(), uint(taskID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "手动执行定时任务成功",
		"data":    task,
	})
}

// getDataCollectionSummary 负责返回数据采集页顶部统计卡。
func (h *apiHandler) getDataCollectionSummary(c *gin.Context) {
	summary, err := h.services.Data.GetCollectionSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询数据采集摘要成功",
		"data":    summary,
	})
}

// listDataCollectionRules 负责返回数据采集规则分页列表。
func (h *apiHandler) listDataCollectionRules(c *gin.Context) {
	var query dataCollectionRuleQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "数据采集规则查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.Data.ListCollectionRules(c.Request.Context(), service.DataCollectionRuleListQuery{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Keyword:    query.Keyword,
		Status:     query.Status,
		SourceType: query.SourceType,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询数据采集规则成功",
		"data":    result,
	})
}

// createDataCollectionRule 负责创建新的数据采集规则。
func (h *apiHandler) createDataCollectionRule(c *gin.Context) {
	var req dataCollectionRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建数据采集规则参数非法",
			"error":   err.Error(),
		})
		return
	}

	rule, err := h.services.Data.CreateCollectionRule(c.Request.Context(), service.DataCollectionRuleInput{
		Name:            req.Name,
		RuleCode:        req.RuleCode,
		SourceType:      req.SourceType,
		MetricTypes:     req.MetricTypes,
		TenantCode:      req.TenantCode,
		DeviceIDs:       req.DeviceIDs,
		IntervalSeconds: req.IntervalSeconds,
		Status:          req.Status,
		CreatedBy:       req.CreatedBy,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建数据采集规则成功",
		"data":    rule,
	})
}

// updateDataCollectionRule 负责保存指定数据采集规则。
func (h *apiHandler) updateDataCollectionRule(c *gin.Context) {
	ruleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "数据采集规则 ID 非法",
		})
		return
	}

	var req dataCollectionRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存数据采集规则参数非法",
			"error":   err.Error(),
		})
		return
	}

	rule, err := h.services.Data.UpdateCollectionRule(c.Request.Context(), uint(ruleID), service.DataCollectionRuleInput{
		Name:            req.Name,
		RuleCode:        req.RuleCode,
		SourceType:      req.SourceType,
		MetricTypes:     req.MetricTypes,
		TenantCode:      req.TenantCode,
		DeviceIDs:       req.DeviceIDs,
		IntervalSeconds: req.IntervalSeconds,
		Status:          req.Status,
		CreatedBy:       req.CreatedBy,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存数据采集规则成功",
		"data":    rule,
	})
}

// deleteDataCollectionRule 负责删除数据采集规则。
func (h *apiHandler) deleteDataCollectionRule(c *gin.Context) {
	ruleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "数据采集规则 ID 非法",
		})
		return
	}

	if err := h.services.Data.DeleteCollectionRule(c.Request.Context(), uint(ruleID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除数据采集规则成功",
	})
}

// listDataCollectionLogs 负责返回设备采集日志流。
func (h *apiHandler) listDataCollectionLogs(c *gin.Context) {
	var query dataCollectionLogQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "数据采集日志查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.Data.ListCollectionLogs(c.Request.Context(), service.DataCollectionLogQuery{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Keyword:    query.Keyword,
		SourceType: query.SourceType,
		DeviceID:   query.DeviceID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询数据采集日志成功",
		"data":    result,
	})
}

// getDataTimeseriesOverview 负责返回时序数据库页总览信息。
func (h *apiHandler) getDataTimeseriesOverview(c *gin.Context) {
	overview, err := h.services.Data.GetTimeseriesOverview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询时序数据库总览成功",
		"data":    overview,
	})
}

// queryData 负责按条件查询设备采集数据。
func (h *apiHandler) queryData(c *gin.Context) {
	var query dataQueryRequest
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "数据查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.Data.QueryTelemetry(c.Request.Context(), service.DataQueryParams{
		Page:       query.Page,
		PageSize:   query.PageSize,
		DeviceID:   query.DeviceID,
		SourceType: query.SourceType,
		MetricType: query.MetricType,
		Keyword:    query.Keyword,
		StartAt:    query.StartAt,
		EndAt:      query.EndAt,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询数据成功",
		"data":    result,
	})
}

// getDataAnalytics 负责返回数据统计分析结果。
func (h *apiHandler) getDataAnalytics(c *gin.Context) {
	var query dataQueryRequest
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "统计分析参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.Data.GetAnalytics(c.Request.Context(), service.DataQueryParams{
		DeviceID:   query.DeviceID,
		SourceType: query.SourceType,
		MetricType: query.MetricType,
		Keyword:    query.Keyword,
		StartAt:    query.StartAt,
		EndAt:      query.EndAt,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询统计分析结果成功",
		"data":    result,
	})
}

// getDataVisualization 负责返回图表演示目录。
func (h *apiHandler) getDataVisualization(c *gin.Context) {
	catalog, err := h.services.Data.GetVisualizationCatalog(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询数据可视化目录成功",
		"data":    catalog,
	})
}

// exportData 负责导出数据查询结果。
func (h *apiHandler) exportData(c *gin.Context) {
	var query dataQueryRequest
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "数据导出参数非法",
			"error":   err.Error(),
		})
		return
	}

	content, contentType, fileName, err := h.services.Data.ExportTelemetry(c.Request.Context(), service.DataQueryParams{
		DeviceID:   query.DeviceID,
		SourceType: query.SourceType,
		MetricType: query.MetricType,
		Keyword:    query.Keyword,
		StartAt:    query.StartAt,
		EndAt:      query.EndAt,
	}, query.Format)
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName))
	c.Data(http.StatusOK, contentType, content)
}

func (h *apiHandler) listDeviceAccessPolicies(c *gin.Context) {
	var query deviceAccessPolicyListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备访问策略查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	policies, err := h.services.DeviceAccess.ListPolicies(c.Request.Context(), service.DeviceAccessPolicyQuery{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Keyword:    query.Keyword,
		TenantCode: query.TenantCode,
		TargetType: query.TargetType,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询设备访问策略成功",
		"data":    policies,
	})
}

func (h *apiHandler) createDeviceAccessPolicy(c *gin.Context) {
	var req deviceAccessPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建设备访问策略参数非法",
			"error":   err.Error(),
		})
		return
	}

	policy, err := h.services.DeviceAccess.CreatePolicy(c.Request.Context(), service.DeviceAccessPolicyInput{
		TenantCode:  req.TenantCode,
		TargetType:  req.TargetType,
		TargetID:    req.TargetID,
		AccessLevel: req.AccessLevel,
		DeviceIDs:   req.DeviceIDs,
		Description: req.Description,
		CreatedBy:   req.CreatedBy,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建设备访问策略成功",
		"data":    policy,
	})
}

func (h *apiHandler) updateDeviceAccessPolicy(c *gin.Context) {
	policyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备访问策略 ID 非法",
		})
		return
	}

	var req deviceAccessPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存设备访问策略参数非法",
			"error":   err.Error(),
		})
		return
	}

	policy, err := h.services.DeviceAccess.UpdatePolicy(c.Request.Context(), uint(policyID), service.DeviceAccessPolicyInput{
		TenantCode:  req.TenantCode,
		TargetType:  req.TargetType,
		TargetID:    req.TargetID,
		AccessLevel: req.AccessLevel,
		DeviceIDs:   req.DeviceIDs,
		Description: req.Description,
		CreatedBy:   req.CreatedBy,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存设备访问策略成功",
		"data":    policy,
	})
}

func (h *apiHandler) deleteDeviceAccessPolicy(c *gin.Context) {
	policyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "设备访问策略 ID 非法",
		})
		return
	}

	if err := h.services.DeviceAccess.DeletePolicy(c.Request.Context(), uint(policyID)); err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除设备访问策略成功",
	})
}

func (h *apiHandler) listProjects(c *gin.Context) {
	var query listQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	projects, err := h.services.Projects.ListProjects(c.Request.Context(), service.ProjectListQuery{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Keyword:    query.Keyword,
		Status:     query.Status,
		TargetType: query.Category,
		TenantCode: query.TenantCode,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询应用项目列表成功",
		"data":    projects,
	})
}

func (h *apiHandler) createProject(c *gin.Context) {
	var req projectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建应用项目参数非法",
			"error":   err.Error(),
		})
		return
	}

	project, err := h.services.Projects.CreateProject(c.Request.Context(), toProjectInput(req))
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建应用项目成功",
		"data":    project,
	})
}

func (h *apiHandler) importProjects(c *gin.Context) {
	var req importProjectsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "导入应用项目参数非法",
			"error":   err.Error(),
		})
		return
	}

	inputs := make([]service.ProjectImportInput, 0, len(req.Projects))
	for _, project := range req.Projects {
		inputs = append(inputs, service.ProjectImportInput{
			ProjectInput: toProjectInput(project.projectRequest),
			LowCodePage:  project.LowCodePage,
		})
	}

	result, err := h.services.Projects.ImportProjectBundles(c.Request.Context(), inputs)
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "导入应用项目成功",
		"data":    result,
	})
}

func (h *apiHandler) updateProject(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	var req projectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "保存应用项目参数非法",
			"error":   err.Error(),
		})
		return
	}

	project, err := h.services.Projects.UpdateProject(c.Request.Context(), uint(projectID), toProjectInput(req))
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "保存应用项目成功",
		"data":    project,
	})
}

func (h *apiHandler) deleteProject(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	if err := h.services.Projects.DeleteProject(c.Request.Context(), uint(projectID)); err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除应用项目成功",
	})
}

func (h *apiHandler) exportProject(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	content, fileName, err := h.services.Projects.ExportProject(c.Request.Context(), uint(projectID))
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.Header("Content-Type", "application/json; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="`+fileName+`"`)
	c.Data(http.StatusOK, "application/json; charset=utf-8", content)
}

// listTemplates 负责返回应用模板库列表。
func (h *apiHandler) listTemplates(c *gin.Context) {
	var query templateListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "模板列表查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.Templates.ListTemplates(c.Request.Context(), service.TemplateListQuery{
		Keyword:  query.Keyword,
		Category: query.Category,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询应用模板列表成功",
		"data":    result,
	})
}

// getTemplateDetail 负责返回指定模板详情。
func (h *apiHandler) getTemplateDetail(c *gin.Context) {
	detail, err := h.services.Templates.GetTemplateDetail(c.Request.Context(), c.Param("code"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询模板详情成功",
		"data":    detail,
	})
}

// importTemplate 负责将模板导入为真实项目。
func (h *apiHandler) importTemplate(c *gin.Context) {
	var req templateImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "模板导入参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.Templates.ImportTemplate(c.Request.Context(), c.Param("code"), service.TemplateImportInput{
		ProjectName: req.ProjectName,
		ProjectCode: req.ProjectCode,
		TargetType:  req.TargetType,
		OwnerName:   req.OwnerName,
		Description: req.Description,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "模板导入成功",
		"data":    result,
	})
}

// listTemplateScaffoldOptions 负责返回脚手架工具可选模板。
func (h *apiHandler) listTemplateScaffoldOptions(c *gin.Context) {
	items, err := h.services.Templates.ListScaffoldTemplates(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询脚手架模板成功",
		"data": gin.H{
			"items": items,
			"total": len(items),
		},
	})
}

// generateTemplateScaffold 负责导出模板脚手架压缩包。
func (h *apiHandler) generateTemplateScaffold(c *gin.Context) {
	var req templateScaffoldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "模板脚手架参数非法",
			"error":   err.Error(),
		})
		return
	}

	content, fileName, err := h.services.Templates.GenerateScaffold(c.Request.Context(), service.TemplateScaffoldInput{
		TemplateCode:    req.TemplateCode,
		ProjectName:     req.ProjectName,
		ProjectCode:     req.ProjectCode,
		TargetType:      req.TargetType,
		PackageManager:  req.PackageManager,
		IncludeReadme:   req.IncludeReadme,
		IncludeMockData: req.IncludeMockData,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	c.Data(http.StatusOK, "application/zip", content)
}

func (h *apiHandler) listProjectVersions(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	var query listQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用版本查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	versions, err := h.services.ProjectVersions.ListVersions(
		c.Request.Context(),
		service.ProjectVersionListQuery{
			ProjectID:   uint(projectID),
			Page:        query.Page,
			PageSize:    query.PageSize,
			Keyword:     query.Keyword,
			TriggerType: query.Status,
		},
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询应用版本列表成功",
		"data":    versions,
	})
}

func (h *apiHandler) createProjectVersion(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	var req projectVersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建应用版本参数非法",
			"error":   err.Error(),
		})
		return
	}

	version, err := h.services.ProjectVersions.CreateVersion(
		c.Request.Context(),
		uint(projectID),
		service.ProjectVersionInput{
			VersionCode: req.VersionCode,
			VersionName: req.VersionName,
			ChangeLog:   req.ChangeLog,
			CreatedBy:   req.CreatedBy,
		},
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建应用版本成功",
		"data":    version,
	})
}

func (h *apiHandler) compareProjectVersions(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	var query compareProjectVersionsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "版本对比参数非法",
			"error":   err.Error(),
		})
		return
	}

	result, err := h.services.ProjectVersions.CompareVersions(
		c.Request.Context(),
		uint(projectID),
		uint(query.LeftVersionID),
		uint(query.RightVersionID),
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询版本对比结果成功",
		"data":    result,
	})
}

func (h *apiHandler) rollbackProjectVersion(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	versionID, err := strconv.ParseUint(c.Param("versionId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用版本 ID 非法",
		})
		return
	}

	version, err := h.services.ProjectVersions.RollbackVersion(
		c.Request.Context(),
		uint(projectID),
		uint(versionID),
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "应用版本回滚成功",
		"data":    version,
	})
}

func (h *apiHandler) listPackages(c *gin.Context) {
	var query packageListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用打包查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	packages, err := h.services.Packages.ListPackages(c.Request.Context(), service.AppPackageListQuery{
		Page:      query.Page,
		PageSize:  query.PageSize,
		ProjectID: query.ProjectID,
		Status:    query.Status,
		Keyword:   query.Keyword,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询应用打包列表成功",
		"data":    packages,
	})
}

func (h *apiHandler) createPackage(c *gin.Context) {
	var req packageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建应用打包参数非法",
			"error":   err.Error(),
		})
		return
	}

	appPackage, err := h.services.Packages.CreatePackage(c.Request.Context(), service.AppPackageInput{
		ProjectID:  req.ProjectID,
		VersionID:  req.VersionID,
		TargetType: req.TargetType,
		CreatedBy:  req.CreatedBy,
		Summary:    req.Summary,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建应用打包成功",
		"data":    appPackage,
	})
}

func (h *apiHandler) downloadPackage(c *gin.Context) {
	packageCode := strings.TrimSpace(c.Param("code"))
	if packageCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "打包编号不能为空",
		})
		return
	}

	content, fileName, err := h.services.Packages.DownloadPackage(c.Request.Context(), packageCode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", `attachment; filename="`+fileName+`"`)
	c.Data(http.StatusOK, "application/zip", content)
}

func (h *apiHandler) listReleases(c *gin.Context) {
	var query releaseListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用发布查询参数非法",
			"error":   err.Error(),
		})
		return
	}

	releases, err := h.services.Releases.ListReleases(c.Request.Context(), service.AppReleaseListQuery{
		Page:          query.Page,
		PageSize:      query.PageSize,
		ProjectID:     query.ProjectID,
		Status:        query.Status,
		PublishTarget: query.PublishTarget,
		Keyword:       query.Keyword,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询应用发布记录成功",
		"data":    releases,
	})
}

func (h *apiHandler) createRelease(c *gin.Context) {
	var req releaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "创建应用发布参数非法",
			"error":   err.Error(),
		})
		return
	}

	release, err := h.services.Releases.CreateRelease(c.Request.Context(), service.AppReleaseInput{
		ProjectID:     req.ProjectID,
		PackageID:     req.PackageID,
		PublishTarget: req.PublishTarget,
		Environment:   req.Environment,
		PublishedBy:   req.PublishedBy,
		Summary:       req.Summary,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建应用发布成功",
		"data":    release,
	})
}

// quickPublishProject 负责把低代码项目当前页面一键生成版本、打包与发布记录。
func (h *apiHandler) quickPublishProject(c *gin.Context) {
	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "应用项目 ID 非法",
		})
		return
	}

	var req quickPublishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "一键发布参数非法",
			"error":   err.Error(),
		})
		return
	}

	projectPage, err := h.services.Amis.GetProjectPage(c.Request.Context(), uint(projectID))
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	result, err := h.services.Releases.QuickPublish(c.Request.Context(), service.QuickPublishInput{
		ProjectID:          uint(projectID),
		Version:            req.Version,
		Environment:        req.Environment,
		Summary:            req.Summary,
		PublishedBy:        req.PublishedBy,
		FallbackSchemaJSON: projectPage.SchemaJSON,
	})
	if err != nil {
		writeServiceError(c, err, http.StatusBadRequest)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "低代码项目一键发布成功",
		"data":    result,
	})
}

// serveH5Page 负责返回无需登录访问的低代码 H5 页面。
func (h *apiHandler) serveH5Page(c *gin.Context) {
	releaseCode := strings.TrimSpace(c.Param("releaseCode"))
	page, err := h.services.Releases.GetPublishedH5Page(c.Request.Context(), releaseCode)
	if err != nil {
		c.Data(http.StatusNotFound, "text/html; charset=utf-8", []byte("<!doctype html><html><body>发布页面不存在</body></html>"))
		return
	}

	tpl := template.Must(template.New("h5").Parse(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.Title}}</title>
  <link rel="stylesheet" href="/amis-sdk/sdk.css">
  <link rel="stylesheet" href="/amis-sdk/helper.css">
  <link rel="stylesheet" href="/amis-sdk/iconfont.css">
  <style>
    html, body, #root { min-height: 100%; margin: 0; background: #eef3f8; color: #162033; }
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif; }
    *, *::before, *::after { box-sizing: border-box; }
    .h5-shell { max-width: 1180px; margin: 0 auto; padding: 24px; }
    .smart-dashboard-page .cxd-Page-body,
    .smart-dashboard-page .a-Page-body { padding: 0; background: transparent; }
    .smart-dashboard-root { display: block; width: 100%; }
    .smart-dashboard-root,
    .smart-dashboard-root-body,
    .smart-dashboard,
    .smart-dashboard-body { min-width: 0; width: 100%; }
    .smart-dashboard-root > .cxd-Container-body,
    .smart-dashboard-root > .a-Container-body,
    .smart-dashboard > .cxd-Container-body,
    .smart-dashboard > .a-Container-body {
      display: block;
      min-width: 0;
      width: 100%;
    }
    .smart-dashboard { width: 100%; color: #162033; }
    .smart-dashboard__hero {
      display: flex;
      align-items: stretch;
      justify-content: space-between;
      gap: 20px;
      padding: 28px;
      border: 1px solid #d8e2ee;
      border-radius: 8px;
      background: linear-gradient(135deg, #ffffff 0%, #f3f8fc 58%, #eaf5f1 100%);
      box-shadow: 0 16px 40px rgba(21, 45, 76, 0.08);
    }
    .smart-dashboard__eyebrow {
      display: inline-flex;
      align-items: center;
      margin-bottom: 8px;
      color: #2d6f88;
      font-size: 12px;
      font-weight: 700;
      line-height: 1.4;
    }
    .smart-dashboard__hero h1 {
      margin: 0;
      color: #101828;
      font-size: 32px;
      font-weight: 750;
      line-height: 1.18;
      letter-spacing: 0;
    }
    .smart-dashboard__hero p {
      margin: 10px 0 0;
      color: #667085;
      font-size: 14px;
      line-height: 1.7;
    }
    .smart-dashboard__hero-status {
      min-width: 190px;
      padding: 18px;
      border: 1px solid #d7eadf;
      border-radius: 8px;
      background: rgba(255, 255, 255, 0.78);
      display: flex;
      flex-direction: column;
      justify-content: center;
      gap: 6px;
      color: #14532d;
    }
    .smart-dashboard__hero-status strong { font-size: 20px; line-height: 1.2; }
    .smart-dashboard__hero-status small { color: #667085; font-size: 12px; }
    .smart-dashboard__status-dot {
      width: 10px;
      height: 10px;
      border-radius: 999px;
      background: #12b76a;
      box-shadow: 0 0 0 5px rgba(18, 183, 106, 0.14);
    }
    .smart-dashboard__metrics,
    .smart-dashboard__main,
    .smart-dashboard__secondary {
      gap: 16px;
      margin-top: 16px;
      min-width: 0;
      width: 100%;
    }
    .smart-dashboard__metrics-body,
    .smart-dashboard__main-body,
    .smart-dashboard__secondary-body,
    .smart-dashboard__metrics > .cxd-Container-body,
    .smart-dashboard__metrics > .a-Container-body,
    .smart-dashboard__main > .cxd-Container-body,
    .smart-dashboard__main > .a-Container-body,
    .smart-dashboard__secondary > .cxd-Container-body,
    .smart-dashboard__secondary > .a-Container-body {
      display: grid;
      gap: 16px;
      grid-template-columns: repeat(12, minmax(0, 1fr));
      min-width: 0;
      width: 100%;
    }
    .smart-dashboard__metrics-body > *,
    .smart-dashboard__main-body > *,
    .smart-dashboard__secondary-body > *,
    .smart-dashboard__metrics > .cxd-Container-body > *,
    .smart-dashboard__metrics > .a-Container-body > *,
    .smart-dashboard__main > .cxd-Container-body > *,
    .smart-dashboard__main > .a-Container-body > *,
    .smart-dashboard__secondary > .cxd-Container-body > *,
    .smart-dashboard__secondary > .a-Container-body > * {
      min-width: 0;
      margin: 0 !important;
      width: 100%;
    }
    .smart-dashboard__metrics-body > *,
    .smart-dashboard__metrics > .cxd-Container-body > *,
    .smart-dashboard__metrics > .a-Container-body > * { grid-column: span 3; }
    .smart-dashboard__main-body > *,
    .smart-dashboard__main > .cxd-Container-body > *,
    .smart-dashboard__main > .a-Container-body > *,
    .smart-dashboard__secondary-body > *,
    .smart-dashboard__secondary > .cxd-Container-body > *,
    .smart-dashboard__secondary > .a-Container-body > * { grid-column: span 6; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-3),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-3) { grid-column: span 3; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-4),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-4) { grid-column: span 4; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-5),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-5) { grid-column: span 5; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-6),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-6) { grid-column: span 6; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-7),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-7) { grid-column: span 7; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-8),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-8) { grid-column: span 8; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-9),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-9) { grid-column: span 9; }
    .smart-dashboard__metrics-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__main-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__secondary-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__metrics > .cxd-Container-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__metrics > .a-Container-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__main > .cxd-Container-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__main > .a-Container-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__secondary > .cxd-Container-body > :has(.smart-dashboard-span-12),
    .smart-dashboard__secondary > .a-Container-body > :has(.smart-dashboard-span-12) { grid-column: span 12; }
    .smart-dashboard-card,
    .smart-dashboard-panel {
      min-width: 0;
      border: 1px solid #dfe7f1;
      border-radius: 8px;
      background: #fff;
      box-shadow: 0 10px 28px rgba(21, 45, 76, 0.06);
    }
    .smart-dashboard-card { padding: 18px; }
    .smart-dashboard-panel { padding: 22px; }
    .smart-dashboard-card__label,
    .smart-dashboard-card__desc,
    .smart-dashboard-card__binding,
    .smart-dashboard-card__status,
    .smart-dashboard-room span,
    .smart-dashboard-room em,
    .smart-dashboard-alert-list em,
    .smart-dashboard-scene-list span {
      overflow-wrap: anywhere;
      word-break: normal;
    }
    .smart-dashboard-card__label {
      display: block;
      color: #667085;
      font-size: 13px;
      font-weight: 600;
      white-space: nowrap;
    }
    .smart-dashboard-card__value {
      margin-top: 10px;
      color: #101828;
      font-size: 34px;
      font-weight: 760;
      line-height: 1.1;
    }
    .smart-dashboard-card__value span {
      margin-left: 4px;
      color: #667085;
      font-size: 14px;
      font-weight: 600;
    }
    .smart-dashboard-card__desc,
    .smart-dashboard-card__binding {
      margin: 10px 0 0;
      color: #667085;
      font-size: 13px;
      line-height: 1.55;
    }
    .smart-dashboard-card__binding { color: #1f6feb; }
    .smart-dashboard-card__top,
    .smart-dashboard-panel__header {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      gap: 12px;
    }
    .smart-dashboard-card__title,
    .smart-dashboard-panel h2 {
      margin: 0;
      color: #101828;
      font-weight: 720;
      letter-spacing: 0;
    }
    .smart-dashboard-card__title { margin-top: 14px; font-size: 18px; }
    .smart-dashboard-panel h2 { font-size: 20px; line-height: 1.35; }
    .smart-dashboard-chip {
      display: inline-flex;
      align-items: center;
      max-width: 100%;
      padding: 4px 8px;
      border: 1px solid #c9ddf2;
      border-radius: 999px;
      background: #f2f8ff;
      color: #1f5f8b;
      font-size: 12px;
      line-height: 1.4;
      white-space: normal;
    }
    .smart-dashboard-positive { color: #079455; }
    .smart-dashboard-warning { color: #b54708; }
    .smart-dashboard-trend { display: grid; gap: 14px; margin-top: 18px; }
    .smart-dashboard-trend__row {
      display: grid;
      grid-template-columns: 52px minmax(0, 1fr) 48px;
      align-items: center;
      gap: 12px;
      color: #667085;
      font-size: 13px;
    }
    .smart-dashboard-trend__row b {
      display: block;
      height: 10px;
      border-radius: 999px;
      background: linear-gradient(90deg, #2f80ed, #12b76a);
    }
    .smart-dashboard-trend__row em { color: #344054; font-style: normal; text-align: right; }
    .smart-dashboard-mini-grid {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 10px;
      margin-top: 20px;
    }
    .smart-dashboard-mini-grid div {
      padding: 12px;
      border-radius: 8px;
      background: #f7f9fc;
    }
    .smart-dashboard-mini-grid span,
    .smart-dashboard-mini-grid small { display: block; color: #667085; font-size: 12px; }
    .smart-dashboard-mini-grid strong { display: block; margin: 4px 0; color: #101828; font-size: 22px; }
    .smart-dashboard-room-list,
    .smart-dashboard-alert-list,
    .smart-dashboard-scene-list { display: grid; gap: 10px; margin-top: 18px; }
    .smart-dashboard-room,
    .smart-dashboard-alert-list div,
    .smart-dashboard-scene-list div {
      display: grid;
      gap: 4px;
      padding: 13px 14px;
      border-radius: 8px;
      background: #f7f9fc;
    }
    .smart-dashboard-room {
      grid-template-columns: 64px minmax(0, 1fr) auto;
      align-items: center;
    }
    .smart-dashboard-room strong,
    .smart-dashboard-alert-list strong,
    .smart-dashboard-scene-list strong { color: #101828; font-size: 14px; }
    .smart-dashboard-room span,
    .smart-dashboard-alert-list em,
    .smart-dashboard-scene-list span { color: #667085; font-size: 13px; font-style: normal; }
    .smart-dashboard-room em {
      padding: 3px 8px;
      border-radius: 999px;
      background: #ecfdf3;
      color: #067647;
      font-size: 12px;
      font-style: normal;
    }
    .smart-dashboard-alert-list div { grid-template-columns: 10px minmax(82px, auto) minmax(0, 1fr); align-items: center; }
    .smart-dashboard-alert-dot {
      width: 8px;
      height: 8px;
      border-radius: 999px;
      background: #f79009;
    }
    .smart-dashboard-alert-dot--high { background: #d92d20; }
    .smart-dashboard-alert-dot--muted { background: #98a2b3; }
    @media (max-width: 900px) {
      .h5-shell { padding: 16px; }
      .smart-dashboard__metrics-body,
      .smart-dashboard__metrics > .cxd-Container-body,
      .smart-dashboard__metrics > .a-Container-body { grid-template-columns: repeat(2, minmax(0, 1fr)); }
      .smart-dashboard__main,
      .smart-dashboard__secondary { grid-template-columns: 1fr; }
      .smart-dashboard__main-body,
      .smart-dashboard__secondary-body,
      .smart-dashboard__main > .cxd-Container-body,
      .smart-dashboard__main > .a-Container-body,
      .smart-dashboard__secondary > .cxd-Container-body,
      .smart-dashboard__secondary > .a-Container-body { grid-template-columns: 1fr; }
      .smart-dashboard__main-body > *,
      .smart-dashboard__secondary-body > *,
      .smart-dashboard__main > .cxd-Container-body > *,
      .smart-dashboard__main > .a-Container-body > *,
      .smart-dashboard__secondary > .cxd-Container-body > *,
      .smart-dashboard__secondary > .a-Container-body > * { grid-column: span 1 !important; }
    }
    @media (max-width: 640px) {
      .h5-shell { padding: 12px; }
      .smart-dashboard__hero {
        flex-direction: column;
        padding: 20px;
      }
      .smart-dashboard__hero h1 { font-size: 24px; }
      .smart-dashboard__hero-status { min-width: 0; }
      .smart-dashboard__metrics-body,
      .smart-dashboard__metrics > .cxd-Container-body,
      .smart-dashboard__metrics > .a-Container-body { grid-template-columns: 1fr; }
      .smart-dashboard__metrics-body > *,
      .smart-dashboard__metrics > .cxd-Container-body > *,
      .smart-dashboard__metrics > .a-Container-body > * { grid-column: span 1 !important; }
      .smart-dashboard-panel,
      .smart-dashboard-card { padding: 16px; }
      .smart-dashboard-panel__header,
      .smart-dashboard-card__top { flex-direction: column; align-items: flex-start; }
      .smart-dashboard-card__value { font-size: 30px; }
      .smart-dashboard-mini-grid { grid-template-columns: 1fr; }
      .smart-dashboard-room { grid-template-columns: 1fr; }
      .smart-dashboard-alert-list div { grid-template-columns: 10px minmax(0, 1fr); }
      .smart-dashboard-alert-list em { grid-column: 2; }
    }
  </style>
</head>
<body>
  <div id="root" class="h5-shell"></div>
  <script src="/amis-sdk/sdk.js"></script>
  <script>
    (function () {
      var schema = {{.Schema}};
      var amisEmbed = window.amisRequire && window.amisRequire('amis/embed');
      if (!amisEmbed) {
        document.getElementById('root').innerHTML = 'Amis SDK 加载失败';
        return;
      }
      amisEmbed.embed('#root', schema, { project: {{.Project}} }, {
        fetcher: function (request) {
          var url = request.url || '';
          var method = (request.method || 'get').toUpperCase();
          if (method !== 'GET') {
            return Promise.reject(new Error('公开 H5 仅允许读取数据'));
          }
          return fetch('/api/v1/h5/proxy?url=' + encodeURIComponent(url), {
            method: 'GET',
            credentials: 'include'
          }).then(function (response) {
            if (!response.ok) {
              throw new Error('公开数据请求失败：' + response.status);
            }
            return response.json();
          });
        }
      });
    })();
  </script>
</body>
</html>`))

	projectJSON := fmt.Sprintf(`{"id":%d,"name":%q,"project_code":%q}`, page.Project.ID, page.Project.Name, page.Project.ProjectCode)
	data := gin.H{
		"Title":   page.Project.Name,
		"Schema":  template.JS(page.SchemaJSON),
		"Project": template.JS(projectJSON),
	}

	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := tpl.Execute(c.Writer, data); err != nil {
		c.String(http.StatusInternalServerError, "渲染 H5 页面失败")
	}
}

// proxyH5ReadOnlyData 负责给公开 H5 页面提供只读白名单数据代理。
func (h *apiHandler) proxyH5ReadOnlyData(c *gin.Context) {
	if c.Request.Method != http.MethodGet {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"message": "公开 H5 仅允许 GET 只读请求"})
		return
	}

	rawURL := strings.TrimSpace(c.Query("url"))
	if rawURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "公开 H5 数据地址不能为空"})
		return
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "公开 H5 数据地址非法"})
		return
	}

	path := parsedURL.Path
	values := parsedURL.Query()
	switch path {
	case "/api/v1/devices", "/devices":
		devices, err := h.services.Devices.ListDevices(c.Request.Context(), service.DeviceListQuery{
			Page:     parseQueryInt(values.Get("page")),
			PageSize: parseQueryInt(values.Get("pageSize")),
			Keyword:  values.Get("keyword"),
			Status:   values.Get("status"),
			Category: values.Get("category"),
		})
		if err != nil {
			writeServiceError(c, err, http.StatusBadRequest)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "查询公开设备列表成功", "data": devices})
	case "/api/v1/data/analytics", "/data/analytics":
		result, err := h.services.Data.GetAnalytics(c.Request.Context(), buildDataQueryParamsFromValues(values))
		if err != nil {
			writeServiceError(c, err, http.StatusBadRequest)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "查询公开统计分析成功", "data": result})
	case "/api/v1/data/visualization", "/data/visualization":
		catalog, err := h.services.Data.GetVisualizationCatalog(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "查询公开图表目录成功", "data": catalog})
	case "/api/v1/data/query", "/data/query":
		result, err := h.services.Data.QueryTelemetry(c.Request.Context(), buildDataQueryParamsFromValues(values))
		if err != nil {
			writeServiceError(c, err, http.StatusBadRequest)
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "查询公开数据成功", "data": result})
	default:
		c.JSON(http.StatusForbidden, gin.H{"message": "公开 H5 仅允许访问只读白名单接口"})
	}
}

func parseQueryInt(value string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}

	return parsed
}

func buildDataQueryParamsFromValues(values url.Values) service.DataQueryParams {
	return service.DataQueryParams{
		Page:       parseQueryInt(values.Get("page")),
		PageSize:   parseQueryInt(values.Get("pageSize")),
		DeviceID:   uint(parseQueryInt(values.Get("deviceId"))),
		SourceType: values.Get("sourceType"),
		MetricType: values.Get("metricType"),
		Keyword:    values.Get("keyword"),
		StartAt:    values.Get("startAt"),
		EndAt:      values.Get("endAt"),
	}
}

func (h *apiHandler) listAuditLogs(c *gin.Context) {
	logs, err := h.services.Audits.ListLogs(c.Request.Context(), 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询审计日志成功",
		"data":    logs,
	})
}

func toProjectInput(req projectRequest) service.ProjectInput {
	return service.ProjectInput{
		Name:           req.Name,
		ProjectCode:    req.ProjectCode,
		TargetType:     req.TargetType,
		Status:         req.Status,
		TemplateName:   req.TemplateName,
		ModuleCount:    req.ModuleCount,
		ComponentCount: req.ComponentCount,
		OwnerName:      req.OwnerName,
		Description:    req.Description,
		EntryPath:      req.EntryPath,
		Domain:         req.Domain,
		LatestVersion:  req.LatestVersion,
	}
}

func (h *apiHandler) connectDeviceStatusStream(c *gin.Context) {
	accessToken := extractAccessToken(c)
	if accessToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "缺少访问令牌",
		})
		return
	}

	claims, err := h.services.Auth.ParseAccessToken(accessToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}

	requestContext := auth.WithClaims(c.Request.Context(), claims)
	sessionUser, err := h.services.Auth.GetSessionUser(requestContext, claims.UserID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": err.Error(),
		})
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	h.services.DeviceStatus.PrepareConnection(conn)
	h.services.DeviceStatus.AddClient(conn, sessionUser.TenantCode)
	if err := h.services.DeviceStatus.SendSnapshotNow(requestContext, conn, sessionUser.TenantCode); err != nil {
		h.services.DeviceStatus.RemoveClient(conn)
		return
	}
	h.services.DeviceStatus.RunReadLoop(conn)
}

func extractAccessToken(c *gin.Context) string {
	authorization := strings.TrimSpace(c.GetHeader("Authorization"))
	if authorization != "" {
		parts := strings.SplitN(authorization, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return strings.TrimSpace(parts[1])
		}
	}

	return strings.TrimSpace(c.Query("token"))
}
