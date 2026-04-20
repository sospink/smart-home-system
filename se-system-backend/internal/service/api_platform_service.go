package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/config"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	// APIPlatformProtocolREST 表示 REST 接口。
	APIPlatformProtocolREST = "REST"
	// APIPlatformProtocolWebSocket 表示 WebSocket 通道。
	APIPlatformProtocolWebSocket = "WebSocket"
	// APIPlatformProtocolMQTT 表示 MQTT Topic。
	APIPlatformProtocolMQTT = "MQTT"
)

const (
	// APIPlatformStatusAvailable 表示当前阶段可直接调试。
	APIPlatformStatusAvailable = "available"
	// APIPlatformStatusPlanned 表示当前阶段仅文档预留，后续可扩。
	APIPlatformStatusPlanned = "planned"
)

// APIPlatformOverview 描述 API 开放平台总览页所需的统计信息。
type APIPlatformOverview struct {
	RESTEndpointCount   int              `json:"rest_endpoint_count"`
	RESTGroupCount      int              `json:"rest_group_count"`
	WebSocketEventCount int              `json:"websocket_event_count"`
	MQTTTopicCount      int              `json:"mqtt_topic_count"`
	DocSectionCount     int              `json:"doc_section_count"`
	DebuggerPath        string           `json:"debugger_path"`
	APIBaseURL          string           `json:"api_base_url"`
	WebSocketURL        string           `json:"websocket_url"`
	MQTTBrokerURL       string           `json:"mqtt_broker_url"`
	AvailableCount      int              `json:"available_count"`
	PlannedCount        int              `json:"planned_count"`
	RecentDebugActions  []APIDebugAction `json:"recent_debug_actions"`
}

// APIParameterField 描述单个参数字段定义。
type APIParameterField struct {
	Name         string   `json:"name"`
	Label        string   `json:"label"`
	In           string   `json:"in"`
	Type         string   `json:"type"`
	Required     bool     `json:"required"`
	Description  string   `json:"description"`
	DefaultValue string   `json:"default_value"`
	Options      []string `json:"options"`
}

// APIRequestSchema 描述请求参数结构。
type APIRequestSchema struct {
	PathParams  []APIParameterField `json:"path_params"`
	QueryParams []APIParameterField `json:"query_params"`
	Headers     []APIParameterField `json:"headers"`
	BodyFields  []APIParameterField `json:"body_fields"`
	BodyMode    string              `json:"body_mode"`
}

// APIRegistryEntry 描述统一接口注册中心中的单条能力。
type APIRegistryEntry struct {
	ID                string           `json:"id"`
	NameZh            string           `json:"name_zh"`
	Group             string           `json:"group"`
	Protocol          string           `json:"protocol"`
	Method            string           `json:"method"`
	Path              string           `json:"path"`
	Channel           string           `json:"channel"`
	Topic             string           `json:"topic"`
	AuthType          string           `json:"auth_type"`
	Description       string           `json:"description"`
	SourceType        string           `json:"source_type"`
	Status            string           `json:"status"`
	WorkspaceRequired bool             `json:"workspace_required"`
	RequiresHardware  bool             `json:"requires_hardware"`
	RequiresBroker    bool             `json:"requires_broker"`
	Tags              []string         `json:"tags"`
	ContractClauses   []string         `json:"contract_clauses"`
	RequestSchema     APIRequestSchema `json:"request_schema"`
	ResponseSchema    any              `json:"response_schema"`
	SampleRequest     string           `json:"sample_request"`
	SampleResponse    string           `json:"sample_response"`
	BrokerProfile     string           `json:"broker_profile"`
	TopicTemplate     string           `json:"topic_template"`
	QoS               string           `json:"qos"`
	Retain            bool             `json:"retain"`
}

// APIEndpointItem 描述 RESTful API 列表中的单个接口项。
type APIEndpointItem struct {
	ID                string           `json:"id"`
	Group             string           `json:"group"`
	Name              string           `json:"name"`
	Method            string           `json:"method"`
	Path              string           `json:"path"`
	AuthType          string           `json:"auth_type"`
	Status            string           `json:"status"`
	Description       string           `json:"description"`
	RequestExample    string           `json:"request_example"`
	ResponseExample   string           `json:"response_example"`
	Tags              []string         `json:"tags"`
	SourceType        string           `json:"source_type"`
	WorkspaceRequired bool             `json:"workspace_required"`
	RequiresHardware  bool             `json:"requires_hardware"`
	RequiresBroker    bool             `json:"requires_broker"`
	ContractClauses   []string         `json:"contract_clauses"`
	RequestSchema     APIRequestSchema `json:"request_schema"`
}

// APIRESTCatalog 描述 REST 接口文档页的数据结构。
type APIRESTCatalog struct {
	APIBaseURL string            `json:"api_base_url"`
	AuthHeader string            `json:"auth_header"`
	Groups     []string          `json:"groups"`
	Items      []APIEndpointItem `json:"items"`
}

// APIRealtimeEvent 描述 WebSocket 事件文档的单条事件说明。
type APIRealtimeEvent struct {
	Name           string `json:"name"`
	Direction      string `json:"direction"`
	Description    string `json:"description"`
	PayloadExample string `json:"payload_example"`
}

// APIWebSocketChannel 描述单个 WebSocket 通道。
type APIWebSocketChannel struct {
	Entry             APIRegistryEntry    `json:"entry"`
	ConnectionURL     string              `json:"connection_url"`
	Heartbeat         string              `json:"heartbeat"`
	AuthMode          string              `json:"auth_mode"`
	EventStructure    []string            `json:"event_structure"`
	Events            []APIRealtimeEvent  `json:"events"`
	ConnectionExample string              `json:"connection_example"`
}

// APIWebSocketDocument 描述 WebSocket 文档页需要展示的内容。
type APIWebSocketDocument struct {
	ConnectionURL  string                `json:"connection_url"`
	Protocol       string                `json:"protocol"`
	Heartbeat      string                `json:"heartbeat"`
	AuthMode       string                `json:"auth_mode"`
	UsageSteps     []string              `json:"usage_steps"`
	Events         []APIRealtimeEvent    `json:"events"`
	ConnectionCode string                `json:"connection_code"`
	Channels       []APIWebSocketChannel `json:"channels"`
}

// APIMQTTTopic 描述 MQTT 文档页的单个 Topic 项。
type APIMQTTTopic struct {
	ID                string           `json:"id"`
	Topic             string           `json:"topic"`
	Direction         string           `json:"direction"`
	QoS               string           `json:"qos"`
	Description       string           `json:"description"`
	PayloadExample    string           `json:"payload_example"`
	Status            string           `json:"status"`
	SourceType        string           `json:"source_type"`
	RequiresBroker    bool             `json:"requires_broker"`
	RequiresHardware  bool             `json:"requires_hardware"`
	WorkspaceRequired bool             `json:"workspace_required"`
	ContractClauses   []string         `json:"contract_clauses"`
	RequestSchema     APIRequestSchema `json:"request_schema"`
}

