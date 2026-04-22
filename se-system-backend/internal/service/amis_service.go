package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	// amisTokenName 负责约定 Amis 子系统 Header 鉴权字段名。
	amisTokenName = "amis-token"
	// amisSSOTicketTTL 负责限制 Amis 单点登录票据有效期。
	amisSSOTicketTTL = 2 * time.Minute
)

// AmisSessionToken 描述 Amis 子系统当前会话 Token 结构。
type AmisSessionToken struct {
	TokenValue string `json:"tokenValue"`
	TokenName  string `json:"tokenName"`
	IsLogin    bool   `json:"isLogin"`
	LoginID    string `json:"loginId"`
}

// AmisSessionUser 描述 Amis 子系统当前登录用户信息。
type AmisSessionUser struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	RoleCode    string `json:"roleCode"`
}

// AmisSessionWorkspace 描述 Amis 子系统当前工作空间信息。
type AmisSessionWorkspace struct {
	TenantCode    string `json:"tenantCode"`
	WorkspaceName string `json:"workspaceName"`
}

// AmisSessionResult 描述 Amis 子系统会话恢复结果。
type AmisSessionResult struct {
	Token     AmisSessionToken     `json:"token"`
	Userinfo  AmisSessionUser      `json:"userinfo"`
	Workspace AmisSessionWorkspace `json:"workspace"`
}

// AmisProjectPageResult 描述 Amis 子系统页面详情响应。
type AmisProjectPageResult struct {
	Project         ProjectListItem `json:"project"`
	SchemaJSON      string          `json:"schema_json"`
	ComponentCount  int             `json:"component_count"`
	LastSavedAt     string          `json:"last_saved_at"`
	HasCustomSchema bool            `json:"has_custom_schema"`
	EditorStatus    string          `json:"editor_status"`
}

// AmisProjectPageSaveInput 描述保存 Amis 页面时的输入参数。
type AmisProjectPageSaveInput struct {
	ProjectID  uint
	SchemaJSON string
	UpdatedBy  string
}

// AmisProjectExportPayload 描述导出时的低代码页面结构。
type AmisProjectExportPayload struct {
	SchemaJSON string `json:"schema_json"`
}

// AmisProjectImportPayload 描述导入时的低代码页面结构。
type AmisProjectImportPayload struct {
	SchemaJSON string `json:"schema_json"`
}

// AmisService 负责承接 Amis 子系统的页面存档与单点登录能力。
type AmisService struct {
	db          *gorm.DB
	redis       *redis.Client
	jwtManager  *auth.JWTManager
	authService *AuthService
}

// NewAmisService 负责创建 Amis 子系统服务实例。
func NewAmisService(
	db *gorm.DB,
	redisClient *redis.Client,
	jwtManager *auth.JWTManager,
	authService *AuthService,
) *AmisService {
	return &AmisService{
		db:          db,
		redis:       redisClient,
		jwtManager:  jwtManager,
		authService: authService,
	}
}

// CreateSSOTicket 负责为当前主平台登录用户签发一次性 Amis 票据。
func (s *AmisService) CreateSSOTicket(ctx context.Context, userID uint) (string, error) {
	if s.redis == nil {
		return "", fmt.Errorf("当前环境未启用 Redis，无法签发 Amis 单点登录票据")
	}
	if userID == 0 {
		return "", fmt.Errorf("缺少当前登录用户，无法签发 Amis 单点登录票据")
	}

	user, err := s.getActiveUserByID(ctx, userID)
	if err != nil {
		return "", err
	}

	ticket := uuid.NewString()
	if err := s.redis.Set(ctx, s.ssoTicketKey(ticket), fmt.Sprintf("%d", user.ID), amisSSOTicketTTL).Err(); err != nil {
		return "", fmt.Errorf("写入 Amis 单点登录票据失败: %w", err)
	}

	return ticket, nil
}

