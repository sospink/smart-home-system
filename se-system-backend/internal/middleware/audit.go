package middleware

import (
	"fmt"
	"strings"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	contextAuditSkipSuccessfulKey = "audit_skip_successful"
	contextAuditStatusCodeKey     = "audit_status_code"
	contextAuditDetailKey         = "audit_detail_override"
	contextAuditTenantCodeKey     = "audit_tenant_code"
)

// SkipSuccessfulAudit 标记当前成功请求无需逐次写入审计，失败请求仍由中间件留痕。
func SkipSuccessfulAudit(c *gin.Context) {
	c.Set(contextAuditSkipSuccessfulKey, true)
}

// SetAuditResponse 设置协议内部的业务响应码和审计详情，适配 HTTP 200 包裹业务错误的接口。
func SetAuditResponse(c *gin.Context, statusCode int, detail string) {
	c.Set(contextAuditStatusCodeKey, statusCode)
	if strings.TrimSpace(detail) != "" {
		c.Set(contextAuditDetailKey, detail)
	}
}

// SetAuditTenant 设置经过服务端验证的审计工作空间，供登录等鉴权前接口使用。
func SetAuditTenant(c *gin.Context, tenantCode string) {
	if normalizedTenantCode := strings.TrimSpace(tenantCode); normalizedTenantCode != "" {
		c.Set(contextAuditTenantCodeKey, normalizedTenantCode)
	}
}

// AuditMiddleware 负责在请求完成后记录关键操作的审计日志。
func AuditMiddleware(auditService *service.AuditService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先放行请求，待业务处理完成后再记录最终状态码。
		c.Next()
		auditStatusCode := resolveAuditStatusCode(c)
		if skipSuccessfulAudit, ok := c.Get(contextAuditSkipSuccessfulKey); ok {
			if shouldSkip, ok := skipSuccessfulAudit.(bool); ok && shouldSkip && auditStatusCode >= 200 && auditStatusCode < 300 {
				return
			}
		}

		fullPath := c.FullPath()
		if fullPath == "" || (!strings.HasPrefix(fullPath, "/api/v1") && !strings.HasPrefix(fullPath, "/api/goview")) {
			return
		}

		action, resource := resolveAuditAction(c.Request.Method, fullPath)
		if action == "" {
			return
		}

		input := service.AuditLogInput{
			TenantCode: resolveAuditTenantCode(c),
			Action:     action,
			Resource:   resource,
			Method:     c.Request.Method,
			Path:       fullPath,
			StatusCode: auditStatusCode,
			ClientIP:   c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			Detail:     buildAuditDetail(c),
		}

		// 若请求已通过鉴权，则顺带记录操作人信息。
		if claims, ok := c.Get(ContextClaimsKey); ok {
			if authClaims, ok := claims.(*auth.Claims); ok {
				input.UserID = authClaims.UserID
				input.Username = authClaims.Username
				input.RoleCode = authClaims.RoleCode
			}
		}

		if err := auditService.CreateLog(c.Request.Context(), input); err != nil {
			c.Error(err)
		}
	}
}

// resolveAuditTenantCode 仅读取服务端已验证的工作空间上下文，禁止信任客户端直接传入的租户头。
func resolveAuditTenantCode(c *gin.Context) string {
	if value, ok := c.Get(contextAuditTenantCodeKey); ok {
		if tenantCode, ok := value.(string); ok {
			return strings.TrimSpace(tenantCode)
		}
	}
	return ""
}

// resolveAuditStatusCode 优先读取协议内部业务码，否则使用真实 HTTP 状态码。
func resolveAuditStatusCode(c *gin.Context) int {
	if override, ok := c.Get(contextAuditStatusCodeKey); ok {
		if statusCode, ok := override.(int); ok && statusCode > 0 {
			return statusCode
		}
	}

	return c.Writer.Status()
}