// APIMQTTDocument 描述 MQTT 订阅发布文档页。
type APIMQTTDocument struct {
	BrokerURL     string         `json:"broker_url"`
	ClientPattern string         `json:"client_pattern"`
	AuthMode      string         `json:"auth_mode"`
	UsageSteps    []string       `json:"usage_steps"`
	Topics        []APIMQTTTopic `json:"topics"`
	SubscribeCode string         `json:"subscribe_code"`
	PublishCode   string         `json:"publish_code"`
	StatusNote    string         `json:"status_note"`
}

// APIDocumentSection 描述完整 API 文档页中的一个章节块。
type APIDocumentSection struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	Bullets     []string `json:"bullets"`
	CodeExample string   `json:"code_example"`
}

// APIErrorCode 描述 API 文档页里的错误码说明。
type APIErrorCode struct {
	Code        string `json:"code"`
	Meaning     string `json:"meaning"`
	HandlingTip string `json:"handling_tip"`
}

// APIDebugAction 描述最近一次调试行为。
type APIDebugAction struct {
	Action     string `json:"action"`
	Path       string `json:"path"`
	StatusCode int    `json:"status_code"`
	CreatedAt  string `json:"created_at"`
}

// APIPlatformDocumentation 描述完整 API 文档页所需数据。
type APIPlatformDocumentation struct {
	APIBaseURL   string               `json:"api_base_url"`
	AuthHeader   string               `json:"auth_header"`
	Sections     []APIDocumentSection `json:"sections"`
	ErrorCodes   []APIErrorCode       `json:"error_codes"`
	QuickActions []string             `json:"quick_actions"`
	Registry     []APIRegistryEntry   `json:"registry"`
}

// APIDebuggerExecuteRequest 描述 API 调试执行请求。
type APIDebuggerExecuteRequest struct {
	EntryID     string            `json:"entry_id"`
	Method      string            `json:"method"`
	PathParams  map[string]string `json:"path_params"`
	QueryParams map[string]string `json:"query_params"`
	Headers     map[string]string `json:"headers"`
	BodyText    string            `json:"body_text"`
}

// APIDebuggerExecuteResult 描述 API 调试执行结果。
type APIDebuggerExecuteResult struct {
	EntryID         string            `json:"entry_id"`
	NameZh          string            `json:"name_zh"`
	Method          string            `json:"method"`
	Path            string            `json:"path"`
	ResolvedPath    string            `json:"resolved_path"`
	StatusCode      int               `json:"status_code"`
	Success         bool              `json:"success"`
	DurationMS      int64             `json:"duration_ms"`
	RequestSnapshot map[string]any    `json:"request_snapshot"`
	ResponseHeaders map[string]string `json:"response_headers"`
	ResponseBody    any               `json:"response_body"`
	CurlCommand     string            `json:"curl_command"`
}

// APIWebSocketSessionRequest 描述 WebSocket 调试会话请求。
type APIWebSocketSessionRequest struct {
	EntryID string `json:"entry_id"`
	Action  string `json:"action"`
}

// APIWebSocketSession 描述 WebSocket 调试会话返回。
type APIWebSocketSession struct {
	EntryID       string             `json:"entry_id"`
	NameZh        string             `json:"name_zh"`
	Action        string             `json:"action"`
	ConnectionURL string             `json:"connection_url"`
	Heartbeat     string             `json:"heartbeat"`
	AuthMode      string             `json:"auth_mode"`
	EventStructure []string          `json:"event_structure"`
	Events        []APIRealtimeEvent `json:"events"`
	Message       string             `json:"message"`
}

// APIMQTTSessionRequest 描述 MQTT 调试会话请求。
type APIMQTTSessionRequest struct {
	EntryID string `json:"entry_id"`
	Action  string `json:"action"`
	Payload string `json:"payload"`
}

// APIMQTTSessionLog 描述 MQTT 调试日志。
type APIMQTTSessionLog struct {
	Timestamp string `json:"timestamp"`
	Direction string `json:"direction"`
	Topic     string `json:"topic"`
	Message   string `json:"message"`
	Status    string `json:"status"`
}

// APIMQTTSessionResult 描述 MQTT 调试会话返回。
type APIMQTTSessionResult struct {
	EntryID       string              `json:"entry_id"`
	NameZh        string              `json:"name_zh"`
	Action        string              `json:"action"`
	BrokerProfile string              `json:"broker_profile"`
	StatusNote    string              `json:"status_note"`
	Message       string              `json:"message"`
	Logs          []APIMQTTSessionLog `json:"logs"`
}

// APIPlatformService 负责集中输出 API 开放平台所需的文档化元数据和联调能力。
type APIPlatformService struct {
	cfg             config.Config
	db              *gorm.DB
	redis           *redis.Client
	audits          *AuditService
	users           *UserService
	devices         *DeviceService
	projects        *ProjectService
	projectVersions *ProjectVersionService
	releases        *AppReleaseService
	data            *DataService
}

// NewAPIPlatformService 负责创建 API 开放平台服务。
func NewAPIPlatformService(
	cfg config.Config,
	db *gorm.DB,
	redisClient *redis.Client,
	auditService *AuditService,
	userService *UserService,
	deviceService *DeviceService,
	projectService *ProjectService,
	projectVersionService *ProjectVersionService,
	releaseService *AppReleaseService,
	dataService *DataService,
) *APIPlatformService {
	return &APIPlatformService{
		cfg:             cfg,
		db:              db,
		redis:           redisClient,
		audits:          auditService,
		users:           userService,
		devices:         deviceService,
		projects:        projectService,
		projectVersions: projectVersionService,
		releases:        releaseService,
		data:            dataService,
	}
}

// GetOverview 负责返回 API 开放平台总览页所需的统计信息。
func (s *APIPlatformService) GetOverview(ctx context.Context) APIPlatformOverview {
	restCatalog := s.ListRESTEndpoints(ctx)
	websocketDoc := s.GetWebSocketDocument(ctx)
	mqttDoc := s.GetMQTTDocument(ctx)
	documentation := s.GetDocumentation(ctx)
	registry := s.registry()

	availableCount := 0
	plannedCount := 0
	for _, entry := range registry {
		if entry.Status == APIPlatformStatusAvailable {
			availableCount++
			continue
		}

		plannedCount++
	}

	return APIPlatformOverview{
		RESTEndpointCount:   len(restCatalog.Items),
		RESTGroupCount:      len(restCatalog.Groups),
		WebSocketEventCount: len(websocketDoc.Events),
		MQTTTopicCount:      len(mqttDoc.Topics),
		DocSectionCount:     len(documentation.Sections),
		DebuggerPath:        "/admin/api/debugger",
		APIBaseURL:          restCatalog.APIBaseURL,
		WebSocketURL:        websocketDoc.ConnectionURL,
		MQTTBrokerURL:       mqttDoc.BrokerURL,
		AvailableCount:      availableCount,
		PlannedCount:        plannedCount,
		RecentDebugActions:  s.listRecentDebugActions(ctx),
	}
}