// ConsumeSSOTicket 负责消费一次性票据并返回对应用户 ID。
func (s *AmisService) ConsumeSSOTicket(ctx context.Context, ticket string) (uint, error) {
	if s.redis == nil {
		return 0, fmt.Errorf("当前环境未启用 Redis，无法校验 Amis 单点登录票据")
	}

	normalizedTicket := strings.TrimSpace(ticket)
	if normalizedTicket == "" {
		return 0, fmt.Errorf("Amis 单点登录票据不能为空")
	}

	rawUserID, err := s.redis.GetDel(ctx, s.ssoTicketKey(normalizedTicket)).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, fmt.Errorf("Amis 单点登录票据已失效或不存在")
		}

		return 0, fmt.Errorf("校验 Amis 单点登录票据失败: %w", err)
	}

	var userID uint
	if _, err := fmt.Sscanf(rawUserID, "%d", &userID); err != nil || userID == 0 {
		return 0, fmt.Errorf("Amis 单点登录票据数据非法")
	}

	return userID, nil
}

// LoginByUserID 负责为指定用户直接签发 Amis 子系统会话。
func (s *AmisService) LoginByUserID(ctx context.Context, userID uint) (*AmisSessionResult, error) {
	user, err := s.getActiveUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username, user.RoleCode)
	if err != nil {
		return nil, err
	}

	return s.buildSessionResult(ctx, *user, tokenPair.AccessToken)
}

// BuildSessionResult 负责基于已有访问令牌恢复 Amis 会话。
func (s *AmisService) BuildSessionResult(ctx context.Context, accessToken string) (*AmisSessionResult, error) {
	claims, err := s.jwtManager.ParseAccessToken(strings.TrimSpace(accessToken))
	if err != nil {
		return nil, err
	}

	user, err := s.getActiveUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	return s.buildSessionResult(ctx, *user, accessToken)
}

// GetProjectPage 负责返回指定项目绑定的 Amis 页面定义。
func (s *AmisService) GetProjectPage(ctx context.Context, projectID uint) (*AmisProjectPageResult, error) {
	project, tenantCode, err := s.getScopedProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// 优先读取已保存页面，若不存在则回退到服务端默认 Schema。
	page, err := s.findProjectPage(ctx, project.ID, tenantCode)
	if err != nil {
		return nil, err
	}

	schemaJSON := s.defaultSchemaJSON(project)
	lastSavedAt := project.UpdatedAt.Format(time.RFC3339)
	hasCustomSchema := false
	if page != nil {
		schemaJSON = page.SchemaJSON
		lastSavedAt = page.UpdatedAt.Format(time.RFC3339)
		hasCustomSchema = true
	}

	return &AmisProjectPageResult{
		Project:         toProjectListItem(*project),
		SchemaJSON:      schemaJSON,
		ComponentCount:  countAmisComponents(schemaJSON),
		LastSavedAt:     lastSavedAt,
		HasCustomSchema: hasCustomSchema,
		EditorStatus:    "已接入 Amis 低代码子系统",
	}, nil
}

// SaveProjectPage 负责保存指定项目的 Amis 页面定义。
func (s *AmisService) SaveProjectPage(ctx context.Context, input AmisProjectPageSaveInput) (*AmisProjectPageResult, error) {
	project, tenantCode, err := s.getScopedProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	schemaJSON := strings.TrimSpace(input.SchemaJSON)
	if schemaJSON == "" {
		return nil, fmt.Errorf("Amis 页面 Schema 不能为空")
	}

	// 先校验 JSON 合法性，再落库，避免把非法 Schema 写进数据库。
	var parsed any
	if err := json.Unmarshal([]byte(schemaJSON), &parsed); err != nil {
		return nil, fmt.Errorf("Amis 页面 Schema 不是合法 JSON: %w", err)
	}

	page, err := s.findProjectPage(ctx, project.ID, tenantCode)
	if err != nil {
		return nil, err
	}

	updatedBy := strings.TrimSpace(input.UpdatedBy)
	if updatedBy == "" {
		updatedBy = "系统管理员"
	}

	if page == nil {
		page = &model.AppProjectLowcodePage{
			ProjectID:  project.ID,
			TenantCode: tenantCode,
		}
	}

	// 页面保存时同步回写最后修改人和 Schema 内容。
	page.SchemaJSON = schemaJSON
	page.UpdatedBy = updatedBy

	if err := s.db.WithContext(ctx).Save(page).Error; err != nil {
		return nil, fmt.Errorf("保存 Amis 页面失败: %w", err)
	}

	return s.GetProjectPage(ctx, project.ID)
}

