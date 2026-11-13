package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/messaging"
	"smart-home-system/se-system-backend/internal/model"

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

const (
	// APIBusinessCategoryDeviceControl 表示第17条中的设备控制类 RESTful API。
	APIBusinessCategoryDeviceControl = "设备控制"
	// APIBusinessCategoryDataQuery 表示第17条中的数据查询类 RESTful API。
	APIBusinessCategoryDataQuery = "数据查询"
	// APIBusinessCategoryUserManagement 表示第17条中的用户管理类 RESTful API。
	APIBusinessCategoryUserManagement = "用户管理"
	// APIBusinessCategorySceneManagement 表示第17条中的场景管理类 RESTful API。
	APIBusinessCategorySceneManagement = "场景管理"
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
	MQTTExecutionStatus string           `json:"mqtt_execution_status"`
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
	BusinessCategory  string           `json:"business_category"`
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
	ID                  string           `json:"id"`
	Group               string           `json:"group"`
	BusinessCategory    string           `json:"business_category"`
	Name                string           `json:"name"`
	Method              string           `json:"method"`
	Path                string           `json:"path"`
	AuthType            string           `json:"auth_type"`
	Status              string           `json:"status"`
	Description         string           `json:"description"`
	RequestExample      string           `json:"request_example"`
	ResponseExample     string           `json:"response_example"`
	Tags                []string         `json:"tags"`
	SourceType          string           `json:"source_type"`
	WorkspaceRequired   bool             `json:"workspace_required"`
	RequiresHardware    bool             `json:"requires_hardware"`
	RequiresBroker      bool             `json:"requires_broker"`
	ContractClauses     []string         `json:"contract_clauses"`
	RequestSchema       APIRequestSchema `json:"request_schema"`
	RequiredPermissions []string         `json:"required_permissions"`
	CanExecute          bool             `json:"can_execute"`
}

// APIRESTCatalog 描述 REST 接口文档页的数据结构。
type APIRESTCatalog struct {
	APIBaseURL         string            `json:"api_base_url"`
	AuthHeader         string            `json:"auth_header"`
	Groups             []string          `json:"groups"`
	BusinessCategories []string          `json:"business_categories"`
	Items              []APIEndpointItem `json:"items"`
}

// APIPlatformCatalogExportItem 描述接口清单导出中的单条平台能力。
type APIPlatformCatalogExportItem struct {
	ID                  string           `json:"id"`
	Name                string           `json:"name"`
	Group               string           `json:"group"`
	BusinessCategory    string           `json:"business_category"`
	Protocol            string           `json:"protocol"`
	Method              string           `json:"method"`
	Path                string           `json:"path"`
	AuthType            string           `json:"auth_type"`
	Description         string           `json:"description"`
	SourceType          string           `json:"source_type"`
	Status              string           `json:"status"`
	WorkspaceRequired   bool             `json:"workspace_required"`
	RequiresHardware    bool             `json:"requires_hardware"`
	RequiresBroker      bool             `json:"requires_broker"`
	Tags                []string         `json:"tags"`
	ContractClauses     []string         `json:"contract_clauses"`
	RequiredPermissions []string         `json:"required_permissions"`
	CanExecute          bool             `json:"can_execute"`
	RequestSchema       APIRequestSchema `json:"request_schema"`
	ResponseSchema      any              `json:"response_schema"`
	SampleRequest       string           `json:"sample_request"`
	SampleResponse      string           `json:"sample_response"`
}

// APIPlatformCatalogExport 描述可交付的统一接口清单文件。
type APIPlatformCatalogExport struct {
	Version      string                         `json:"version"`
	APIBaseURL   string                         `json:"api_base_url"`
	AuthHeader   string                         `json:"auth_header"`
	Total        int                            `json:"total"`
	Available    int                            `json:"available"`
	Planned      int                            `json:"planned"`
	Capabilities []APIPlatformCatalogExportItem `json:"capabilities"`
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
	Entry             APIRegistryEntry   `json:"entry"`
	ConnectionURL     string             `json:"connection_url"`
	Heartbeat         string             `json:"heartbeat"`
	AuthMode          string             `json:"auth_mode"`
	EventStructure    []string           `json:"event_structure"`
	Events            []APIRealtimeEvent `json:"events"`
	ConnectionExample string             `json:"connection_example"`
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
	BrokerURL          string         `json:"broker_url"`
	ClientPattern      string         `json:"client_pattern"`
	AuthMode           string         `json:"auth_mode"`
	ExecutionAvailable bool           `json:"execution_available"`
	ExecutionStatus    string         `json:"execution_status"`
	UsageSteps         []string       `json:"usage_steps"`
	Topics             []APIMQTTTopic `json:"topics"`
	SubscribeCode      string         `json:"subscribe_code"`
	PublishCode        string         `json:"publish_code"`
	StatusNote         string         `json:"status_note"`
}

// APIDocumentSection 描述完整 API 文档页中的一个章节块。
type APIDocumentSection struct {
	Key             string   `json:"key"`
	Title           string   `json:"title"`
	Summary         string   `json:"summary"`
	Bullets         []string `json:"bullets"`
	CodeExample     string   `json:"code_example"`
	ContentMarkdown string   `json:"content_markdown"`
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
	EntryID                string            `json:"entry_id"`
	Method                 string            `json:"method"`
	PathParams             map[string]string `json:"path_params"`
	QueryParams            map[string]string `json:"query_params"`
	Headers                map[string]string `json:"headers"`
	BodyText               string            `json:"body_text"`
	ConfirmDangerousAction bool              `json:"confirm_dangerous_action"`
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
	EntryID        string             `json:"entry_id"`
	NameZh         string             `json:"name_zh"`
	Action         string             `json:"action"`
	ConnectionURL  string             `json:"connection_url"`
	Heartbeat      string             `json:"heartbeat"`
	AuthMode       string             `json:"auth_mode"`
	EventStructure []string           `json:"event_structure"`
	Events         []APIRealtimeEvent `json:"events"`
	Message        string             `json:"message"`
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
	baasDatabase    *BaaSDatabaseService
	scenes          *SceneService
	mqtt            *messaging.MQTTClient
}

// SetMQTTClient 接入真实 MQTT Broker 客户端，未配置时页面保持不可执行状态。
func (s *APIPlatformService) SetMQTTClient(client *messaging.MQTTClient) {
	s.mqtt = client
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
	baasDatabaseService *BaaSDatabaseService,
	sceneService *SceneService,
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
		baasDatabase:    baasDatabaseService,
		scenes:          sceneService,
	}
}

// GetOverview 负责返回 API 开放平台总览页所需的统计信息。
func (s *APIPlatformService) GetOverview(ctx context.Context) APIPlatformOverview {
	restCatalog := s.ListRESTEndpoints(ctx)
	websocketDoc := s.GetWebSocketDocument(ctx)
	mqttDoc := s.GetMQTTDocument(ctx)
	documentation := s.buildDocumentation(mqttDoc)
	availableCount, plannedCount := countAPIPlatformCapabilityStatuses(restCatalog, websocketDoc, mqttDoc)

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
		MQTTExecutionStatus: mqttDoc.ExecutionStatus,
		AvailableCount:      availableCount,
		PlannedCount:        plannedCount,
		RecentDebugActions:  s.listRecentDebugActions(ctx),
	}
}

// countAPIPlatformCapabilityStatuses 负责按当前 REST、WebSocket 与 MQTT 运行文档统计能力状态。
func countAPIPlatformCapabilityStatuses(
	restCatalog APIRESTCatalog,
	websocketDoc APIWebSocketDocument,
	mqttDoc APIMQTTDocument,
) (int, int) {
	availableCount := 0
	plannedCount := 0
	countStatus := func(status string) {
		if status == APIPlatformStatusAvailable {
			availableCount++
			return
		}
		plannedCount++
	}

	for _, item := range restCatalog.Items {
		countStatus(item.Status)
	}
	for _, channel := range websocketDoc.Channels {
		countStatus(channel.Entry.Status)
	}
	for _, topic := range mqttDoc.Topics {
		countStatus(topic.Status)
	}
	return availableCount, plannedCount
}

// ListRESTEndpoints 负责输出 RESTful API 接口目录。
func (s *APIPlatformService) ListRESTEndpoints(ctx context.Context) APIRESTCatalog {
	items := make([]APIEndpointItem, 0)
	groupSet := make(map[string]struct{})
	defaultBaaSCollectionID := s.defaultBaaSCollectionID(ctx)
	grantedPermissions, permissionScoped, permissionErr := s.resolveDebuggerGrantedPermissions(ctx)
	for _, entry := range s.registry() {
		if entry.Protocol != APIPlatformProtocolREST {
			continue
		}

		groupSet[entry.Group] = struct{}{}
		requiredPermissions := debuggerEntryPermissionCodes(&entry)
		canExecute := entry.Status == APIPlatformStatusAvailable
		if permissionScoped {
			canExecute = canExecute && permissionErr == nil && hasAnyPermission(grantedPermissions, requiredPermissions)
		}
		item := APIEndpointItem{
			ID:                  entry.ID,
			Group:               entry.Group,
			BusinessCategory:    entry.BusinessCategory,
			Name:                entry.NameZh,
			Method:              entry.Method,
			Path:                entry.Path,
			AuthType:            entry.AuthType,
			Status:              entry.Status,
			Description:         entry.Description,
			RequestExample:      entry.SampleRequest,
			ResponseExample:     entry.SampleResponse,
			Tags:                entry.Tags,
			SourceType:          entry.SourceType,
			WorkspaceRequired:   entry.WorkspaceRequired,
			RequiresHardware:    entry.RequiresHardware,
			RequiresBroker:      entry.RequiresBroker,
			ContractClauses:     entry.ContractClauses,
			RequestSchema:       entry.RequestSchema,
			RequiredPermissions: requiredPermissions,
			CanExecute:          canExecute,
		}
		s.applyBaaSRecordDefaults(&item, defaultBaaSCollectionID)
		items = append(items, item)
	}

	groups := setToSortedList(groupSet)
	return APIRESTCatalog{
		APIBaseURL:         s.apiBaseURL(),
		AuthHeader:         "Authorization: Bearer <access_token>",
		Groups:             groups,
		BusinessCategories: apiBusinessCategories(),
		Items:              items,
	}
}