// ListRESTEndpoints 负责输出 RESTful API 接口目录。
func (s *APIPlatformService) ListRESTEndpoints(_ context.Context) APIRESTCatalog {
	items := make([]APIEndpointItem, 0)
	groupSet := make(map[string]struct{})
	for _, entry := range s.registry() {
		if entry.Protocol != APIPlatformProtocolREST {
			continue
		}

		groupSet[entry.Group] = struct{}{}
		items = append(items, APIEndpointItem{
			ID:                entry.ID,
			Group:             entry.Group,
			Name:              entry.NameZh,
			Method:            entry.Method,
			Path:              entry.Path,
			AuthType:          entry.AuthType,
			Status:            entry.Status,
			Description:       entry.Description,
			RequestExample:    entry.SampleRequest,
			ResponseExample:   entry.SampleResponse,
			Tags:              entry.Tags,
			SourceType:        entry.SourceType,
			WorkspaceRequired: entry.WorkspaceRequired,
			RequiresHardware:  entry.RequiresHardware,
			RequiresBroker:    entry.RequiresBroker,
			ContractClauses:   entry.ContractClauses,
			RequestSchema:     entry.RequestSchema,
		})
	}

	groups := setToSortedList(groupSet)
	return APIRESTCatalog{
		APIBaseURL: s.apiBaseURL(),
		AuthHeader: "Authorization: Bearer <access_token>",
		Groups:     groups,
		Items:      items,
	}
}

// GetWebSocketDocument 负责返回 WebSocket 接口文档页所需内容。
func (s *APIPlatformService) GetWebSocketDocument(_ context.Context) APIWebSocketDocument {
	channels := make([]APIWebSocketChannel, 0)
	events := make([]APIRealtimeEvent, 0)
	for _, entry := range s.registry() {
		if entry.Protocol != APIPlatformProtocolWebSocket {
			continue
		}

		channelEvents := []APIRealtimeEvent{
			{
				Name:           "device_status_snapshot",
				Direction:      "服务端 → 客户端",
				Description:    "返回当前工作空间设备状态快照、最近上报时间与信号强度。",
				PayloadExample: entry.SampleResponse,
			},
		}
		channels = append(channels, APIWebSocketChannel{
			Entry:              entry,
			ConnectionURL:      s.webSocketURL(),
			Heartbeat:          "当前服务端保持 3 秒级状态广播与连接保活。",
			AuthMode:           "继承当前登录态与工作空间上下文",
			EventStructure:     []string{"eventType", "deviceCode", "tenantCode", "timestamp", "payload", "source"},
			Events:             channelEvents,
			ConnectionExample:  "const socket = new WebSocket('ws://localhost:8080/api/v1/ws/device-status');",
		})
		events = append(events, channelEvents...)
	}

	return APIWebSocketDocument{
		ConnectionURL:  s.webSocketURL(),
		Protocol:       "JSON 文本消息 + 事件快照推送",
		Heartbeat:      "当前服务端按 3 秒级广播，并在断线后允许前端重连。",
		AuthMode:       "当前阶段以平台登录态和工作空间为准",
		UsageSteps:     []string{"先选择通道并创建监听会话。", "创建成功后建立浏览器 WebSocket 连接。", "收到快照后按事件结构解析 JSON，并结合工作空间展示结果。", "断线或空事件时保留状态提示并支持重连。"},
		Events:         events,
		ConnectionCode: "const socket = new WebSocket('ws://localhost:8080/api/v1/ws/device-status')",
		Channels:       channels,
	}
}

// GetMQTTDocument 负责返回 MQTT 订阅发布文档页所需内容。
func (s *APIPlatformService) GetMQTTDocument(_ context.Context) APIMQTTDocument {
	topics := make([]APIMQTTTopic, 0)
	for _, entry := range s.registry() {
		if entry.Protocol != APIPlatformProtocolMQTT {
			continue
		}

		topics = append(topics, APIMQTTTopic{
			ID:                entry.ID,
			Topic:             entry.Topic,
			Direction:         entry.Method,
			QoS:               entry.QoS,
			Description:       entry.Description,
			PayloadExample:    entry.SampleRequest,
			Status:            entry.Status,
			SourceType:        entry.SourceType,
			RequiresBroker:    entry.RequiresBroker,
			RequiresHardware:  entry.RequiresHardware,
			WorkspaceRequired: entry.WorkspaceRequired,
			ContractClauses:   entry.ContractClauses,
			RequestSchema:     entry.RequestSchema,
		})
	}

	return APIMQTTDocument{
		BrokerURL:     "mqtt://platform-debug.internal",
		ClientPattern: "smart-home-debug-{tenantCode}-{userId}",
		AuthMode:      "当前阶段使用平台内部调试会话，不直连真实 Broker",
		UsageSteps:    []string{"先在 Topic 目录中选择已支持的 Topic。", "使用平台内调试台执行连接测试、发布模拟或订阅日志查看。", "需要真实 Broker 或真实设备的项会标记为预留扩展。", "后续接入 EMQX 后只升级执行器，不改页面结构。"},
		Topics:        topics,
		SubscribeCode: "POST /api/v1/api-platform/mqtt/session { entry_id, action: 'subscribe' }",
		PublishCode:   "POST /api/v1/api-platform/mqtt/session { entry_id, action: 'publish', payload: '{...}' }",
		StatusNote:    "当前页面属于平台内调试台，支持 Topic 文档、连接测试、报文模拟与日志查看；真实 Broker 联调属于后续扩展。",
	}
}