// resolveAuditAction 负责根据请求方法和路由模板生成审计动作与资源类型。
func resolveAuditAction(method string, path string) (string, string) {
	switch {
	case path == "/api/v1/auth/login" && method == "POST":
		return "登录", "认证中心"
	case path == "/api/v1/auth/refresh" && method == "POST":
		return "刷新令牌", "认证中心"
	case path == "/api/v1/auth/logout" && method == "POST":
		return "退出登录", "认证中心"
	case path == "/api/v1/users" && method == "GET":
		return "查看用户列表", "用户管理"
	case path == "/api/v1/users" && method == "POST":
		return "创建用户", "用户管理"
	case path == "/api/v1/users/import" && method == "POST":
		return "批量导入开发者账号", "用户管理"
	case path == "/api/v1/roles" && method == "GET":
		return "查看角色列表", "角色权限管理"
	case path == "/api/v1/roles" && method == "POST":
		return "创建角色", "角色权限管理"
	case path == "/api/v1/roles/:id" && method == "PUT":
		return "保存角色", "角色权限管理"
	case path == "/api/v1/tenants" && method == "GET":
		return "查看租户列表", "多租户管理"
	case path == "/api/v1/tenants" && method == "POST":
		return "创建租户", "多租户管理"
	case path == "/api/v1/tenants/:id" && method == "PUT":
		return "保存租户", "多租户管理"
	case path == "/api/v1/tenants/:id/switch" && method == "POST":
		return "切换工作空间", "多租户管理"
	case path == "/api/v1/users/:id/status" && method == "PATCH":
		return "变更用户状态", "用户管理"
	case path == "/api/v1/users/:id/reset-password" && method == "POST":
		return "重置用户密码", "用户管理"
	case path == "/api/v1/users/:id" && method == "DELETE":
		return "删除用户", "用户管理"
	case path == "/api/v1/devices" && method == "GET":
		return "查看设备列表", "设备管理"
	case path == "/api/v1/devices" && method == "POST":
		return "创建设备", "设备管理"
	case path == "/api/v1/devices/:id" && method == "GET":
		return "查看设备详情", "设备管理"
	case path == "/api/v1/devices/:id" && method == "PUT":
		return "更新设备", "设备管理"
	case path == "/api/v1/devices/:id/control" && method == "POST":
		return "远程控制设备", "设备管理"
	case path == "/api/v1/devices/:id" && method == "DELETE":
		return "删除设备", "设备管理"
	case path == "/api/v1/scenes" && method == "GET":
		return "查看场景列表", "场景管理"
	case path == "/api/v1/scenes" && method == "POST":
		return "创建场景", "场景管理"
	case path == "/api/v1/scenes/:id" && method == "PUT":
		return "保存场景", "场景管理"
	case path == "/api/v1/scenes/:id" && method == "DELETE":
		return "删除场景", "场景管理"
	case path == "/api/v1/scenes/:id/execute" && method == "POST":
		return "执行场景", "场景管理"
	case path == "/api/v1/scenes/:id/executions" && method == "GET":
		return "查看场景执行记录", "场景管理"
	case path == "/api/v1/device-gateway/overview" && method == "GET":
		return "查看设备接入网关", "设备接入网关"
	case path == "/api/v1/device-gateway/:id" && method == "PUT":
		return "保存设备接入网关", "设备接入网关"
	case path == "/api/v1/device-models" && method == "GET":
		return "查看设备模型列表", "设备模型管理"
	case path == "/api/v1/device-models" && method == "POST":
		return "创建设备模型", "设备模型管理"
	case path == "/api/v1/device-models/:id" && method == "PUT":
		return "保存设备模型", "设备模型管理"
	case path == "/api/v1/device-models/:id" && method == "DELETE":
		return "删除设备模型", "设备模型管理"
	case path == "/api/v1/api-platform/overview" && method == "GET":
		return "查看API平台总览", "API开放平台"
	case path == "/api/v1/api-platform/rest" && method == "GET":
		return "查看RESTful接口文档", "API开放平台"
	case path == "/api/v1/api-platform/websocket" && method == "GET":
		return "查看WebSocket接口文档", "API开放平台"
	case path == "/api/v1/api-platform/mqtt" && method == "GET":
		return "查看MQTT接口文档", "API开放平台"
	case path == "/api/v1/api-platform/docs" && method == "GET":
		return "查看完整API文档", "API开放平台"
	case path == "/api/v1/baas/summary" && method == "GET":
		return "查看BaaS服务总览", "BaaS服务层"
	case path == "/api/v1/baas/functions" && method == "GET":
		return "查看云函数列表", "云函数管理"
	case path == "/api/v1/baas/functions" && method == "POST":
		return "创建云函数", "云函数管理"
	case path == "/api/v1/baas/functions/:id" && method == "PUT":
		return "保存云函数", "云函数管理"
	case path == "/api/v1/baas/functions/:id" && method == "DELETE":
		return "删除云函数", "云函数管理"
	case path == "/api/v1/baas/functions/:id/run" && method == "POST":
		return "执行云函数", "云函数管理"
	case path == "/api/v1/baas/deploy/profiles" && method == "GET":
		return "查看本地部署方案", "本地部署说明页"
	case path == "/api/v1/baas/deploy/export" && method == "GET":
		return "导出本地部署配置", "本地部署说明页"
	case path == "/api/v1/baas/collections" && method == "GET":
		return "查看云端数据库集合", "云端数据库管理"
	case path == "/api/v1/baas/collections" && method == "POST":
		return "创建云端数据库集合", "云端数据库管理"
	case path == "/api/v1/baas/collections/:id" && method == "PUT":
		return "保存云端数据库集合", "云端数据库管理"
	case path == "/api/v1/baas/collections/:id" && method == "DELETE":
		return "删除云端数据库集合", "云端数据库管理"
	case path == "/api/v1/baas/records" && method == "GET":
		return "查看云端数据库记录", "云端数据库管理"
	case path == "/api/v1/baas/records" && method == "POST":
		return "创建云端数据库记录", "云端数据库管理"
	case path == "/api/v1/baas/records/:id" && method == "PUT":
		return "保存云端数据库记录", "云端数据库管理"
	case path == "/api/v1/baas/records/:id" && method == "DELETE":
		return "删除云端数据库记录", "云端数据库管理"
	case path == "/api/v1/baas/storage/files" && method == "GET":
		return "查看对象存储文件", "对象存储管理"
	case path == "/api/v1/baas/storage/files/upload" && method == "POST":
		return "上传对象存储文件", "对象存储管理"
	case path == "/api/v1/baas/storage/files/:id/download" && method == "GET":
		return "下载对象存储文件", "对象存储管理"
	case path == "/api/v1/baas/storage/files/:id" && method == "DELETE":
		return "删除对象存储文件", "对象存储管理"
	case path == "/api/v1/baas/scheduler/tasks" && method == "GET":
		return "查看定时任务列表", "定时任务管理"
	case path == "/api/v1/baas/scheduler/tasks" && method == "POST":
		return "创建定时任务", "定时任务管理"
	case path == "/api/v1/baas/scheduler/tasks/:id" && method == "PUT":
		return "保存定时任务", "定时任务管理"
	case path == "/api/v1/baas/scheduler/tasks/:id" && method == "DELETE":
		return "删除定时任务", "定时任务管理"
	case path == "/api/v1/baas/scheduler/tasks/:id/run" && method == "POST":
		return "手动执行定时任务", "定时任务管理"
	case path == "/api/v1/data/collection/summary" && method == "GET":
		return "查看数据采集摘要", "数据采集"
	case path == "/api/v1/data/collection/rules" && method == "GET":
		return "查看数据采集规则", "数据采集"
	case path == "/api/v1/data/collection/rules" && method == "POST":
		return "创建数据采集规则", "数据采集"
	case path == "/api/v1/data/collection/rules/:id" && method == "PUT":
		return "保存数据采集规则", "数据采集"
	case path == "/api/v1/data/collection/rules/:id/run" && method == "POST":
		return "立即执行数据采集", "数据采集"
	case path == "/api/v1/data/collection/rules/:id" && method == "DELETE":
		return "删除数据采集规则", "数据采集"
	case path == "/api/v1/data/collection/logs" && method == "GET":
		return "查看数据采集日志", "数据采集"
	case path == "/api/v1/data/timeseries/overview" && method == "GET":
		return "查看时序数据库总览", "时序数据库"
	case path == "/api/v1/data/filter-options" && method == "GET":
		return "查看数据筛选项", "数据查询"
	case path == "/api/v1/data/query" && method == "GET":
		return "执行数据查询", "数据查询"
	case path == "/api/v1/data/analytics" && method == "GET":
		return "查看数据统计分析", "数据统计分析"
	case path == "/api/v1/data/visualization" && method == "GET":
		return "查看数据可视化", "数据可视化"
	case path == "/api/v1/data/export" && method == "GET":
		return "导出数据", "数据导出"
	case path == "/api/v1/device-access/policies" && method == "GET":
		return "查看设备访问策略", "设备访问权限控制"
	case path == "/api/v1/device-access/policies" && method == "POST":
		return "创建设备访问策略", "设备访问权限控制"
	case path == "/api/v1/device-access/policies/:id" && method == "PUT":
		return "保存设备访问策略", "设备访问权限控制"
	case path == "/api/v1/device-access/policies/:id" && method == "DELETE":
		return "删除设备访问策略", "设备访问权限控制"
	case path == "/api/v1/projects" && method == "GET":
		return "查看应用项目列表", "应用项目管理"
	case path == "/api/v1/projects" && method == "POST":
		return "创建应用项目", "应用项目管理"
	case path == "/api/v1/projects/import" && method == "POST":
		return "导入应用项目", "应用项目管理"
	case path == "/api/v1/projects/:id" && method == "PUT":
		return "保存应用项目", "应用项目管理"
	case path == "/api/v1/projects/:id" && method == "DELETE":
		return "删除应用项目", "应用项目管理"
	case path == "/api/v1/projects/:id/export" && method == "GET":
		return "导出应用项目", "应用项目管理"
	case path == "/api/v1/templates" && method == "GET":
		return "查看模板列表", "应用模板库"
	case path == "/api/v1/templates/:code" && method == "GET":
		return "查看模板详情", "应用模板库"
	case path == "/api/v1/templates/:code/import" && method == "POST":
		return "导入模板", "应用模板库"
	case path == "/api/v1/templates/scaffold/options" && method == "GET":
		return "查看脚手架模板", "脚手架工具"
	case path == "/api/v1/templates/scaffold/generate" && method == "POST":
		return "导出模板脚手架", "脚手架工具"
	case path == "/api/v1/projects/:id/versions" && method == "GET":
		return "查看应用版本列表", "版本控制"
	case path == "/api/v1/projects/:id/versions" && method == "POST":
		return "创建应用版本", "版本控制"
	case path == "/api/v1/projects/:id/versions/compare" && method == "GET":
		return "对比应用版本", "版本控制"
	case path == "/api/v1/projects/:id/versions/:versionId/rollback" && method == "POST":
		return "回滚应用版本", "版本控制"
	case path == "/api/v1/packages" && method == "GET":
		return "查看应用打包列表", "应用打包"
	case path == "/api/v1/packages" && method == "POST":
		return "创建应用打包", "应用打包"
	case path == "/api/v1/packages/:code/download" && method == "GET":
		return "下载应用打包产物", "应用打包"
	case path == "/api/v1/releases" && method == "GET":
		return "查看应用发布列表", "应用发布"
	case path == "/api/v1/releases" && method == "POST":
		return "创建应用发布", "应用发布"
	case path == "/api/v1/apps/projects/:id/quick-publish" && method == "POST":
		return "低代码项目一键发布", "发布与分享"
	case path == "/api/v1/audit/logs" && method == "GET":
		return "查看审计日志", "审计日志"
	case path == "/api/v1/ws/device-status" && method == "GET":
		return "连接设备状态通道", "设备实时状态"
	case path == "/api/goview/datasources/catalog" && method == "GET":
		return "查看GoView平台数据源目录", "智慧家居数字大屏"
	case path == "/api/goview/datasources/query" && method == "POST":
		return "查询GoView平台数据源", "智慧家居数字大屏"
	default:
		return "", ""
	}
}

// buildAuditDetail 负责生成精简审计摘要，便于后续列表直接展示。
func buildAuditDetail(c *gin.Context) string {
	if override, ok := c.Get(contextAuditDetailKey); ok {
		if detail, ok := override.(string); ok && strings.TrimSpace(detail) != "" {
			return detail
		}
	}

	workspaceCode := resolveAuditTenantCode(c)
	statusCode := c.Writer.Status()
	if len(c.Errors) > 0 {
		if workspaceCode != "" {
			return fmt.Sprintf("%s | 工作空间 %s", c.Errors.String(), workspaceCode)
		}

		return c.Errors.String()
	}

	if workspaceCode != "" {
		return fmt.Sprintf("响应状态码 %d | 工作空间 %s", statusCode, workspaceCode)
	}

	return fmt.Sprintf("响应状态码 %d", statusCode)
}