// ExportCatalogContent 负责从统一注册中心生成 JSON 或 CSV 接口清单，保证页面目录与交付文件同源。
func (s *APIPlatformService) ExportCatalogContent(ctx context.Context, format string) ([]byte, string, string, error) {
	exportData := s.buildCatalogExport(ctx)
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		content, err := json.MarshalIndent(exportData, "", "  ")
		if err != nil {
			return nil, "", "", fmt.Errorf("生成 API 接口清单 JSON 失败: %w", err)
		}
		return append(content, '\n'), "application/json; charset=utf-8", "api-platform-catalog.json", nil
	case "csv":
		content, err := buildAPIPlatformCatalogCSV(exportData.Capabilities)
		if err != nil {
			return nil, "", "", err
		}
		return content, "text/csv; charset=utf-8", "api-platform-catalog.csv", nil
	default:
		return nil, "", "", fmt.Errorf("接口清单导出格式仅支持 json 或 csv")
	}
}

// buildCatalogExport 负责合并 REST 权限、WebSocket 通道和 MQTT 当前执行状态。
func (s *APIPlatformService) buildCatalogExport(ctx context.Context) APIPlatformCatalogExport {
	restCatalog := s.ListRESTEndpoints(ctx)
	restItems := make(map[string]APIEndpointItem, len(restCatalog.Items))
	for _, item := range restCatalog.Items {
		restItems[item.ID] = item
	}

	mqttDocument := s.GetMQTTDocument(ctx)
	mqttTopics := make(map[string]APIMQTTTopic, len(mqttDocument.Topics))
	for _, topic := range mqttDocument.Topics {
		mqttTopics[topic.ID] = topic
	}

	registry := s.registry()
	capabilities := make([]APIPlatformCatalogExportItem, 0, len(registry))
	availableCount := 0
	for _, entry := range registry {
		item := APIPlatformCatalogExportItem{
			ID:                  entry.ID,
			Name:                entry.NameZh,
			Group:               entry.Group,
			BusinessCategory:    entry.BusinessCategory,
			Protocol:            entry.Protocol,
			Method:              entry.Method,
			Path:                apiRegistryEntryLocation(entry),
			AuthType:            entry.AuthType,
			Description:         entry.Description,
			SourceType:          entry.SourceType,
			Status:              entry.Status,
			WorkspaceRequired:   entry.WorkspaceRequired,
			RequiresHardware:    entry.RequiresHardware,
			RequiresBroker:      entry.RequiresBroker,
			Tags:                entry.Tags,
			ContractClauses:     entry.ContractClauses,
			RequiredPermissions: debuggerEntryPermissionCodes(&entry),
			CanExecute:          entry.Status == APIPlatformStatusAvailable,
			RequestSchema:       entry.RequestSchema,
			ResponseSchema:      entry.ResponseSchema,
			SampleRequest:       entry.SampleRequest,
			SampleResponse:      entry.SampleResponse,
		}

		// REST 项复用目录层已经计算完成的当前账号权限与动态示例参数。
		if restItem, ok := restItems[entry.ID]; ok {
			item.Status = restItem.Status
			item.RequiredPermissions = restItem.RequiredPermissions
			item.CanExecute = restItem.CanExecute
			item.RequestSchema = restItem.RequestSchema
			item.SampleRequest = restItem.RequestExample
			item.SampleResponse = restItem.ResponseExample
		}
		// MQTT 项以当前 Broker 探测结果为准，避免导出文件继续标记为静态预留状态。
		if topic, ok := mqttTopics[entry.ID]; ok {
			item.Status = topic.Status
			item.CanExecute = mqttDocument.ExecutionAvailable && topic.Status == APIPlatformStatusAvailable
		}

		if item.Status == APIPlatformStatusAvailable {
			availableCount++
		}
		capabilities = append(capabilities, item)
	}

	return APIPlatformCatalogExport{
		Version:      "v1",
		APIBaseURL:   restCatalog.APIBaseURL,
		AuthHeader:   restCatalog.AuthHeader,
		Total:        len(capabilities),
		Available:    availableCount,
		Planned:      len(capabilities) - availableCount,
		Capabilities: capabilities,
	}
}

// apiRegistryEntryLocation 负责按协议返回 REST 路径、WebSocket 通道或 MQTT Topic。
func apiRegistryEntryLocation(entry APIRegistryEntry) string {
	for _, value := range []string{entry.Path, entry.Channel, entry.Topic} {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// buildAPIPlatformCatalogCSV 负责生成适合表格软件查看的 UTF-8 接口清单。
func buildAPIPlatformCatalogCSV(items []APIPlatformCatalogExportItem) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString("\xEF\xBB\xBF")
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{
		"能力编码", "接口名称", "模块分组", "业务分类", "协议", "方法", "路径或Topic", "鉴权方式", "能力状态",
		"当前可执行", "工作空间必需", "依赖硬件", "依赖Broker", "所需权限", "合同条款", "标签", "说明", "参数结构", "返回结构",
	}); err != nil {
		return nil, fmt.Errorf("写入 API 接口清单 CSV 表头失败: %w", err)
	}

	for _, item := range items {
		requestSchema, err := json.Marshal(item.RequestSchema)
		if err != nil {
			return nil, fmt.Errorf("序列化接口 %s 参数结构失败: %w", item.ID, err)
		}
		responseSchema, err := json.Marshal(item.ResponseSchema)
		if err != nil {
			return nil, fmt.Errorf("序列化接口 %s 返回结构失败: %w", item.ID, err)
		}
		if err := writer.Write([]string{
			item.ID,
			item.Name,
			item.Group,
			item.BusinessCategory,
			item.Protocol,
			item.Method,
			item.Path,
			item.AuthType,
			item.Status,
			strconv.FormatBool(item.CanExecute),
			strconv.FormatBool(item.WorkspaceRequired),
			strconv.FormatBool(item.RequiresHardware),
			strconv.FormatBool(item.RequiresBroker),
			strings.Join(item.RequiredPermissions, "、"),
			strings.Join(item.ContractClauses, "、"),
			strings.Join(item.Tags, "、"),
			item.Description,
			string(requestSchema),
			string(responseSchema),
		}); err != nil {
			return nil, fmt.Errorf("写入接口 %s 的 CSV 清单失败: %w", item.ID, err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("生成 API 接口清单 CSV 失败: %w", err)
	}
	return buffer.Bytes(), nil
}

// GetWebSocketDocument 负责返回 WebSocket 接口文档页所需内容。
func (s *APIPlatformService) GetWebSocketDocument(_ context.Context) APIWebSocketDocument {
	channels := make([]APIWebSocketChannel, 0)
	events := make([]APIRealtimeEvent, 0)
	for _, entry := range s.registry() {
		if entry.Protocol != APIPlatformProtocolWebSocket {
			continue
		}

		channelEvents := webSocketBidirectionalEvents(entry)
		channels = append(channels, APIWebSocketChannel{
			Entry:             entry,
			ConnectionURL:     s.webSocketURL(),
			Heartbeat:         "当前服务端保持 3 秒级状态广播与连接保活，客户端可发送 ping、订阅和主动快照请求。",
			AuthMode:          "继承当前登录态与工作空间上下文",
			EventStructure:    []string{"type", "request_id", "timestamp", "data / summary / message", "source"},
			Events:            channelEvents,
			ConnectionExample: webSocketBidirectionalExample(s.webSocketURL()),
		})
		events = append(events, channelEvents...)
	}

	return APIWebSocketDocument{
		ConnectionURL:  s.webSocketURL(),
		Protocol:       "JSON 文本消息 + 双向消息通信 + 设备状态快照推送",
		Heartbeat:      "当前服务端按 3 秒级广播，并支持客户端 ping、订阅确认和主动请求快照。",
		AuthMode:       "当前阶段以平台登录态和工作空间为准",
		UsageSteps:     []string{"先选择通道并创建监听会话。", "创建成功后建立浏览器 WebSocket 连接。", "收到快照后按事件结构解析 JSON，并结合工作空间展示结果。", "发送 subscribe_device_status、client_ping 或 request_snapshot，查看 ACK、pong 或即时快照响应。", "断线或空事件时保留状态提示并支持重连。"},
		Events:         events,
		ConnectionCode: webSocketBidirectionalExample(s.webSocketURL()),
		Channels:       channels,
	}
}

// webSocketBidirectionalEvents 负责返回第18条双向通信验收所需的上下行事件说明。
func webSocketBidirectionalEvents(entry APIRegistryEntry) []APIRealtimeEvent {
	return []APIRealtimeEvent{
		{
			Name:           "device_status_snapshot",
			Direction:      "服务端 → 客户端",
			Description:    "返回当前工作空间设备状态快照、最近上报时间、告警信息与信号强度。",
			PayloadExample: entry.SampleResponse,
		},
		{
			Name:           "subscribe_device_status",
			Direction:      "客户端 → 服务端",
			Description:    "客户端声明订阅设备状态推送，服务端返回 subscription_ack。",
			PayloadExample: "{\n  \"type\": \"subscribe_device_status\",\n  \"request_id\": \"sub-001\"\n}",
		},
		{
			Name:           "client_ping",
			Direction:      "客户端 → 服务端",
			Description:    "客户端主动探测双向链路，服务端返回 server_pong。",
			PayloadExample: "{\n  \"type\": \"client_ping\",\n  \"request_id\": \"ping-001\"\n}",
		},
		{
			Name:           "request_snapshot",
			Direction:      "客户端 → 服务端",
			Description:    "客户端主动请求当前工作空间最新设备快照，服务端立即返回 device_status_snapshot。",
			PayloadExample: "{\n  \"type\": \"request_snapshot\",\n  \"request_id\": \"snapshot-001\"\n}",
		},
		{
			Name:           "client_message_error",
			Direction:      "服务端 → 客户端",
			Description:    "客户端消息 JSON 非法或类型未知时返回中文错误事件，连接保持可用。",
			PayloadExample: "{\n  \"type\": \"client_message_error\",\n  \"message\": \"未知的客户端消息类型\"\n}",
		},
	}
}

// webSocketBidirectionalExample 负责输出带 socket.send 的双向连接示例。
func webSocketBidirectionalExample(connectionURL string) string {
	return fmt.Sprintf(`// 双向 WebSocket 连接示例：服务端推送设备状态，客户端也可发送订阅、Ping 和主动快照请求。
const socket = new WebSocket('%s?token=<access_token>')

socket.onopen = () => {
  socket.send(JSON.stringify({ type: 'subscribe_device_status', request_id: 'sub-001' }))
  socket.send(JSON.stringify({ type: 'client_ping', request_id: 'ping-001' }))
  socket.send(JSON.stringify({ type: 'request_snapshot', request_id: 'snapshot-001' }))
}

socket.onmessage = (event) => {
  const message = JSON.parse(event.data)
  console.log('双向 WebSocket 消息：', message.type, message)
}`, connectionURL)
}

// GetMQTTDocument 负责返回 MQTT 订阅发布文档页所需内容。
func (s *APIPlatformService) GetMQTTDocument(ctx context.Context) APIMQTTDocument {
	topics := make([]APIMQTTTopic, 0)
	executionAvailable := false
	executionStatus := "未配置真实 Broker"
	statusNote := "当前仅提供 MQTT Topic、参数和报文文档，真实 Broker 尚未配置，因此连接、发布和订阅执行入口不可用。"
	brokerURL := ""
	if s.mqtt != nil {
		brokerURL = s.mqtt.BrokerURL()
		if err := s.mqtt.Ping(ctx); err != nil {
			executionStatus = "Broker 连接异常"
			statusNote = err.Error()
		} else {
			executionAvailable = true
			executionStatus = "Broker 已连接"
			statusNote = "EMQX / MQTT Broker 已连接，可执行连接测试、真实发布和限时订阅；硬件是否响应以订阅消息和设备回执为准。"
		}
	}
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
			Status:            map[bool]string{true: APIPlatformStatusAvailable, false: entry.Status}[executionAvailable],
			SourceType:        entry.SourceType,
			RequiresBroker:    entry.RequiresBroker,
			RequiresHardware:  entry.RequiresHardware,
			WorkspaceRequired: entry.WorkspaceRequired,
			ContractClauses:   entry.ContractClauses,
			RequestSchema:     entry.RequestSchema,
		})
	}

	return APIMQTTDocument{
		BrokerURL:          brokerURL,
		ClientPattern:      "smart-home-{tenantCode}-{clientId}",
		AuthMode:           map[bool]string{true: "后端 Broker 凭据代理", false: "等待 EMQX / MQTT Broker 接入配置"}[executionAvailable],
		ExecutionAvailable: executionAvailable,
		ExecutionStatus:    executionStatus,
		UsageSteps:         []string{"在 Topic 目录中选择需要接入的发布或订阅通道。", "核对 Topic 参数、QoS 和 JSON 报文结构。", "连接测试用于验证 Broker，发布和订阅使用当前工作空间的 Topic。", "真实硬件联调需继续核对状态上报、指令下发、回执和断线恢复。"},
		Topics:             topics,
		SubscribeCode:      "mosquitto_sub -h <broker_host> -p <broker_port> -u <username> -P <password> -q 1 -t 'smart-home/<tenant_code>/device/+/status'",
		PublishCode:        "mosquitto_pub -h <broker_host> -p <broker_port> -u <username> -P <password> -q 1 -t 'smart-home/<tenant_code>/device/<device_id>/control' -m '<json_payload>'",
		StatusNote:         statusNote,
	}
}