// GetDocumentation 负责返回完整 API 文档页所需内容。
func (s *APIPlatformService) GetDocumentation(_ context.Context) APIPlatformDocumentation {
	registry := s.registry()
	return APIPlatformDocumentation{
		APIBaseURL: s.apiBaseURL(),
		AuthHeader: "Authorization: Bearer <access_token>",
		Sections: []APIDocumentSection{
			{
				Key:     "quick-start",
				Title:   "快速开始",
				Summary: "通过目录页、调试器和监听台完成平台内部联调。",
				Bullets: []string{"先登录平台并确认当前工作空间。", "从 REST 目录选择接口，一键跳到调试器。", "需要实时监听时切换到 WebSocket 监听台。", "需要消息模拟时使用 MQTT 平台内调试台。"},
				CodeExample: "curl -H 'Authorization: Bearer <token>' http://localhost:8080/api/v1/users?page=1&pageSize=10",
			},
			{
				Key:     "auth-and-workspace",
				Title:   "鉴权与工作空间",
				Summary: "当前 API 平台以平台内部联调为主，所有调试请求默认继承登录态和工作空间。",
				Bullets: []string{"REST 调试自动继承 Bearer Token。", "工作空间由当前会话解析，禁止跨租户访问。", "文档页会标记接口是否要求工作空间。", "无权限、未登录、跨租户访问均返回中文错误。"},
				CodeExample: "{\n  \"Authorization\": \"Bearer <access_token>\",\n  \"X-Workspace-ID\": \"sample-room-a\"\n}",
			},
			{
				Key:     "protocol-status",
				Title:   "协议状态说明",
				Summary: "REST、WebSocket、MQTT 当前能力和后续扩展能力统一由注册中心标记。",
				Bullets: []string{"available 表示当前阶段可直接调试。", "planned 表示后续硬件/Broker 接入后可升级。", "requiresBroker 标记真实 Broker 依赖。", "requiresHardware 标记真实设备依赖。"},
				CodeExample: "{ \"protocol\": \"MQTT\", \"status\": \"planned\", \"requiresBroker\": true }",
			},
			{
				Key:     "debugger",
				Title:   "在线调试说明",
				Summary: "调试器支持目录选接口、参数编辑、示例恢复、响应查看、复制 curl。",
				Bullets: []string{"当前阶段仅允许调试注册中心中的内部接口。", "至少覆盖 users、devices、projects、versions、releases、data/query。", "响应区展示状态码、响应头、响应体和耗时。", "所有调试动作写入审计日志。"},
				CodeExample: "POST /api/v1/api-platform/debugger/execute",
			},
		},
		ErrorCodes: []APIErrorCode{
			{Code: "200", Meaning: "执行成功", HandlingTip: "按返回的响应体继续联调或记录结果。"},
			{Code: "400", Meaning: "参数非法或调试配置错误", HandlingTip: "检查路径参数、查询参数、请求体格式。"},
			{Code: "401", Meaning: "未登录或令牌失效", HandlingTip: "重新登录平台后再发起调试请求。"},
			{Code: "403", Meaning: "无权限或跨工作空间访问", HandlingTip: "确认当前工作空间和角色权限是否匹配。"},
			{Code: "404", Meaning: "资源不存在", HandlingTip: "确认目标资源编号、Topic 或通道是否存在。"},
			{Code: "500", Meaning: "平台内部执行异常", HandlingTip: "查看审计日志和控制台响应详情。"},
		},
		QuickActions: []string{"/admin/api/rest", "/admin/api/websocket", "/admin/api/mqtt", "/admin/api/debugger"},
		Registry:     registry,
	}
}