// ResetProjectPage 负责把指定项目恢复为默认 Amis 页面定义。
func (s *AmisService) ResetProjectPage(ctx context.Context, projectID uint, updatedBy string) (*AmisProjectPageResult, error) {
	project, _, err := s.getScopedProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return s.SaveProjectPage(ctx, AmisProjectPageSaveInput{
		ProjectID:  project.ID,
		SchemaJSON: s.defaultSchemaJSON(project),
		UpdatedBy:  updatedBy,
	})
}

// DeleteProjectPageByProjectID 负责在删除项目时一并删除对应的 Amis 页面。
func (s *AmisService) DeleteProjectPageByProjectID(ctx context.Context, projectID uint) error {
	if err := s.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Delete(&model.AppProjectLowcodePage{}).Error; err != nil {
		return fmt.Errorf("删除 Amis 页面失败: %w", err)
	}

	return nil
}

// BuildProjectExportPayload 负责导出项目时补齐低代码页面结构。
func (s *AmisService) BuildProjectExportPayload(ctx context.Context, projectID uint, tenantCode string) (*AmisProjectExportPayload, error) {
	page, err := s.findProjectPage(ctx, projectID, tenantCode)
	if err != nil {
		return nil, err
	}
	if page == nil {
		return nil, nil
	}

	return &AmisProjectExportPayload{
		SchemaJSON: page.SchemaJSON,
	}, nil
}

// RestoreProjectPage 负责在导入项目后恢复页面 Schema。
func (s *AmisService) RestoreProjectPage(ctx context.Context, projectID uint, payload *AmisProjectImportPayload, updatedBy string) error {
	if payload == nil || strings.TrimSpace(payload.SchemaJSON) == "" {
		return nil
	}

	_, err := s.SaveProjectPage(ctx, AmisProjectPageSaveInput{
		ProjectID:  projectID,
		SchemaJSON: payload.SchemaJSON,
		UpdatedBy:  updatedBy,
	})
	return err
}

// GetDefaultSchemaJSON 负责给项目导入等场景提供统一默认 Schema。
func (s *AmisService) GetDefaultSchemaJSON(project *model.AppProject) string {
	return s.defaultSchemaJSON(project)
}

// getScopedProject 负责按当前工作空间读取目标项目。
func (s *AmisService) getScopedProject(ctx context.Context, projectID uint) (*model.AppProject, string, error) {
	currentTenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, "", err
	}

	var project model.AppProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", projectID, currentTenantCode).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, "", newAccessError("当前工作空间下未找到目标应用项目")
		}

		return nil, "", fmt.Errorf("查询应用项目失败: %w", err)
	}

	return &project, currentTenantCode, nil
}

// findProjectPage 负责读取项目现有页面配置。
func (s *AmisService) findProjectPage(ctx context.Context, projectID uint, tenantCode string) (*model.AppProjectLowcodePage, error) {
	var page model.AppProjectLowcodePage
	if err := s.db.WithContext(ctx).
		Where("project_id = ? AND tenant_code = ?", projectID, tenantCode).
		First(&page).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}

		return nil, fmt.Errorf("查询 Amis 页面失败: %w", err)
	}

	return &page, nil
}