// GetDocumentation 负责探测当前 MQTT 运行状态并返回完整 API 文档页内容。
func (s *APIPlatformService) GetDocumentation(ctx context.Context) APIPlatformDocumentation {
	return s.buildDocumentation(s.GetMQTTDocument(ctx))
}

// buildDocumentation 负责复用既有 MQTT 探测结果构建文档，并同步正文提示与注册中心状态。
func (s *APIPlatformService) buildDocumentation(mqttDocument APIMQTTDocument) APIPlatformDocumentation {
	registry := s.registry()
	mqttTopicStatuses := make(map[string]string, len(mqttDocument.Topics))
	for _, topic := range mqttDocument.Topics {
		mqttTopicStatuses[topic.ID] = topic.Status
	}
	for index := range registry {
		if registry[index].Protocol != APIPlatformProtocolMQTT {
			continue
		}
		if status, ok := mqttTopicStatuses[registry[index].ID]; ok {
			registry[index].Status = status
		}
	}
	mqttGuidance := "MQTT Broker 当前尚未配置，连接、发布和订阅入口不可用；请先完成 Broker 配置后再联调。"
	if mqttDocument.ExecutionAvailable {
		mqttGuidance = "MQTT Broker 当前已连接，可在 MQTT 接口文档中执行连接测试；发布与订阅会真实访问 Broker，操作前需核对当前工作空间和 Topic。"
	} else if mqttDocument.ExecutionStatus == "Broker 连接异常" {
		mqttGuidance = "MQTT Broker 当前连接异常，连接、发布和订阅入口不可用；请先恢复 Broker 后再联调。"
	}
	documentation := APIPlatformDocumentation{
		APIBaseURL: s.apiBaseURL(),
		AuthHeader: "Authorization: Bearer <access_token>",
		Sections: []APIDocumentSection{
			{
				Key:     "quick-start",
				Title:   "快速开始",
				Summary: "通过目录页、调试器和监听台完成平台内部联调。",
				Bullets: []string{"先登录平台并确认当前工作空间。", "从 REST 目录选择接口，一键跳到调试器。", "需要实时监听时切换到 WebSocket 监听台。", "需要 MQTT 接入时查看 Topic 文档与 Broker 配置要求。"},
				CodeExample: "curl -H 'Authorization: Bearer <token>' " +
					"{{API_BASE_URL}}/users?page=1&pageSize=10",
				ContentMarkdown: fmt.Sprintf(`## 接入前提

API 文档页统一汇总 REST、WebSocket、MQTT、错误码、注册中心和在线调试入口。页面中的接口目录来自后端注册中心，和 REST 文档页、在线调试工具共用同一份元数据。

| 步骤 | 操作 | 结果 |
| --- | --- | --- |
| 1 | 使用平台账号登录 | 请求自动携带 Bearer Token |
| 2 | 确认右上角当前工作空间 | 后续查询、控制、发布和调试均继承该工作空间 |
| 3 | 在文档目录搜索 REST / WebSocket / MQTT | 右侧正文与下方注册中心同步过滤 |
| 4 | 打开接口详情或进入在线调试工具 | 能查看参数、返回结构、错误码和调用示例 |

> 文档页本身不伪造执行结果；真实请求结果以在线调试工具、REST 页面或 WebSocket 监听台返回为准。%s

~~~shell
curl -H 'Authorization: Bearer <access_token>' \
  {{API_BASE_URL}}/users?page=1&pageSize=10
~~~`, mqttGuidance),
			},
			{
				Key:         "auth-and-workspace",
				Title:       "鉴权与工作空间",
				Summary:     "当前 API 平台以平台内部联调为主，所有调试请求默认继承登录态和工作空间。",
				Bullets:     []string{"REST 调试自动继承 Bearer Token。", "工作空间由当前会话解析，禁止跨租户访问。", "文档页会标记接口是否要求工作空间。", "无权限、未登录、跨租户访问均返回中文错误。"},
				CodeExample: "{\n  \"Authorization\": \"Bearer <access_token>\"\n}",
				ContentMarkdown: `## 认证模型

平台 REST API 使用登录态签发的 Bearer Token。前端请求由统一请求封装追加 Authorization，调试器执行内部接口时同样继承当前登录态，避免出现“文档能看、接口不可追溯”的割裂。

| Header | 是否必需 | 说明 |
| --- | --- | --- |
| Authorization | 是 | 格式为 Bearer <access_token> |
| Content-Type | 写操作必需 | JSON 请求体使用 application/json |

## 工作空间边界

涉及租户、角色、设备访问范围和应用归属的数据都必须按当前登录会话的工作空间隔离。需要切换时先查询工作空间列表，再调用工作空间切换接口；跨工作空间读取或写入时，服务端返回中文错误。

~~~json
{
  "Authorization": "Bearer <access_token>",
  "Content-Type": "application/json"
}
~~~`,
			},
			{
				Key:         "rest-api",
				Title:       "REST 接口规范",
				Summary:     "REST 接口覆盖设备、用户、项目、发布、数据查询和 BaaS CRUD 等平台侧闭环能力。",
				Bullets:     []string{"接口路径统一挂载在 /api/v1。", "列表接口使用 page 和 pageSize 分页。", "写操作必须落库或调用真实服务。", "接口详情抽屉展示参数定义、返回格式和调用示例。"},
				CodeExample: "GET /api/v1/devices?page=1&pageSize=10",
				ContentMarkdown: `## 路径与方法

REST 接口统一使用 /api/v1 前缀，资源查询使用 GET，新增使用 POST，编辑使用 PUT 或 PATCH，删除使用 DELETE。注册中心中的 REST 条目会展示方法、路径、分组、业务分类、鉴权方式、工作空间要求和合同条款。

| 类型 | 请求约定 | 返回约定 |
| --- | --- | --- |
| 列表查询 | page / pageSize / 业务筛选字段 | 返回分页对象或列表数据 |
| 详情查询 | 路径参数携带资源编号 | 返回单个资源对象 |
| 写操作 | JSON 请求体 | 返回写入后的资源、执行结果或下载信息 |
| 删除操作 | 路径参数携带资源编号 | 返回删除成功信息或业务错误 |

## 返回格式

平台侧接口保持统一响应壳，业务数据放在 data 字段中。错误返回使用中文 message，便于调用方直接判断失败原因。

~~~json
{
  "message": "查询设备列表成功",
  "data": {
    "items": [],
    "total": 0,
    "page": 1,
    "page_size": 10
  }
}
~~~`,
			},
			{
				Key:         "websocket",
				Title:       "WebSocket 双向通信",
				Summary:     "WebSocket 文档覆盖设备状态下行推送、客户端订阅、Ping 和主动快照请求。",
				Bullets:     []string{"连接地址由后端基于部署配置生成。", "支持 subscribe_device_status、client_ping、request_snapshot 上行消息。", "服务端返回 ACK、pong、状态快照或中文错误事件。", "云端地址使用公网 ws/wss，避免暴露服务器内部地址。"},
				CodeExample: "new WebSocket('{{WEBSOCKET_URL}}?token=<access_token>')",
				ContentMarkdown: `## 通道说明

WebSocket 通道支持设备状态快照下行推送，也支持客户端发送订阅、Ping 和主动快照请求，形成双向消息闭环。

| 消息类型 | 方向 | 说明 |
| --- | --- | --- |
| device_status_snapshot | 服务端到客户端 | 推送当前工作空间设备状态快照 |
| subscribe_device_status | 客户端到服务端 | 订阅设备状态，服务端返回 subscription_ack |
| client_ping | 客户端到服务端 | 探测连接，服务端返回 server_pong |
| request_snapshot | 客户端到服务端 | 主动请求即时快照 |
| client_message_error | 服务端到客户端 | JSON 非法或类型未知时返回中文错误 |

~~~javascript
const socket = new WebSocket('{{WEBSOCKET_URL}}?token=<access_token>')

socket.onopen = () => {
  socket.send(JSON.stringify({ type: 'subscribe_device_status', request_id: 'sub-001' }))
  socket.send(JSON.stringify({ type: 'request_snapshot', request_id: 'snapshot-001' }))
}

socket.onmessage = (event) => {
  const message = JSON.parse(event.data)
  console.log(message.type, message)
}
~~~`,
			},
			{
				Key:         "mqtt",
				Title:       "MQTT 接口文档",
				Summary:     "MQTT 文档页提供 Topic 目录、QoS、报文结构和接入命令，执行状态以实时 Broker 探测结果为准。",
				Bullets:     []string{"Topic 目录标明发布或订阅方向。", "Broker 状态由后端实时探测。", "连接测试、发布和订阅只在 Broker 可用时开放。", "真实硬件仍需按状态上报、指令下发、回执和断线恢复逐台联调。"},
				CodeExample: "mosquitto_sub -h <broker_host> -p <broker_port> -q 1 -t 'smart-home/<tenant_code>/device/+/status'",
				ContentMarkdown: fmt.Sprintf(`## 当前接入状态

当前 Broker 状态：**%s**。%s

| 标记 | 含义 | 状态说明 |
| --- | --- | --- |
| 需Broker | 依赖真实 EMQX / MQTT Broker | 以当前探测结果决定执行入口 |
| 需硬件 | 依赖真实设备上报或回执 | 接入设备后逐台确认 |
| Broker可执行 | 平台可连接、发布或限时订阅 | 不等于现场硬件已经响应 |

~~~shell
mosquitto_pub -h <broker_host> -p <broker_port> -q 1 \
  -t 'smart-home/<tenant_code>/device/<device_id>/control' \
  -m '{"tenantCode":"<tenant_code>","deviceId":"<device_id>","command":"turn_on"}'
~~~`, mqttDocument.ExecutionStatus, mqttDocument.StatusNote),
			},
			{
				Key:         "debugger",
				Title:       "在线调试与审计",
				Summary:     "调试器支持目录选接口、参数编辑、示例恢复、响应查看、复制 curl。",
				Bullets:     []string{"当前阶段仅允许调试注册中心中的内部接口。", "至少覆盖 users、devices、projects、versions、releases、data/query、baas/records。", "响应区展示状态码、响应头、响应体和耗时。", "所有调试动作写入审计日志。"},
				CodeExample: "POST /api/v1/api-platform/debugger/execute",
				ContentMarkdown: `## 调试流程

在线调试工具只执行注册中心已登记的内部 REST 接口，避免用户输入任意 URL 造成越权或不可审计请求。写操作执行前需要核对目标对象并二次确认。

| 区域 | 能力 | 结果 |
| --- | --- | --- |
| 接口目录 | 按模块、业务分类、关键字筛选 | 能定位 REST 注册项 |
| 参数配置 | 路径、查询、Header、请求体编辑 | 能恢复示例并构建请求快照 |
| 执行结果 | 状态码、响应头、响应体、耗时 | 能判断成功或失败 |
| 收藏历史 | 复用常用调试项 | 能追溯最近操作 |

~~~json
{
  "entry_id": "users-list",
  "method": "GET",
  "query_params": {
    "page": "1",
    "pageSize": "10"
  }
}
~~~`,
			},
			{
				Key:         "error-codes",
				Title:       "错误码与排障",
				Summary:     "错误码用于解释调试失败、权限失败、资源不存在和平台内部异常。",
				Bullets:     []string{"401 表示未登录或令牌失效。", "403 表示权限不足或跨工作空间访问。", "404 表示资源、通道或 Topic 不存在。", "500 表示平台内部执行异常，需要查看审计和后端日志。"},
				CodeExample: "{\n  \"message\": \"无权限或跨工作空间访问\",\n  \"error\": \"当前用户无权访问目标资源\"\n}",
				ContentMarkdown: `## 通用错误结构

接口失败时返回中文 message，部分接口会补充 error 或业务字段。前端页面必须展示失败原因，不能只改变本地状态或静默失败。

| 状态码 | 常见原因 | 建议动作 |
| --- | --- | --- |
| 400 | 参数非法、请求体 JSON 错误、调试配置不匹配 | 检查路径参数、查询参数和请求体 |
| 401 | 未登录、令牌过期 | 重新登录后重试 |
| 403 | 角色权限不足、跨工作空间访问 | 确认当前用户角色和工作空间 |
| 404 | 资源、通道或 Topic 不存在 | 核对资源编号和注册中心条目 |
| 500 | 服务内部异常 | 查看审计日志和后端日志 |

~~~json
{
  "message": "无权限或跨工作空间访问",
  "error": "当前用户无权访问目标资源"
}
~~~`,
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

	// 文档示例统一替换为当前部署的公开入口，避免向浏览器用户暴露后端监听端口。
	for index := range documentation.Sections {
		documentation.Sections[index].CodeExample = strings.ReplaceAll(
			documentation.Sections[index].CodeExample,
			"{{API_BASE_URL}}",
			s.apiBaseURL(),
		)
		documentation.Sections[index].ContentMarkdown = strings.ReplaceAll(
			documentation.Sections[index].ContentMarkdown,
			"{{API_BASE_URL}}",
			s.apiBaseURL(),
		)
		documentation.Sections[index].CodeExample = strings.ReplaceAll(
			documentation.Sections[index].CodeExample,
			"{{WEBSOCKET_URL}}",
			s.webSocketURL(),
		)
		documentation.Sections[index].ContentMarkdown = strings.ReplaceAll(
			documentation.Sections[index].ContentMarkdown,
			"{{WEBSOCKET_URL}}",
			s.webSocketURL(),
		)
	}

	return documentation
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
	if err := s.authorizeDebuggerEntry(ctx, entry); err != nil {
		return nil, err
	}

	if normalizedMethod := strings.ToUpper(strings.TrimSpace(req.Method)); normalizedMethod != "" && normalizedMethod != entry.Method {
		return nil, fmt.Errorf("请求方法与接口定义不匹配")
	}
	// 调试器中的非 GET 请求会真实写库或调用设备，必须由调用方显式确认，避免绕过页面后误操作。
	if entry.Method != "GET" && !req.ConfirmDangerousAction {
		return nil, fmt.Errorf("当前调试请求会产生真实写操作，请确认目标对象和参数后再执行")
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
			Page:        parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:    parseIntOrDefault(req.QueryParams["pageSize"], 10),
			Keyword:     strings.TrimSpace(req.QueryParams["keyword"]),
			Status:      strings.TrimSpace(req.QueryParams["status"]),
			Category:    strings.TrimSpace(req.QueryParams["category"]),
			TenantCode:  strings.TrimSpace(req.QueryParams["tenantCode"]),
			SourceScope: strings.TrimSpace(req.QueryParams["sourceScope"]),
			GatewayCode: strings.TrimSpace(req.QueryParams["gatewayCode"]),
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
	case "baas-records-list":
		// 第12条验收要求 CRUD API 可现场联调，这里直接复用云端数据库服务执行真实查询。
		result, execErr := s.baasDatabase.ListRecords(ctx, BaaSRecordListQuery{
			CollectionID: parseUintStringOrZero(req.QueryParams["collectionId"]),
			Page:         parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:     parseIntOrDefault(req.QueryParams["pageSize"], 10),
			Keyword:      strings.TrimSpace(req.QueryParams["keyword"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询云端数据库记录成功", result)
	case "baas-records-create":
		bodyMap, parseErr := parseJSONBody(req.BodyText)
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		collectionID, parseErr := parseUint(bodyMap["collection_id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的集合 ID"}
			break
		}
		result, execErr := s.baasDatabase.CreateRecord(ctx, BaaSRecordInput{
			CollectionID: collectionID,
			RecordKey:    asString(bodyMap["record_key"]),
			Title:        asString(bodyMap["title"]),
			Payload:      []byte(asString(bodyMap["payload_json"])),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "创建云端数据库记录成功", result)
	case "baas-records-update":
		recordID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的记录 ID"}
			break
		}
		bodyMap, parseErr := parseJSONBody(req.BodyText)
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		collectionID, parseErr := parseUint(bodyMap["collection_id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的集合 ID"}
			break
		}
		result, execErr := s.baasDatabase.UpdateRecord(ctx, recordID, BaaSRecordInput{
			CollectionID: collectionID,
			RecordKey:    asString(bodyMap["record_key"]),
			Title:        asString(bodyMap["title"]),
			Payload:      []byte(asString(bodyMap["payload_json"])),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "保存云端数据库记录成功", result)
	case "baas-records-delete":
		recordID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的记录 ID"}
			break
		}
		collectionID, parseErr := parseUintString(req.QueryParams["collectionId"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "删除记录时必须提供合法的 collectionId"}
			break
		}
		execErr := s.baasDatabase.DeleteRecord(ctx, recordID, collectionID)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "删除云端数据库记录成功", map[string]any{
			"id":            recordID,
			"collection_id": collectionID,
		})
	case "scenes-list":
		result, execErr := s.scenes.ListScenes(ctx, SceneListQuery{
			Page:        parseIntOrDefault(req.QueryParams["page"], 1),
			PageSize:    parseIntOrDefault(req.QueryParams["pageSize"], 10),
			Keyword:     strings.TrimSpace(req.QueryParams["keyword"]),
			Status:      strings.TrimSpace(req.QueryParams["status"]),
			TriggerType: strings.TrimSpace(req.QueryParams["triggerType"]),
			TenantCode:  strings.TrimSpace(req.QueryParams["tenantCode"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询场景列表成功", result)
	case "scenes-executions":
		sceneID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的场景 ID"}
			break
		}
		result, execErr := s.scenes.ListSceneExecutions(
			ctx,
			sceneID,
			parseIntOrDefault(req.QueryParams["page"], 1),
			parseIntOrDefault(req.QueryParams["pageSize"], 10),
		)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "查询场景执行记录成功", result)
	case "scenes-create":
		bodyMap, parseErr := parseJSONBody(req.BodyText)
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		actions, parseErr := parseSceneActions(bodyMap["actions"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		result, execErr := s.scenes.CreateScene(ctx, SceneInput{
			Name:           asString(bodyMap["name"]),
			SceneCode:      asString(bodyMap["scene_code"]),
			Status:         asString(bodyMap["status"]),
			TriggerType:    asString(bodyMap["trigger_type"]),
			TriggerSummary: asString(bodyMap["trigger_summary"]),
			ActionSummary:  asString(bodyMap["action_summary"]),
			DeviceScope:    asString(bodyMap["device_scope"]),
			Actions:        actions,
			CreatedBy:      asString(bodyMap["created_by"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "创建场景成功", result)
	case "scenes-update":
		sceneID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的场景 ID"}
			break
		}
		bodyMap, parseErr := parseJSONBody(req.BodyText)
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		actions, parseErr := parseSceneActions(bodyMap["actions"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		result, execErr := s.scenes.UpdateScene(ctx, sceneID, SceneInput{
			Name:           asString(bodyMap["name"]),
			SceneCode:      asString(bodyMap["scene_code"]),
			Status:         asString(bodyMap["status"]),
			TriggerType:    asString(bodyMap["trigger_type"]),
			TriggerSummary: asString(bodyMap["trigger_summary"]),
			ActionSummary:  asString(bodyMap["action_summary"]),
			DeviceScope:    asString(bodyMap["device_scope"]),
			Actions:        actions,
			CreatedBy:      asString(bodyMap["created_by"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "更新场景成功", result)
	case "scenes-delete":
		sceneID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的场景 ID"}
			break
		}
		execErr := s.scenes.DeleteScene(ctx, sceneID)
		statusCode, responseBody = s.wrapDebugResponse(execErr, "删除场景成功", map[string]any{
			"id": sceneID,
		})
	case "scenes-execute":
		sceneID, parseErr := parseUintString(req.PathParams["id"])
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": "缺少合法的场景 ID"}
			break
		}
		bodyMap, parseErr := parseJSONBody(req.BodyText)
		if parseErr != nil {
			statusCode, responseBody = 400, map[string]any{"message": parseErr.Error()}
			break
		}
		result, execErr := s.scenes.ExecuteScene(ctx, sceneID, SceneExecuteInput{
			TriggerSource: asString(bodyMap["trigger_source"]),
			ExecutedBy:    asString(bodyMap["executed_by"]),
		})
		statusCode, responseBody = s.wrapDebugResponse(execErr, "执行场景成功", result)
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

// authorizeDebuggerEntry 负责对调试器内部目标接口做二次权限校验，避免统一入口扩大调用权限。
func (s *APIPlatformService) authorizeDebuggerEntry(ctx context.Context, entry *APIRegistryEntry) error {
	grantedPermissions, permissionScoped, err := s.resolveDebuggerGrantedPermissions(ctx)
	if err != nil {
		return err
	}
	if !permissionScoped {
		// 服务层单元测试和受控后台调用没有登录 Claims，HTTP 入口始终由认证中间件提供 Claims。
		return nil
	}
	if hasAnyPermission(grantedPermissions, debuggerEntryPermissionCodes(entry)) {
		return nil
	}

	return newAccessError("当前角色无权执行所选调试接口")
}

// resolveDebuggerGrantedPermissions 负责一次性解析当前调试会话的动态角色权限。
func (s *APIPlatformService) resolveDebuggerGrantedPermissions(ctx context.Context) ([]string, bool, error) {
	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok || claims.UserID == 0 {
		return nil, false, nil
	}
	if s.db == nil {
		return nil, true, fmt.Errorf("API 调试权限数据源不可用")
	}

	var user model.User
	if err := s.db.WithContext(ctx).Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, true, newAccessError("当前登录用户不存在")
		}
		return nil, true, fmt.Errorf("查询 API 调试用户失败: %w", err)
	}
	if user.Status != "active" {
		return nil, true, newAccessError("当前登录用户已停用")
	}

	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, true, err
	}
	var role model.Role
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND code = ?", tenantCode, user.RoleCode).
		First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, true, newAccessError("当前工作空间未配置登录用户角色")
		}
		return nil, true, fmt.Errorf("查询 API 调试角色失败: %w", err)
	}

	return splitPermissionCodes(role.PermissionCodes), true, nil
}

// hasAnyPermission 判断当前权限集合是否包含目标接口要求的任一权限。
func hasAnyPermission(grantedPermissions []string, requiredPermissions []string) bool {
	for _, grantedPermission := range grantedPermissions {
		for _, requiredPermission := range requiredPermissions {
			if grantedPermission == requiredPermission {
				return true
			}
		}
	}
	return false
}

// debuggerEntryPermissionCodes 负责声明每个真实调试执行器要求的业务权限。
func debuggerEntryPermissionCodes(entry *APIRegistryEntry) []string {
	switch entry.ID {
	case "users-list", "users-update-status":
		return []string{"user.manage"}
	case "devices-list", "devices-detail", "device-models-list", "device-gateway-overview":
		return []string{"device.manage", "device.view"}
	case "devices-control":
		return []string{"device.manage"}
	case "projects-list", "project-versions":
		return []string{"project.manage"}
	case "releases-list":
		return []string{"release.manage"}
	case "data-query", "baas-records-list":
		return []string{"baas.manage", "developer.resource.view"}
	case "baas-records-create", "baas-records-update", "baas-records-delete":
		return []string{"baas.manage"}
	case "scenes-list", "scenes-executions", "scenes-create", "scenes-update", "scenes-delete", "scenes-execute":
		return []string{"scene.manage"}
	case "roles-list":
		return []string{"role.manage", "tenant.view"}
	case "tenants-list":
		return []string{"tenant.manage", "tenant.view"}
	default:
		return []string{"developer.resource.view"}
	}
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
		Heartbeat:      "当前服务端按 3 秒级广播设备状态快照，并支持客户端主动发送双向消息。",
		AuthMode:       "当前阶段直接监听平台内部通道",
		EventStructure: []string{"type", "request_id", "timestamp", "data / summary / message", "source"},
		Events:         webSocketBidirectionalEvents(*entry),
		Message:        fmt.Sprintf("WebSocket 调试会话%s成功", map[string]string{"connect": "创建", "disconnect": "关闭"}[action]),
	}, nil
}

// ExecuteMQTTSession 负责在真实 Broker 未接入时拒绝伪造 MQTT 执行结果。
func (s *APIPlatformService) ExecuteMQTTSession(
	ctx context.Context,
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

	if s.mqtt == nil {
		return nil, fmt.Errorf("当前未配置真实 MQTT Broker，不能执行连接、发布或订阅；请完成 EMQX 接入后再联调")
	}

	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	result := &APIMQTTSessionResult{
		EntryID:       entry.ID,
		NameZh:        entry.NameZh,
		Action:        action,
		BrokerProfile: s.mqtt.BrokerURL(),
		Logs:          make([]APIMQTTSessionLog, 0, 2),
	}

	switch action {
	case "test":
		if err := s.mqtt.Ping(ctx); err != nil {
			return nil, err
		}
		result.StatusNote = "Broker 连接正常"
		result.Message = "MQTT Broker 连接测试成功"
		result.Logs = append(result.Logs, mqttSessionLog(now, "系统", entry.Topic, "已验证真实 Broker 连接", "success"))
	case "publish":
		if entry.Method != "publish" {
			return nil, fmt.Errorf("当前 Topic 仅支持订阅，不能执行发布")
		}
		topic, payload, err := resolveMQTTSessionTopic(*entry, tenantCode, req.Payload)
		if err != nil {
			return nil, err
		}
		if err := s.mqtt.Publish(ctx, topic, payload); err != nil {
			return nil, err
		}
		result.StatusNote = "消息已由 Broker 接收，硬件响应需以状态回执确认"
		result.Message = "MQTT 消息发布成功"
		result.Logs = append(result.Logs, mqttSessionLog(now, "发布", topic, payload, "success"))
	case "subscribe":
		if entry.Method != "subscribe" {
			return nil, fmt.Errorf("当前 Topic 仅支持发布，不能执行订阅")
		}
		topic, _, err := resolveMQTTSessionTopic(*entry, tenantCode, req.Payload)
		if err != nil {
			return nil, err
		}
		message, err := s.mqtt.SubscribeOnce(ctx, topic)
		if err != nil {
			return nil, err
		}
		result.StatusNote = "已从真实 Broker 收到首条订阅消息"
		result.Message = "MQTT Topic 订阅成功"
		result.Logs = append(result.Logs, mqttSessionLog(message.ReceivedAt, "订阅", message.Topic, message.Payload, "success"))
	}
	return result, nil
}

// resolveMQTTSessionTopic 使用受控模板和当前工作空间解析 Topic，禁止客户端发布到注册中心之外的任意地址。
func resolveMQTTSessionTopic(entry APIRegistryEntry, tenantCode string, payloadText string) (string, string, error) {
	payload := make(map[string]any)
	if strings.TrimSpace(payloadText) != "" {
		if err := json.Unmarshal([]byte(payloadText), &payload); err != nil {
			return "", "", fmt.Errorf("MQTT JSON 报文格式非法: %w", err)
		}
	}
	payload["tenantCode"] = tenantCode
	replacements := map[string]string{
		"{tenantCode}":  tenantCode,
		"{deviceId}":    strings.TrimSpace(fmt.Sprint(payload["deviceId"])),
		"{sceneCode}":   strings.TrimSpace(fmt.Sprint(payload["sceneCode"])),
		"{gatewayCode}": strings.TrimSpace(fmt.Sprint(payload["gatewayCode"])),
	}
	topic := entry.Topic
	for placeholder, value := range replacements {
		if !strings.Contains(topic, placeholder) {
			continue
		}
		if value == "" || value == "<nil>" || strings.HasPrefix(value, "<") {
			return "", "", fmt.Errorf("MQTT Topic 缺少参数 %s", strings.Trim(placeholder, "{}"))
		}
		topic = strings.ReplaceAll(topic, placeholder, value)
	}
	normalizedPayload, err := json.Marshal(payload)
	if err != nil {
		return "", "", fmt.Errorf("生成 MQTT 报文失败: %w", err)
	}
	return topic, string(normalizedPayload), nil
}

// mqttSessionLog 统一生成可追溯的真实 MQTT 调试日志。
func mqttSessionLog(at time.Time, direction string, topic string, message string, status string) APIMQTTSessionLog {
	return APIMQTTSessionLog{Timestamp: at.Format(time.RFC3339), Direction: direction, Topic: topic, Message: message, Status: status}
}

// registry 负责返回 API 平台统一注册中心。
func (s *APIPlatformService) registry() []APIRegistryEntry {
	return []APIRegistryEntry{
		s.restEntry("users-list", "用户列表", "用户与权限", "GET", "/users", "分页查询当前工作空间用户账号与角色信息。", APIPlatformStatusAvailable, []string{"用户", "分页"}, []string{"第4条", "第17条", "第20条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "roleCode", Label: "角色编码", In: "query", Type: "string"}, {Name: "status", Label: "状态", In: "query", Type: "string", Options: []string{"active", "disabled"}}},
		}, "GET /api/v1/users?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("users-update-status", "更新用户状态", "用户与权限", "PATCH", "/users/:id/status", "更新当前工作空间指定用户的启用状态，并执行权限与数据范围校验。", APIPlatformStatusAvailable, []string{"用户", "状态更新"}, []string{"第4条", "▲第21条"}, APIRequestSchema{
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "id", Label: "用户ID", In: "body", Type: "number", Required: true}, {Name: "status", Label: "状态", In: "body", Type: "string", Required: true, Options: []string{"active", "disabled"}, DefaultValue: "disabled"}},
		}, "{\n  \"id\": \"\",\n  \"status\": \"disabled\"\n}", "{\n  \"id\": 1,\n  \"status\": \"disabled\"\n}"),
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
			PathParams: []APIParameterField{{Name: "id", Label: "设备ID", In: "path", Type: "number", Required: true, Description: "请先在设备列表确认目标设备 ID；真实接入设备会立即执行硬件控制。"}},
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
		s.restEntry("baas-records-list", "云端数据库记录查询", "BaaS服务层", "GET", "/baas/records", "按集合查询结构化数据记录，证明云端数据库 CRUD API 的读取能力。", APIPlatformStatusAvailable, []string{"云端数据库", "CRUD", "第12条"}, []string{"第12条", "第17条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "collectionId", Label: "集合ID", In: "query", Type: "number", Required: true, DefaultValue: "1"}, {Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}},
		}, "GET /api/v1/baas/records?collectionId=1&page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("baas-records-create", "云端数据库记录新增", "BaaS服务层", "POST", "/baas/records", "向指定集合写入结构化 JSON 记录，证明云端数据库 CRUD API 的新增能力。", APIPlatformStatusAvailable, []string{"云端数据库", "CRUD", "第12条"}, []string{"第12条", "第17条", "▲第21条"}, APIRequestSchema{
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "collection_id", Label: "集合ID", In: "body", Type: "number", Required: true, DefaultValue: "1"}, {Name: "record_key", Label: "记录键", In: "body", Type: "string", DefaultValue: "debug-record"}, {Name: "title", Label: "记录标题", In: "body", Type: "string", Required: true, DefaultValue: "调试台新增记录"}, {Name: "payload_json", Label: "结构化 JSON", In: "body", Type: "string", Required: true, DefaultValue: "{\"source\":\"api-debugger\",\"enabled\":true}"}},
		}, "{\n  \"collection_id\": 1,\n  \"record_key\": \"debug-record\",\n  \"title\": \"调试台新增记录\",\n  \"payload_json\": \"{\\\"source\\\":\\\"api-debugger\\\",\\\"enabled\\\":true}\"\n}", "{\n  \"id\": 1,\n  \"title\": \"调试台新增记录\"\n}"),
		s.restEntry("baas-records-update", "云端数据库记录编辑", "BaaS服务层", "PUT", "/baas/records/:id", "编辑指定结构化记录，证明云端数据库 CRUD API 的更新能力。", APIPlatformStatusAvailable, []string{"云端数据库", "CRUD", "第12条"}, []string{"第12条", "第17条", "▲第21条"}, APIRequestSchema{
			PathParams: []APIParameterField{{Name: "id", Label: "记录ID", In: "path", Type: "number", Required: true, Description: "请填写本次需要编辑的真实记录 ID。"}},
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "collection_id", Label: "集合ID", In: "body", Type: "number", Required: true, DefaultValue: "1"}, {Name: "record_key", Label: "记录键", In: "body", Type: "string", DefaultValue: "debug-record"}, {Name: "title", Label: "记录标题", In: "body", Type: "string", Required: true, DefaultValue: "调试台编辑记录"}, {Name: "payload_json", Label: "结构化 JSON", In: "body", Type: "string", Required: true, DefaultValue: "{\"source\":\"api-debugger\",\"version\":2}"}},
		}, "{\n  \"collection_id\": 1,\n  \"record_key\": \"debug-record\",\n  \"title\": \"调试台编辑记录\",\n  \"payload_json\": \"{\\\"source\\\":\\\"api-debugger\\\",\\\"version\\\":2}\"\n}", "{\n  \"id\": 1,\n  \"title\": \"调试台编辑记录\"\n}"),
		s.restEntry("baas-records-delete", "云端数据库记录删除", "BaaS服务层", "DELETE", "/baas/records/:id", "删除指定结构化记录，证明云端数据库 CRUD API 的删除能力。", APIPlatformStatusAvailable, []string{"云端数据库", "CRUD", "第12条"}, []string{"第12条", "第17条", "▲第21条"}, APIRequestSchema{
			PathParams:  []APIParameterField{{Name: "id", Label: "记录ID", In: "path", Type: "number", Required: true, Description: "删除不可恢复，请填写本次需要删除的真实记录 ID。"}},
			QueryParams: []APIParameterField{{Name: "collectionId", Label: "集合ID", In: "query", Type: "number", Required: true, DefaultValue: "1"}},
		}, "DELETE /api/v1/baas/records/1?collectionId=1", "{\n  \"message\": \"删除云端数据库记录成功\"\n}"),
		s.restEntry("scenes-list", "智慧家居场景查询", "API开放平台", "GET", "/scenes", "分页查询当前工作空间智慧家居场景，覆盖第17条场景管理 RESTful API。", APIPlatformStatusAvailable, []string{"场景管理", "第17条"}, []string{"第17条", "▲第21条"}, APIRequestSchema{
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}, {Name: "keyword", Label: "关键字", In: "query", Type: "string"}, {Name: "status", Label: "状态", In: "query", Type: "string", Options: []string{"enabled", "disabled"}}, {Name: "triggerType", Label: "触发类型", In: "query", Type: "string", Options: []string{"manual", "schedule", "device-event"}}},
		}, "GET /api/v1/scenes?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("scenes-executions", "智慧家居场景执行记录", "API开放平台", "GET", "/scenes/:id/executions", "分页查询当前工作空间指定场景的真实执行结果与逐动作回执。", APIPlatformStatusAvailable, []string{"场景管理", "执行记录", "第17条"}, []string{"第17条", "▲第21条"}, APIRequestSchema{
			PathParams:  []APIParameterField{{Name: "id", Label: "场景ID", In: "path", Type: "number", Required: true, DefaultValue: "1"}},
			QueryParams: []APIParameterField{{Name: "page", Label: "页码", In: "query", Type: "number", DefaultValue: "1"}, {Name: "pageSize", Label: "每页数量", In: "query", Type: "number", DefaultValue: "10"}},
		}, "GET /api/v1/scenes/1/executions?page=1&pageSize=10", "{\n  \"items\": [],\n  \"total\": 0,\n  \"page\": 1,\n  \"page_size\": 10\n}"),
		s.restEntry("scenes-create", "智慧家居场景新增", "API开放平台", "POST", "/scenes", "创建当前工作空间智慧家居场景定义，覆盖第17条场景管理新增能力。", APIPlatformStatusAvailable, []string{"场景管理", "新增", "第17条"}, []string{"第17条", "▲第21条"}, APIRequestSchema{
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "name", Label: "场景名称", In: "body", Type: "string", Required: true, DefaultValue: "调试台回家模式"}, {Name: "scene_code", Label: "场景编码", In: "body", Type: "string", Required: true, DefaultValue: "debug-home-arrival"}, {Name: "status", Label: "状态", In: "body", Type: "string", Options: []string{"enabled", "disabled"}, DefaultValue: "disabled"}, {Name: "trigger_type", Label: "触发类型", In: "body", Type: "string", Options: []string{"manual", "schedule", "device-event"}, DefaultValue: "manual"}, {Name: "trigger_summary", Label: "触发摘要", In: "body", Type: "string", DefaultValue: "API 在线调试工具手动触发"}, {Name: "action_summary", Label: "动作摘要", In: "body", Type: "string", Required: true, DefaultValue: "执行已配置的设备动作并记录结果"}, {Name: "device_scope", Label: "设备范围", In: "body", Type: "string", DefaultValue: "请填写目标设备"}, {Name: "actions", Label: "设备动作", In: "body", Type: "array", Required: true, Description: "device_key 填写设备 Product Key 或 HA 实体 ID；command 支持 turn_on、turn_off。", DefaultValue: "[{\"device_key\":\"请填写设备 Product Key 或 HA 实体 ID\",\"command\":\"turn_on\"}]"}, {Name: "created_by", Label: "创建人", In: "body", Type: "string", DefaultValue: "API调试台"}},
		}, "{\n  \"name\": \"调试台回家模式\",\n  \"scene_code\": \"debug-home-arrival\",\n  \"status\": \"disabled\",\n  \"trigger_type\": \"manual\",\n  \"trigger_summary\": \"API 在线调试工具手动触发\",\n  \"action_summary\": \"执行已配置的设备动作并记录结果\",\n  \"device_scope\": \"请填写目标设备\",\n  \"actions\": [\n    {\n      \"device_key\": \"请填写设备 Product Key 或 HA 实体 ID\",\n      \"command\": \"turn_on\"\n    }\n  ],\n  \"created_by\": \"API调试台\"\n}", "{\n  \"id\": 1,\n  \"name\": \"调试台回家模式\",\n  \"scene_code\": \"debug-home-arrival\"\n}"),
		s.restEntry("scenes-update", "智慧家居场景编辑", "API开放平台", "PUT", "/scenes/:id", "编辑当前工作空间智慧家居场景定义，覆盖第17条场景管理编辑能力。", APIPlatformStatusAvailable, []string{"场景管理", "编辑", "第17条"}, []string{"第17条", "▲第21条"}, APIRequestSchema{
			PathParams: []APIParameterField{{Name: "id", Label: "场景ID", In: "path", Type: "number", Required: true, Description: "请填写本次需要编辑的真实场景 ID。"}},
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "name", Label: "场景名称", In: "body", Type: "string", Required: true, DefaultValue: "调试台回家模式更新"}, {Name: "scene_code", Label: "场景编码", In: "body", Type: "string", Required: true, DefaultValue: "debug-home-arrival"}, {Name: "status", Label: "状态", In: "body", Type: "string", Options: []string{"enabled", "disabled"}, DefaultValue: "disabled"}, {Name: "trigger_type", Label: "触发类型", In: "body", Type: "string", Options: []string{"manual", "schedule", "device-event"}, DefaultValue: "manual"}, {Name: "trigger_summary", Label: "触发摘要", In: "body", Type: "string", DefaultValue: "API 在线调试工具手动触发"}, {Name: "action_summary", Label: "动作摘要", In: "body", Type: "string", Required: true, DefaultValue: "执行已配置的设备动作并记录结果"}, {Name: "device_scope", Label: "设备范围", In: "body", Type: "string", DefaultValue: "请填写目标设备"}, {Name: "actions", Label: "设备动作", In: "body", Type: "array", Required: true, Description: "device_key 填写设备 Product Key 或 HA 实体 ID；command 支持 turn_on、turn_off。", DefaultValue: "[{\"device_key\":\"请填写设备 Product Key 或 HA 实体 ID\",\"command\":\"turn_on\"}]"}, {Name: "created_by", Label: "维护人", In: "body", Type: "string", DefaultValue: "API调试台"}},
		}, "{\n  \"name\": \"调试台回家模式更新\",\n  \"scene_code\": \"debug-home-arrival\",\n  \"status\": \"disabled\",\n  \"trigger_type\": \"manual\",\n  \"trigger_summary\": \"API 在线调试工具手动触发\",\n  \"action_summary\": \"执行已配置的设备动作并记录结果\",\n  \"device_scope\": \"请填写目标设备\",\n  \"actions\": [\n    {\n      \"device_key\": \"请填写设备 Product Key 或 HA 实体 ID\",\n      \"command\": \"turn_on\"\n    }\n  ],\n  \"created_by\": \"API调试台\"\n}", "{\n  \"id\": 1,\n  \"name\": \"调试台回家模式更新\"\n}"),
		s.restEntry("scenes-delete", "智慧家居场景删除", "API开放平台", "DELETE", "/scenes/:id", "删除当前工作空间智慧家居场景定义，覆盖第17条场景管理删除能力。", APIPlatformStatusAvailable, []string{"场景管理", "删除", "第17条"}, []string{"第17条", "▲第21条"}, APIRequestSchema{
			PathParams: []APIParameterField{{Name: "id", Label: "场景ID", In: "path", Type: "number", Required: true, Description: "删除不可恢复，请填写本次需要删除的真实场景 ID。"}},
		}, "DELETE /api/v1/scenes/1", "{\n  \"message\": \"删除场景成功\"\n}"),
		s.restEntry("scenes-execute", "智慧家居场景执行", "API开放平台", "POST", "/scenes/:id/execute", "执行当前工作空间智慧家居场景并写入执行记录，覆盖第17条场景管理执行闭环。", APIPlatformStatusAvailable, []string{"场景管理", "执行", "第17条"}, []string{"第17条", "▲第21条"}, APIRequestSchema{
			PathParams: []APIParameterField{{Name: "id", Label: "场景ID", In: "path", Type: "number", Required: true, Description: "请先核对场景动作；执行后可能立即控制一台或多台真实硬件。"}},
			BodyMode:   "json",
			BodyFields: []APIParameterField{{Name: "trigger_source", Label: "触发来源", In: "body", Type: "string", DefaultValue: "api-debugger"}, {Name: "executed_by", Label: "执行人", In: "body", Type: "string", DefaultValue: "API调试台"}},
		}, "{\n  \"trigger_source\": \"api-debugger\",\n  \"executed_by\": \"API调试台\"\n}", "{\n  \"message\": \"场景执行成功\",\n  \"execution\": { \"result_status\": \"success\" }\n}"),
		s.webSocketEntry("device-status-stream", "设备状态监听通道", "设备接入与管理", "/api/v1/ws/device-status", "监听当前工作空间设备状态快照。", APIPlatformStatusAvailable, []string{"第4条", "第18条", "第20条"}),
		s.mqttEntry("device-status-topic", "设备状态上报 Topic", "设备接入与管理", "smart-home/{tenantCode}/device/{deviceId}/status", "subscribe", "设备上报状态、温湿度与在线情况。", APIPlatformStatusPlanned, true, true, []string{"第4条", "第19条", "第20条"}),
		s.mqttEntry("device-control-topic", "设备控制 Topic", "设备接入与管理", "smart-home/{tenantCode}/device/{deviceId}/control", "publish", "向设备发送控制指令并等待真实设备回执。", APIPlatformStatusPlanned, true, true, []string{"第4条", "第19条", "▲第21条"}),
		s.mqttEntry("scene-trigger-topic", "场景联动触发 Topic", "应用开发工作台", "smart-home/{tenantCode}/scene/{sceneCode}/trigger", "publish", "通过真实 Broker 触发场景联动。", APIPlatformStatusPlanned, true, true, []string{"第4条", "第19条"}),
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
	// 浏览器侧文档优先使用平台公开入口，确保本地和云端均通过同源代理访问。
	if publicBaseURL := strings.TrimSpace(s.cfg.App.PublicBaseURL); publicBaseURL != "" {
		if parsedURL, err := url.Parse(publicBaseURL); err == nil && parsedURL.Host != "" {
			parsedURL.Path = strings.TrimRight(parsedURL.Path, "/") + "/api/v1"
			parsedURL.RawQuery = ""
			parsedURL.Fragment = ""
			return parsedURL.String()
		}
	}

	host := strings.TrimSpace(s.cfg.HTTP.Host)
	if host == "" || host == "0.0.0.0" {
		host = "localhost"
	}

	return fmt.Sprintf("http://%s:%d/api/v1", host, s.cfg.HTTP.Port)
}