// ExecuteDebugger 负责执行平台内部 REST 调试请求。
func (s *APIPlatformService) ExecuteDebugger(
	ctx context.Context,
	req APIDebuggerExecuteRequest,
) (*APIDebuggerExecuteResult, error) {
	entry, err := s.findRegistryEntry(req.EntryID, APIPlatformProtocolREST)
	if err != nil {
		return nil, err
	}
	if entry.Status != APIPlatformStatusAvailable {
		return nil, fmt.Errorf("当前接口尚未开放调试能力")
	}

	if normalizedMethod := strings.ToUpper(strings.TrimSpace(req.Method)); normalizedMethod != "" && normalizedMethod != entry.Method {
		return nil, fmt.Errorf("请求方法与接口定义不匹配")
	}

	startedAt := time.Now()
	resolvedPath, requestSnapshot := s.buildRequestSnapshot(entry, req)
	responseHeaders := map[string]string{
		"Content-Type":   "application/json; charset=utf-8",
		"X-Debug-Entry":  entry.ID,
		"X-Workspace-ID": resolveOptionalTenantCode(ctx, s.db, s.redis),
	}

	var (
		statusCode   = 200
		responseBody any
	)

	switch entry.ID {
	case "users-list":
		result, execErr := s.users.ListUsers(ctx, UserListQuery{
			Page:       parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:   parseIntOrDefault(req.QueryParams["pageSize"], 10),
			Keyword:    strings.TrimSpace(req.QueryParams["keyword"]),
			RoleCode:   strings.TrimSpace(req.QueryParams["roleCode"]),
			Status:     strings.TrimSpace(req.QueryParams["status"]),
			TenantCode: strings.TrimSpace(req.QueryParams["tenantCode"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询用户列表成功", result)
	case "users-update-status":
		bodyMap, parseErr := parseJSONBody(req.BodyText)
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		userID, parseErr := parseUint(bodyMap["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的用户 ID"}
			break
		}
		result, execErr := s.users.UpdateStatus(ctx, userID, asString(bodyMap["status"]))
		statusCode, responseBody = s.wrapDebugResponse(execErr, "更新用户状态成功", result)
	case "devices-list":
		result, execErr := s.devices.ListDevices(ctx, DeviceListQuery{
			Page:       parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:   parseIntOrDefault(req.QueryParams["pageSize"], 10),
			Keyword:    strings.TrimSpace(req.QueryParams["keyword"]),
			Status:     strings.TrimSpace(req.QueryParams["status"]),
			Category:   strings.TrimSpace(req.QueryParams["category"]),
			TenantCode: strings.TrimSpace(req.QueryParams["tenantCode"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询设备列表成功", result)
	case "devices-detail":
		deviceID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的设备 ID"}
			break
		}
		result, execErr := s.devices.GetDevice(ctx, deviceID)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询设备详情成功", result)
	case "devices-control":
		deviceID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的设备 ID"}
			break
		}
		bodyMap, parseErr := parseJSONBody(req.BodyText)
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		result, execErr := s.devices.ControlDevice(ctx, deviceID, DeviceControlInput{
			Command: asString(bodyMap["command"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "执行设备远程控制成功", result)
	case "projects-list":
		result, execErr := s.projects.ListProjects(ctx, ProjectListQuery{
			Page:       parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:   parseIntOrDefault(req.QueryParams["pageSize"], 10),
			Keyword:    strings.TrimSpace(req.QueryParams["keyword"]),
			Status:     strings.TrimSpace(req.QueryParams["status"]),
			TargetType: strings.TrimSpace(req.QueryParams["targetType"]),
			TenantCode: strings.TrimSpace(req.QueryParams["tenantCode"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询应用项目列表成功", result)
	case "project-versions":
		projectID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的项目 ID"}
			break
		}
		result, execErr := s.projectVersions.ListVersions(ctx, ProjectVersionListQuery{
			ProjectID:   projectID,
			Page:        parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:    parseIntOrDefault(req.QueryParams["pageSize"], 10),
			Keyword:     strings.TrimSpace(req.QueryParams["keyword"]),
			TriggerType: strings.TrimSpace(req.QueryParams["triggerType"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询应用版本列表成功", result)
	case "releases-list":
		result, execErr := s.releases.ListReleases(ctx, AppReleaseListQuery{
			Page:          parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:      parseIntOrDefault(req.QueryParams["pageSize"], 10),
			ProjectID:     parseUintStringOrZero(req.QueryParams["projectId"]),
			Status:        strings.TrimSpace(req.QueryParams["status"]),
			PublishTarget: strings.TrimSpace(req.QueryParams["publishTarget"]),
			Keyword:       strings.TrimSpace(req.QueryParams["keyword"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询应用发布列表成功", result)
	case "data-query":
		result, execErr := s.data.QueryTelemetry(ctx, DataQueryParams{
			Page:       parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:   parseIntOrDefault(req.QueryParams["pageSize"], 10),
			DeviceID:   parseUintStringOrZero(req.QueryParams["deviceId"]),
			SourceType: strings.TrimSpace(req.QueryParams["sourceType"]),
			MetricType: strings.TrimSpace(req.QueryParams["metricType"]),
			Keyword:    strings.TrimSpace(req.QueryParams["keyword"]),
			StartAt:    strings.TrimSpace(req.QueryParams["startAt"]),
			EndAt:      strings.TrimSpace(req.QueryParams["endAt"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询时序数据成功", result)
	case "roles-list":
		result, execErr := s.usersRoleListProxy(ctx, req)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询角色列表成功", result)
	case "tenants-list":
		result, execErr := s.tenantsListProxy(ctx, req)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询工作空间列表成功", result)
	case "device-models-list":
		result, execErr := s.deviceModelsListProxy(ctx, req)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询设备模型列表成功", result)
	case "device-gateway-overview":
		result, execErr := s.devices.deviceGateway.GetOverview(ctx)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询设备接入网关总览成功", result)
	default:
		return nil, fmt.Errorf("当前接口暂未接入真实调试执行器")
	}

	return &APIDebuggerExecuteResult{
		EntryID:         entry.ID,
		NameZh:          entry.NameZh,
		Method:          entry.Method,
		Path:            entry.Path,
		ResolvedPath:    resolvedPath,
		StatusCode:      statusCode,
		Success:         statusCode >= 200 && statusCode < 300,
		DurationMS:      time.Since(startedAt).Milliseconds(),
		RequestSnapshot: requestSnapshot,
		ResponseHeaders: responseHeaders,
		ResponseBody:    responseBody,
		CurlCommand:     buildCurlCommand(s.apiBaseURL(), entry, req),
	}, nil
}

// OpenWebSocketSession 负责创建或关闭 WebSocket 调试会话。
func (s *APIPlatformService) OpenWebSocketSession(
	_ context.Context,
	req APIWebSocketSessionRequest,
) (*APIWebSocketSession, error) {
	entry, err := s.findRegistryEntry(req.EntryID, APIPlatformProtocolWebSocket)
	if err != nil {
		return nil, err
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		action = "connect"
	}
	if action != "connect" && action != "disconnect" {
		return nil, fmt.Errorf("不支持的 WebSocket 调试动作")
	}

	return &APIWebSocketSession{
		EntryID:        entry.ID,
		NameZh:         entry.NameZh,
		Action:         action,
		ConnectionURL:  s.webSocketURL(),
		Heartbeat:      "当前服务端按 3 秒级广播设备状态快照。",
		AuthMode:       "当前阶段直接监听平台内部通道",
		EventStructure: []string{"eventType", "deviceCode", "tenantCode", "timestamp", "payload", "source"},
		Events: []APIRealtimeEvent{
			{
				Name:           "device_status_snapshot",
				Direction:      "服务端 → 客户端",
				Description:    "返回当前工作空间设备状态快照。",
				PayloadExample: entry.SampleResponse,
			},
		},
		Message: fmt.Sprintf("WebSocket 调试会话%s成功", map[string]string{"connect": "创建", "disconnect": "关闭"}[action]),
	}, nil
}

// ExecuteMQTTSession 负责执行 MQTT 平台内调试会话。
func (s *APIPlatformService) ExecuteMQTTSession(
	_ context.Context,
	req APIMQTTSessionRequest,
) (*APIMQTTSessionResult, error) {
	entry, err := s.findRegistryEntry(req.EntryID, APIPlatformProtocolMQTT)
	if err != nil {
		return nil, err
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		action = "test"
	}
	if action != "test" && action != "publish" && action != "subscribe" {
		return nil, fmt.Errorf("不支持的 MQTT 调试动作")
	}

	payload := strings.TrimSpace(req.Payload)
	if payload == "" {
		payload = entry.SampleRequest
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	logs := []APIMQTTSessionLog{
		{
			Timestamp: now,
			Direction: "系统",
			Topic:     entry.Topic,
			Message:   "平台内调试台已建立模拟会话，当前阶段未接入真实 Broker。",
			Status:    "info",
		},
	}
	switch action {
	case "publish":
		logs = append(logs, APIMQTTSessionLog{
			Timestamp: now,
			Direction: "发布",
			Topic:     entry.Topic,
			Message:   payload,
			Status:    "success",
		})
	case "subscribe":
		logs = append(logs, APIMQTTSessionLog{
			Timestamp: now,
			Direction: "订阅",
			Topic:     entry.Topic,
			Message:   strings.ReplaceAll(entry.SampleResponse, "\n", " "),
			Status:    "success",
		})
	default:
		logs = append(logs, APIMQTTSessionLog{
			Timestamp: now,
			Direction: "测试",
			Topic:     entry.Topic,
			Message:   "连接测试成功，可继续执行发布或订阅模拟。",
			Status:    "success",
		})
	}

	return &APIMQTTSessionResult{
		EntryID:       entry.ID,
		NameZh:        entry.NameZh,
		Action:        action,
		BrokerProfile: "platform-debug",
		StatusNote:    "当前页面属于平台内调试台，支持 Topic 文档、连接测试、报文模拟与日志查看；真实 Broker 联调属于后续扩展。",
		Message:       "MQTT 调试动作执行成功",
		Logs:          logs,
	}, nil
}

// registry 负责返回 API 平台统一注册中心。
func (s *APIPlatformService) registry() []APIRegistryEntry {
	return []APIRegistryEntry{
		s.restEntry("users-list", "用户列表", "用户与权限", "GET", "/users", "分页查询当前工作空间用户账号与角色信息。", APIPlatformStatusAvailable, []string{"用户", "分页"}, []string{"第4条", "第17条", "第20条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "roleCode", Label: "角色编码", In: "query", Type: "string"}, {Name: "status", Label: "状态", In: "query", Type: "string", Options: []string{"active", "disabled"}}},
		}, "GET /api/v1/users?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("users-update-status", "更新用户状态", "用户与权限", "PATCH", "/users/:id/status", "用于演示成功/失败返回与权限校验。", APIPlatformStatusAvailable, []string{"用户", "状态更新"}, []string{"第4条", "▲第21条"}, APIRequestSchema{
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "id", Label: "用户ID", In: "body", Type: "number", Required: true, DefaultValue: "1"}, {Name: "status", Label: "状态", In: "body", Type: "string", Required: true, Options: []string{"active", "disabled", "invalid"}, DefaultValue: "disabled"}},
		}, "{\n  \"id\": 1,\n  \"status\": \"disabled\"\n}", "{\n  \"id\": 1,\n  \"status\": \"disabled\"\n}"),
		s.restEntry("roles-list", "角色列表", "用户与权限", "GET", "/roles", "分页查询当前工作空间角色与权限集合。", APIPlatformStatusAvailable, []string{"角色", "权限"}, []string{"第4条", "第17条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}},
		}, "GET /api/v1/roles?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("tenants-list", "工作空间列表", "用户与权限", "GET", "/tenants", "查询工作空间与当前激活状态。", APIPlatformStatusAvailable, []string{"工作空间", "多租户"}, []string{"第4条", "第17条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "status", Label: "状态", In: "query", Type: "string", Options: []string{"active", "disabled"}}},
		}, "GET /api/v1/tenants?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("devices-list", "设备列表", "设备接入与管理", "GET", "/devices", "分页查询当前工作空间设备状态、ProductKey 与标签。", APIPlatformStatusAvailable, []string{"设备", "分页"}, []string{"第4条", "第17条", "第20条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "status", Label: "状态", In: "query", Type: "string", Options: []string{"online", "offline", "disabled"}}, {Name: "category", Label: "设备分类", In: "query", Type: "string"}},
		}, "GET /api/v1/devices?page=1&pageSize=10&status=online", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("devices-detail", "设备详情", "设备接入与管理", "GET", "/devices/:id", "查看单个设备详情、最近上报时间和状态。", APIPlatformStatusAvailable, []string{"设备", "详情"}, []string{"第4条", "第17条"}, APIRequestSchema{
			PathParams: []APIParameterField{{Name: "id", Label: "设备ID", In: "path", Type: "number", Required: true, DefaultValue: "1"}},
		}, "GET /api/v1/devices/1", "{\n  \"id\": 1,\n  \"name\": \"客厅主灯\",\n  \"status\": \"online\"\n}"),
		s.restEntry("devices-control", "设备远程控制", "设备接入与管理", "POST", "/devices/:id/control", "触发设备开关、启停与重启控制。", APIPlatformStatusAvailable, []string{"设备", "控制"}, []string{"第4条", "▲第21条"}, APIRequestSchema{
			PathParams: []APIParameterField{{Name: "id", Label: "设备ID", In: "path", Type: "number", Required: true, DefaultValue: "1"}},
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "command", Label: "控制指令", In: "body", Type: "string", Required: true, Options: []string{"turn_on", "turn_off", "disable", "enable", "reboot"}, DefaultValue: "turn_on"}},
		}, "{\n  \"command\": \"turn_on\"\n}", "{\n  \"command\": \"turn_on\",\n  \"result_message\": \"设备状态已切换为在线\"\n}"),
		s.restEntry("device-gateway-overview", "设备接入网关总览", "设备接入与管理", "GET", "/device-gateway/overview", "查看当前工作空间网关和协议总览。", APIPlatformStatusAvailable, []string{"网关", "协议"}, []string{"第4条", "第17条"}, APIRequestSchema{}, "GET /api/v1/device-gateway/overview", "{\n  \"gateway\": {},\n  \"protocols\": []\n}"),
		s.restEntry("device-models-list", "设备模型列表", "设备接入与管理", "GET", "/device-models", "查询当前工作空间设备模型定义。", APIPlatformStatusAvailable, []string{"模型", "设备"}, []string{"第4条", "第17条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "category", Label: "设备分类", In: "query", Type: "string"}},
		}, "GET /api/v1/device-models?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("projects-list", "应用项目列表", "应用管理与发布", "GET", "/projects", "查询当前工作空间应用项目与创建容量。", APIPlatformStatusAvailable, []string{"项目", "应用"}, []string{"第4条", "第17条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "status", Label: "状态", In: "query", Type: "string", Options: []string{"draft", "published", "archived"}}, {Name: "targetType", Label: "目标类型", In: "query", Type: "string", Options: []string{"Web", "H5"}}},
		}, "GET /api/v1/projects?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("project-versions", "项目版本列表", "应用管理与发布", "GET", "/projects/:id/versions", "查看版本历史、触发方式与当前版本标记。", APIPlatformStatusAvailable, []string{"版本", "回滚"}, []string{"第4条", "第17条", "▲第21条"}, APIRequestSchema{
			PathParams:  []APIParameterField{{Name: "id", Label: "项目ID", In: "path", Type: "number", Required: true, DefaultValue: "1"}},
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "triggerType", Label: "触发方式", In: "query", Type: "string", Options: []string{"manual", "publish", "rollback"}}},
		}, "GET /api/v1/projects/1/versions?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("releases-list", "应用发布列表", "应用管理与发布", "GET", "/releases", "查看应用发布记录、访问地址和分享地址。", APIPlatformStatusAvailable, []string{"发布", "域名"}, []string{"第4条", "第17条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "projectId", Label: "项目ID", In: "query", Type: "number"}, {Name: "status", Label: "发布状态", In: "query", Type: "string"}, {Name: "publishTarget", Label: "发布目标", In: "query", Type: "string"}},
		}, "GET /api/v1/releases?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("data-query", "时序数据查询", "数据服务与分析", "GET", "/data/query", "按设备、指标、时间范围查询时序数据。", APIPlatformStatusAvailable, []string{"数据", "时序"}, []string{"第4条", "第17条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "deviceId", Label: "设备ID", In: "query", Type: "number"}, {Name: "sourceType", Label: "来源类型", In: "query", Type: "string"}, {Name: "metricType", Label: "指标类型", In: "query", Type: "string"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "startAt", Label: "开始时间", In: "query", Type: "string"}, {Name: "endAt", Label: "结束时间", In: "query", Type: "string"}},
		}, "GET /api/v1/data/query?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.webSocketEntry("device-status-stream", "设备状态监听通道", "设备接入与管理", "/api/v1/ws/device-status", "监听当前工作空间设备状态快照。", APIPlatformStatusAvailable, []string{"第4条", "第18条", "第20条"}),
		s.mqttEntry("device-status-topic", "设备状态上报 Topic", "设备接入与管理", "smart-home/{tenantCode}/device/{deviceId}/status", "subscribe", "设备上报状态、温湿度与在线情况。", APIPlatformStatusAvailable, false, false, []string{"第4条", "第19条", "第20条"}),
		s.mqttEntry("device-control-topic", "设备控制 Topic", "设备接入与管理", "smart-home/{tenantCode}/device/{deviceId}/control", "publish", "向设备发送平台内控制指令模拟。", APIPlatformStatusAvailable, false, false, []string{"第4条", "第19条", "▲第21条"}),
		s.mqttEntry("scene-trigger-topic", "场景联动触发 Topic", "应用开发工作台", "smart-home/{tenantCode}/scene/{sceneCode}/trigger", "publish", "场景联动触发 Topic，当前阶段仅支持平台内模拟。", APIPlatformStatusPlanned, true, true, []string{"第4条", "第19条"}),
		s.mqttEntry("gateway-command-topic", "网关指令 Topic", "设备接入与管理", "smart-home/{tenantCode}/gateway/{gatewayCode}/command", "publish", "网关控制通道，需后续 Broker 与硬件接入后可用。", APIPlatformStatusPlanned, true, true, []string{"第4条", "第19条"}),
	}
}

// findRegistryEntry 负责按协议查找指定注册项。
func (s *APIPlatformService) findRegistryEntry(entryID string, protocol string) (*APIRegistryEntry, error) {
	entryID = strings.TrimSpace(entryID)
	if entryID == "" {
		return nil, fmt.Errorf("缺少接口注册项编号")
	}

	for _, entry := range s.registry() {
		if entry.ID == entryID && entry.Protocol == protocol {
			item := entry
			return &item, nil
		}
	}

	return nil, fmt.Errorf("未找到目标接口注册项")
}

// wrapDebugResponse 负责把业务执行结果转换成调试器响应结构。
func (s *APIPlatformService) wrapDebugResponse(err error, successMessage string, data any) (int, any) {
	if err == nil {
		return httpStatusOK, map[string]any{
			"message": successMessage,
			"data":    data,
		}
	}

	statusCode := inferDebugStatusCode(err)
	return statusCode, map[string]any{
		"message": err.Error(),
	}
}

// listRecentDebugActions 负责返回最近的调试动作摘要。
func (s *APIPlatformService) listRecentDebugActions(ctx context.Context) []APIDebugAction {
	if s.audits == nil {
		return nil
	}

	logs, err := s.audits.ListLogs(ctx, 20)
	if err != nil {
		return nil
	}

	result := make([]APIDebugAction, 0, 6)
	for _, item := range logs {
		if !strings.Contains(item.Path, "/api-platform/") {
			continue
		}

		result = append(result, APIDebugAction{
			Action:     item.Action,
			Path:       item.Path,
			StatusCode: item.StatusCode,
			CreatedAt:  item.CreatedAt.Format("2006-01-02 15:04:05"),
		})
		if len(result) >= 6 {
			break
		}
	}

	return result
}

// apiBaseURL 负责输出当前环境的 API 基础地址。
func (s *APIPlatformService) apiBaseURL() string {
	host := strings.TrimSpace(s.cfg.HTTP.Host)
	if host == "" || host == "0.0.0.0" {
		host = "localhost"
	}

	return fmt.Sprintf("http://%s:%d/api/v1", host, s.cfg.HTTP.Port)
}

// webSocketURL 负责输出当前环境的 WebSocket 地址。
func (s *APIPlatformService) webSocketURL() string {
	host := strings.TrimSpace(s.cfg.HTTP.Host)
	if host == "" || host == "0.0.0.0" {
		host = "localhost"
	}

	return fmt.Sprintf("ws://%s:%d/api/v1/ws/device-status", host, s.cfg.HTTP.Port)
}

// restEntry 负责构造 REST 注册项。
func (s *APIPlatformService) restEntry(
	id string,
	nameZh string,
	group string,
	method string,
	path string,
	description string,
	status string,
	tags []string,
	clauses []string,
	requestSchema APIRequestSchema,
	sampleRequest string,
	sampleResponse string,
) APIRegistryEntry {
	return APIRegistryEntry{
		ID:                id,
		NameZh:            nameZh,
		Group:             group,
		Protocol:          APIPlatformProtocolREST,
		Method:            method,
		Path:              path,
		AuthType:          "Bearer Token",
		Description:       description,
		SourceType:        "platform",
		Status:            status,
		WorkspaceRequired: true,
		Tags:              tags,
		ContractClauses:   clauses,
		RequestSchema:     requestSchema,
		SampleRequest:     sampleRequest,
		SampleResponse:    sampleResponse,
	}
}

// webSocketEntry 负责构造 WebSocket 注册项。
func (s *APIPlatformService) webSocketEntry(
	id string,
	nameZh string,
	group string,
	channel string,
	description string,
	status string,
	clauses []string,
) APIRegistryEntry {
	return APIRegistryEntry{
		ID:                id,
		NameZh:            nameZh,
		Group:             group,
		Protocol:          APIPlatformProtocolWebSocket,
		Channel:           channel,
		AuthType:          "登录态继承",
		Description:       description,
		SourceType:        "platform",
		Status:            status,
		WorkspaceRequired: true,
		Tags:              []string{"实时", "状态流"},
		ContractClauses:   clauses,
		SampleResponse:    "{\n  \"eventType\": \"device_status_snapshot\",\n  \"deviceCode\": \"living-room-light-01\",\n  \"tenantCode\": \"sample-room-a\",\n  \"timestamp\": \"2026-04-16T16:20:00+08:00\",\n  \"payload\": { \"status\": \"online\", \"signalLevel\": 74 },\n  \"source\": \"device-status-hub\"\n}",
	}
}

// mqttEntry 负责构造 MQTT 注册项。
func (s *APIPlatformService) mqttEntry(
	id string,
	nameZh string,
	group string,
	topic string,
	direction string,
	description string,
	status string,
	requiresBroker bool,
	requiresHardware bool,
	clauses []string,
) APIRegistryEntry {
	return APIRegistryEntry{
		ID:                id,
		NameZh:            nameZh,
		Group:             group,
		Protocol:          APIPlatformProtocolMQTT,
		Method:            direction,
		Topic:             topic,
		AuthType:          "平台内调试会话",
		Description:       description,
		SourceType:        "platform",
		Status:            status,
		WorkspaceRequired: true,
		RequiresBroker:    requiresBroker,
		RequiresHardware:  requiresHardware,
		Tags:              []string{"MQTT", "Topic"},
		ContractClauses:   clauses,
		RequestSchema: APIRequestSchema{
			BodyMode: "json",
			BodyFields: []APIParameterField{
				{Name: "tenantCode", Label: "工作空间编码", In: "body", Type: "string", Required: true, DefaultValue: "sample-room-a"},
				{Name: "deviceId", Label: "设备标识", In: "body", Type: "string", DefaultValue: "living-room-light-01"},
				{Name: "command", Label: "指令 / 消息类型", In: "body", Type: "string", DefaultValue: "report_status"},
			},
		},
		SampleRequest:  "{\n  \"tenantCode\": \"sample-room-a\",\n  \"deviceId\": \"living-room-light-01\",\n  \"command\": \"report_status\"\n}",
		SampleResponse: "{\n  \"tenantCode\": \"sample-room-a\",\n  \"deviceId\": \"living-room-light-01\",\n  \"status\": \"online\",\n  \"temperature\": 24.6,\n  \"humidity\": 52\n}",
		BrokerProfile:  "platform-debug",
		TopicTemplate:  topic,
		QoS:            "1",
		Retain:         false,
	}
}

// usersRoleListProxy 负责代理角色列表查询，供调试器复用。
func (s *APIPlatformService) usersRoleListProxy(ctx context.Context, req APIDebuggerExecuteRequest) (*RoleListResult, error) {
	roleService := NewRoleService(s.db, s.redis)
	return roleService.ListRoles(ctx, RoleListQuery{
		Page:     parseIntOrDefault(req.QueryParams["page"], 1),
		PageSize: parseIntOrDefault(req.QueryParams["pageSize"], 10),
		Keyword:  strings.TrimSpace(req.QueryParams["keyword"]),
	})
}

// tenantsListProxy 负责代理工作空间列表查询，供调试器复用。
func (s *APIPlatformService) tenantsListProxy(ctx context.Context, req APIDebuggerExecuteRequest) (*TenantListResult, error) {
	tenantService := NewTenantService(s.db, s.redis)
	return tenantService.ListTenants(ctx, TenantListQuery{
		Page:     parseIntOrDefault(req.QueryParams["page"], 1),
		PageSize: parseIntOrDefault(req.QueryParams["pageSize"], 10),
		Keyword:  strings.TrimSpace(req.QueryParams["keyword"]),
		Status:   strings.TrimSpace(req.QueryParams["status"]),
	})
}

// deviceModelsListProxy 负责代理设备模型列表查询，供调试器复用。
func (s *APIPlatformService) deviceModelsListProxy(ctx context.Context, req APIDebuggerExecuteRequest) (*DeviceModelListResult, error) {
	deviceModelService := NewDeviceModelService(s.db, s.redis)
	return deviceModelService.ListDeviceModels(ctx, DeviceModelListQuery{
		Page:     parseIntOrDefault(req.QueryParams["page"], 1),
		PageSize: parseIntOrDefault(req.QueryParams["pageSize"], 10),
		Keyword:  strings.TrimSpace(req.QueryParams["keyword"]),
		Category: strings.TrimSpace(req.QueryParams["category"]),
	})
}

// buildRequestSnapshot 负责生成请求快照和解析后的真实路径。
func (s *APIPlatformService) buildRequestSnapshot(entry *APIRegistryEntry, req APIDebuggerExecuteRequest) (string, map[string]any) {
	resolvedPath := entry.Path
	for key, value := range req.PathParams {
		resolvedPath = strings.ReplaceAll(resolvedPath, ":"+key, value)
	}

	return resolvedPath, map[string]any{
		"method":      entry.Method,
		"path":        entry.Path,
		"resolvedPath": resolvedPath,
		"pathParams":  req.PathParams,
		"queryParams": req.QueryParams,
		"headers":     sanitizeDebugHeaders(req.Headers),
		"body":        req.BodyText,
	}
}

// resolveOptionalTenantCode 负责返回当前上下文工作空间编码。
func resolveOptionalTenantCode(ctx context.Context, db *gorm.DB, redisClient *redis.Client) string {
	tenantCode, err := resolveCurrentTenantCode(ctx, db, redisClient)
	if err != nil {
		return ""
	}

	return tenantCode
}

// parseJSONBody 负责解析调试器传入的 JSON 文本。
func parseJSONBody(bodyText string) (map[string]any, error) {
	bodyText = strings.TrimSpace(bodyText)
	if bodyText == "" {
		return map[string]any{}, nil
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(bodyText), &payload); err != nil {
		return nil, fmt.Errorf("请求体 JSON 解析失败")
	}

	return payload, nil
}

// parseUint 负责从泛型值中解析无符号整数。
func parseUint(value any) (uint, error) {
	switch typed := value.(type) {
	case float64:
		return uint(typed), nil
	case int:
		return uint(typed), nil
	case string:
		return parseUintString(typed)
	default:
		return 0, fmt.Errorf("数值类型非法")
	}
}

// parseUintString 负责把字符串解析成无符号整数。
func parseUintString(raw string) (uint, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("参数为空")
	}

	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, err
	}

	return uint(value), nil
}

// parseUintStringOrZero 负责在可选参数场景下解析无符号整数。
func parseUintStringOrZero(raw string) uint {
	value, err := parseUintString(raw)
	if err != nil {
		return 0
	}

	return value
}

// parseIntOrDefault 负责解析整型参数并提供默认值。
func parseIntOrDefault(raw string, fallback int) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}

	return value
}