// buildSessionResult 负责组装当前 Amis 子系统会话信息。
func (s *AmisService) buildSessionResult(
	ctx context.Context,
	user model.User,
	accessToken string,
) (*AmisSessionResult, error) {
	sessionUser, err := s.authService.GetSessionUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &AmisSessionResult{
		Token: AmisSessionToken{
			TokenValue: accessToken,
			TokenName:  amisTokenName,
			IsLogin:    true,
			LoginID:    fmt.Sprintf("%d", user.ID),
		},
		Userinfo: AmisSessionUser{
			ID:          fmt.Sprintf("%d", user.ID),
			Username:    user.Username,
			DisplayName: user.DisplayName,
			RoleCode:    user.RoleCode,
		},
		Workspace: AmisSessionWorkspace{
			TenantCode:    sessionUser.TenantCode,
			WorkspaceName: sessionUser.WorkspaceName,
		},
	}, nil
}

// getActiveUserByID 负责确保 SSO 登录用户可用。
func (s *AmisService) getActiveUserByID(ctx context.Context, userID uint) (*model.User, error) {
	var user model.User
	if err := s.db.WithContext(ctx).
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("用户不存在")
		}

		return nil, fmt.Errorf("查询 Amis 登录用户失败: %w", err)
	}

	if user.Status != "active" {
		return nil, fmt.Errorf("当前用户已被停用")
	}

	return &user, nil
}

// ssoTicketKey 负责生成 Redis 中的票据键。
func (s *AmisService) ssoTicketKey(ticket string) string {
	return fmt.Sprintf("amis:sso:%s", strings.TrimSpace(ticket))
}

// defaultSchemaJSON 负责按项目生成默认智能家居 H5 Dashboard 页面。
func (s *AmisService) defaultSchemaJSON(project *model.AppProject) string {
	projectName := "智能家居应用"
	if project != nil && strings.TrimSpace(project.Name) != "" {
		projectName = strings.TrimSpace(project.Name)
	}

	defaultSchema := map[string]any{
		"type":      "page",
		"title":     projectName + " 低代码工作台",
		"className": "smart-dashboard-page",
		"data": map[string]any{
			"readonlyDeviceApi":        "/api/v1/devices",
			"readonlyAnalyticsApi":     "/api/v1/data/analytics",
			"readonlyQueryApi":         "/api/v1/data/query",
			"readonlyVisualizationApi": "/api/v1/data/visualization",
		},
		"body": []any{
			smartDashboardContainer("smart-dashboard-root", []any{
				smartDashboardContainer("smart-dashboard", []any{
					smartDashboardComponent("smart-dashboard-hero", map[string]any{
						"title":    "全屋运行概览",
						"subtitle": projectName + " · 设备、环境、能耗与安防状态统一监测",
						"status":   "运行稳定",
						"syncText": "最近同步 1 分钟前",
					}),
					smartDashboardContainer("smart-dashboard__metrics", []any{
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "在线设备", "value": 128, "unit": "台", "trend": "较昨日 +12%", "level": "success", "desktopSpan": 3}),
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "居住舒适度", "value": 92, "unit": "%", "trend": "温湿度与空气质量良好", "desktopSpan": 3}),
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "今日能耗", "value": 68, "unit": "kWh", "trend": "峰值负载 72%", "desktopSpan": 3}),
						smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "待处理告警", "value": 3, "unit": "个", "trend": "含 1 个高优先级", "level": "warning", "desktopSpan": 3}),
					}),
					smartDashboardContainer("smart-dashboard__main", []any{
						smartDashboardComponent("smart-dashboard-trend-panel", map[string]any{
							"title":       "室内环境与能耗走势",
							"subtitle":    "环境趋势",
							"apiBinding":  "/api/v1/data/analytics",
							"desktopSpan": 7,
							"values": []any{
								map[string]any{"label": "08:00", "value": "21°C", "width": 58},
								map[string]any{"label": "10:00", "value": "22°C", "width": 66},
								map[string]any{"label": "12:00", "value": "24°C", "width": 88},
								map[string]any{"label": "14:00", "value": "23°C", "width": 76},
							},
							"items": []any{"PM2.5|18|优", "湿度|46%|舒适", "负载|68%|平稳"},
						}),
						smartDashboardComponent("smart-dashboard-room-panel", map[string]any{
							"title":       "重点空间运行状态",
							"subtitle":    "房间状态",
							"apiBinding":  "/api/v1/devices",
							"desktopSpan": 5,
							"items": []any{
								"客厅|灯光开启 · 空调制冷 24°C|正常",
								"主卧|空气质量良好 · 窗帘 75%|舒适",
								"玄关|门锁已上锁 · 门磁在线|安全",
								"庭院|摄像头在线 · 夜间巡航开启|在线",
							},
						}),
					}),
					smartDashboardContainer("smart-dashboard__secondary", []any{
						smartDashboardComponent("smart-dashboard-alert-panel", map[string]any{
							"title":       "事件与风险",
							"subtitle":    "安防告警",
							"apiBinding":  "/api/v1/data/query",
							"desktopSpan": 6,
							"items":       []any{"高|门磁异常|玄关 · 待确认", "中|烟雾预警|厨房 · 已通知", "低|设备离线|阳台传感器 · 2 分钟"},
						}),
						smartDashboardComponent("smart-dashboard-scene-panel", map[string]any{
							"title":       "自动化概览",
							"subtitle":    "场景联动",
							"apiBinding":  "/api/v1/data/visualization",
							"desktopSpan": 6,
							"actions":     []any{"回家模式|灯光、空调、窗帘联动就绪", "离家模式|安防布防与节能策略已启用", "影院模式|客厅灯光降至 30%，窗帘闭合"},
						}),
					}),
				}),
			}),
		},
	}

	content, err := json.Marshal(defaultSchema)
	if err != nil {
		return `{"type":"page","title":"智能家居应用低代码工作台","body":"默认页面初始化失败"}`
	}

	return string(content)
}