// webSocketURL 负责输出当前环境的 WebSocket 地址。
func (s *APIPlatformService) webSocketURL() string {
	// 云端部署时浏览器必须连接公网入口，不能暴露后端本机监听地址。
	path := strings.TrimSpace(s.cfg.WebSocket.DeviceStatusPath)
	if path == "" {
		path = "/api/v1/ws/device-status"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	if publicBaseURL := strings.TrimSpace(s.cfg.App.PublicBaseURL); publicBaseURL != "" {
		if parsedURL, err := url.Parse(publicBaseURL); err == nil && parsedURL.Host != "" {
			switch parsedURL.Scheme {
			case "https":
				parsedURL.Scheme = "wss"
			default:
				parsedURL.Scheme = "ws"
			}
			parsedURL.Path = strings.TrimRight(parsedURL.Path, "/") + path
			parsedURL.RawQuery = ""
			parsedURL.Fragment = ""
			return parsedURL.String()
		}
	}

	// 本地开发或缺少公开地址时，回退到后端监听地址，便于单服务调试。
	host := strings.TrimSpace(s.cfg.HTTP.Host)
	if host == "" || host == "0.0.0.0" {
		host = "localhost"
	}

	return fmt.Sprintf("ws://%s:%d%s", host, s.cfg.HTTP.Port, path)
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
		BusinessCategory:  inferAPIBusinessCategory(id),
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

// restBusinessEntry 负责构造带第17条业务分类的 REST 注册项。
func (s *APIPlatformService) restBusinessEntry(
	id string,
	nameZh string,
	group string,
	businessCategory string,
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
	entry := s.restEntry(id, nameZh, group, method, path, description, status, tags, clauses, requestSchema, sampleRequest, sampleResponse)
	entry.BusinessCategory = businessCategory
	return entry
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
		RequestSchema: APIRequestSchema{
			BodyMode: "json",
			BodyFields: []APIParameterField{
				{Name: "type", Label: "消息类型", In: "body", Type: "string", Required: true, Description: "支持 subscribe_device_status、client_ping、request_snapshot", DefaultValue: "client_ping", Options: []string{"subscribe_device_status", "client_ping", "request_snapshot"}},
				{Name: "request_id", Label: "请求ID", In: "body", Type: "string", Description: "客户端生成的请求标识，服务端响应会原样带回。", DefaultValue: "ping-001"},
			},
		},
		SampleRequest:  "{\n  \"type\": \"client_ping\",\n  \"request_id\": \"ping-001\"\n}",
		SampleResponse: "{\n  \"eventType\": \"device_status_snapshot\",\n  \"deviceCode\": \"<device_code>\",\n  \"tenantCode\": \"<tenant_code>\",\n  \"timestamp\": \"<iso_timestamp>\",\n  \"payload\": { \"status\": \"<status>\", \"signalLevel\": null },\n  \"source\": \"device-status-hub\"\n}",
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
	// 根据 Topic 模板生成匹配的业务参数，避免场景和网关通道继续展示设备标识。
	parameterField := APIParameterField{Name: "deviceId", Label: "设备标识", In: "body", Type: "string", Required: true, DefaultValue: "<device_id>"}
	commandValue := "report_status"
	switch {
	case strings.Contains(topic, "{sceneCode}"):
		parameterField = APIParameterField{Name: "sceneCode", Label: "场景编码", In: "body", Type: "string", Required: true, DefaultValue: "<scene_code>"}
		commandValue = "execute"
	case strings.Contains(topic, "{gatewayCode}"):
		parameterField = APIParameterField{Name: "gatewayCode", Label: "网关编码", In: "body", Type: "string", Required: true, DefaultValue: "<gateway_code>"}
		commandValue = "query_status"
	case strings.HasSuffix(topic, "/control"):
		commandValue = "turn_on"
	}
	samplePayload := map[string]string{
		"tenantCode":        "<tenant_code>",
		parameterField.Name: parameterField.DefaultValue,
		"command":           commandValue,
	}
	var sampleRequest bytes.Buffer
	encoder := json.NewEncoder(&sampleRequest)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	err := encoder.Encode(samplePayload)
	if err != nil {
		// 固定字符串映射理论上不会序列化失败，保留兜底以免注册中心返回空示例。
		sampleRequest.Reset()
		sampleRequest.WriteString("{}")
	}

	return APIRegistryEntry{
		ID:                id,
		NameZh:            nameZh,
		Group:             group,
		Protocol:          APIPlatformProtocolMQTT,
		Method:            direction,
		Topic:             topic,
		AuthType:          "Broker 账号认证",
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
				{Name: "tenantCode", Label: "工作空间编码", In: "body", Type: "string", Required: true, DefaultValue: "<tenant_code>"},
				parameterField,
				{Name: "command", Label: "指令 / 消息类型", In: "body", Type: "string", DefaultValue: commandValue},
			},
		},
		SampleRequest:  strings.TrimSpace(sampleRequest.String()),
		SampleResponse: "",
		BrokerProfile:  "",
		TopicTemplate:  topic,
		QoS:            "1",
		Retain:         false,
	}
}