// asString 负责把泛型值安全转成字符串。
func asString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return ""
	}
}

// buildCurlCommand 负责生成可复制的 curl 命令。
func buildCurlCommand(baseURL string, entry *APIRegistryEntry, req APIDebuggerExecuteRequest) string {
	resolvedPath := entry.Path
	for key, value := range req.PathParams {
		resolvedPath = strings.ReplaceAll(resolvedPath, ":"+key, value)
	}

	builder := strings.Builder{}
	builder.WriteString("curl -X ")
	builder.WriteString(entry.Method)
	builder.WriteString(" '")
	builder.WriteString(strings.TrimRight(baseURL, "/"))
	builder.WriteString(resolvedPath)
	if len(req.QueryParams) > 0 {
		first := true
		for key, value := range req.QueryParams {
			if strings.TrimSpace(value) == "" {
				continue
			}
			if first {
				builder.WriteString("?")
				first = false
			} else {
				builder.WriteString("&")
			}
			builder.WriteString(key)
			builder.WriteString("=")
			builder.WriteString(value)
		}
	}
	builder.WriteString("'")
	if strings.TrimSpace(req.BodyText) != "" {
		builder.WriteString(" -H 'Content-Type: application/json'")
		builder.WriteString(" -d '")
		builder.WriteString(strings.ReplaceAll(req.BodyText, "'", "\\'"))
		builder.WriteString("'")
	}

	return builder.String()
}

// sanitizeDebugHeaders 负责对调试请求头做白名单收口。
func sanitizeDebugHeaders(headers map[string]string) map[string]string {
	result := make(map[string]string)
	for key, value := range headers {
		normalizedKey := strings.TrimSpace(key)
		if normalizedKey == "" {
			continue
		}
		if strings.EqualFold(normalizedKey, "Content-Type") || strings.HasPrefix(strings.ToLower(normalizedKey), "x-") {
			result[normalizedKey] = strings.TrimSpace(value)
		}
	}

	return result
}

// inferDebugStatusCode 负责把业务错误映射为调试器内的目标状态码。
func inferDebugStatusCode(err error) int {
	if err == nil {
		return httpStatusOK
	}
	if IsAccessError(err) {
		return 403
	}

	message := err.Error()
	switch {
	case strings.Contains(message, "不存在"), strings.Contains(message, "未找到"):
		return 404
	case strings.Contains(message, "缺少"), strings.Contains(message, "不能为空"), strings.Contains(message, "非法"), strings.Contains(message, "失败"):
		return 400
	default:
		return 500
	}
}

// setToSortedList 负责把集合转换成有序数组。
func setToSortedList(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}

const httpStatusOK = 200