// smartDashboardContainer 负责生成 Dashboard 默认页中的布局容器，让画布能体现拖拽拼装结构。
func smartDashboardContainer(className string, body []any) map[string]any {
	return map[string]any{
		"type":          "container",
		"className":     className,
		"bodyClassName": className + "-body",
		"body":          body,
	}
}

// smartDashboardGrid 负责使用 Amis 原生栅格承载 Dashboard 布局，避免编辑器包装层压缩自定义组件宽度。
func smartDashboardGrid(className string, columns []any) map[string]any {
	return map[string]any{
		"type":      "grid",
		"className": className,
		"columns":   columns,
	}
}

// smartDashboardGridColumn 负责生成可在桌面和 H5 间自适应的 Dashboard 栅格列。
func smartDashboardGridColumn(md int, body map[string]any) map[string]any {
	return map[string]any{
		"xs":   12,
		"sm":   6,
		"md":   md,
		"body": body,
	}
}

// smartDashboardComponent 负责生成 Dashboard 默认页中的可拖拽自定义组件节点。
func smartDashboardComponent(componentType string, attrs map[string]any) map[string]any {
	node := map[string]any{"type": componentType}
	for key, value := range attrs {
		node[key] = value
	}

	return node
}

// countAmisComponents 负责统计 Schema 中的组件节点数量。
func countAmisComponents(schemaJSON string) int {
	var payload any
	if err := json.Unmarshal([]byte(schemaJSON), &payload); err != nil {
		return 0
	}

	return walkAmisComponentCount(payload)
}

// walkAmisComponentCount 负责递归统计带有 type 的对象节点。
func walkAmisComponentCount(node any) int {
	switch value := node.(type) {
	case map[string]any:
		count := 0
		if _, ok := value["type"].(string); ok {
			count++
		}
		for _, child := range value {
			count += walkAmisComponentCount(child)
		}
		return count
	case []any:
		count := 0
		for _, child := range value {
			count += walkAmisComponentCount(child)
		}
		return count
	default:
		return 0
	}
}