// defaultBaaSCollectionID 负责为调试台示例选择当前工作空间下真实存在的集合。
func (s *APIPlatformService) defaultBaaSCollectionID(ctx context.Context) string {
	if s.db == nil || s.baasDatabase == nil {
		return ""
	}

	result, err := s.baasDatabase.ListCollections(ctx, BaaSCollectionListQuery{
		Page:     1,
		PageSize: 1,
	})
	if err != nil || len(result.Items) == 0 {
		return ""
	}

	return strconv.FormatUint(uint64(result.Items[0].ID), 10)
}

// applyBaaSRecordDefaults 负责把 BaaS 调试示例中的集合 ID 替换为当前工作空间真实集合。
func (s *APIPlatformService) applyBaaSRecordDefaults(item *APIEndpointItem, collectionID string) {
	if item == nil || collectionID == "" || !strings.HasPrefix(item.ID, "baas-records-") {
		return
	}

	for index := range item.RequestSchema.QueryParams {
		if item.RequestSchema.QueryParams[index].Name == "collectionId" {
			item.RequestSchema.QueryParams[index].DefaultValue = collectionID
		}
	}
	for index := range item.RequestSchema.BodyFields {
		if item.RequestSchema.BodyFields[index].Name == "collection_id" {
			item.RequestSchema.BodyFields[index].DefaultValue = collectionID
		}
	}

	switch item.ID {
	case "baas-records-list":
		item.RequestExample = fmt.Sprintf("GET /api/v1/baas/records?collectionId=%s&page=1&pageSize=10", collectionID)
	case "baas-records-create":
		item.RequestExample = fmt.Sprintf("{\n  \"collection_id\": %s,\n  \"record_key\": \"debug-record\",\n  \"title\": \"调试台新增记录\",\n  \"payload_json\": \"{\\\"source\\\":\\\"api-debugger\\\",\\\"enabled\\\":true}\"\n}", collectionID)
	case "baas-records-update":
		item.RequestExample = fmt.Sprintf("{\n  \"collection_id\": %s,\n  \"record_key\": \"debug-record\",\n  \"title\": \"调试台编辑记录\",\n  \"payload_json\": \"{\\\"source\\\":\\\"api-debugger\\\",\\\"version\\\":2}\"\n}", collectionID)
	case "baas-records-delete":
		item.RequestExample = fmt.Sprintf("DELETE /api/v1/baas/records/:id?collectionId=%s", collectionID)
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
		"method":       entry.Method,
		"path":         entry.Path,
		"resolvedPath": resolvedPath,
		"pathParams":   req.PathParams,
		"queryParams":  req.QueryParams,
		"headers":      sanitizeDebugHeaders(req.Headers),
		"body":         req.BodyText,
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

// parseSceneActions 负责把调试器 JSON 中的动作数组解析为结构化场景动作。
func parseSceneActions(value any) ([]model.SmartSceneAction, error) {
	if value == nil {
		return nil, nil
	}

	content, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("场景动作格式非法")
	}
	var actions []model.SmartSceneAction
	if err := json.Unmarshal(content, &actions); err != nil {
		return nil, fmt.Errorf("场景动作必须为设备动作数组")
	}
	return actions, nil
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

// apiBusinessCategories 负责返回第17条 RESTful API 的固定业务分类筛选值。
func apiBusinessCategories() []string {
	return []string{
		APIBusinessCategoryDeviceControl,
		APIBusinessCategoryDataQuery,
		APIBusinessCategoryUserManagement,
		APIBusinessCategorySceneManagement,
	}
}

// inferAPIBusinessCategory 负责把注册项映射到第17条固定业务分类。
func inferAPIBusinessCategory(entryID string) string {
	switch {
	case strings.HasPrefix(entryID, "devices-"), strings.HasPrefix(entryID, "device-"):
		return APIBusinessCategoryDeviceControl
	case strings.HasPrefix(entryID, "data-"), strings.HasPrefix(entryID, "baas-records-"):
		return APIBusinessCategoryDataQuery
	case strings.HasPrefix(entryID, "users-"), strings.HasPrefix(entryID, "roles-"), strings.HasPrefix(entryID, "tenants-"):
		return APIBusinessCategoryUserManagement
	case strings.HasPrefix(entryID, "scenes-"):
		return APIBusinessCategorySceneManagement
	default:
		return ""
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
