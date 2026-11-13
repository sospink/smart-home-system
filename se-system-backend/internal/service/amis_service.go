package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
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
	Project         ProjectListItem    `json:"project"`
	SchemaJSON      string             `json:"schema_json"`
	ComponentCount  int                `json:"component_count"`
	ModuleCount     int                `json:"module_count"`
	APIBindings     []AmisAPIBinding   `json:"api_bindings"`
	LogicBindings   []AmisLogicBinding `json:"logic_bindings"`
	LastSavedAt     string             `json:"last_saved_at"`
	HasCustomSchema bool               `json:"has_custom_schema"`
	EditorStatus    string             `json:"editor_status"`
}

// AmisDashboardRuntimeResult 描述低代码默认看板使用的真实运行态数据。
type AmisDashboardRuntimeResult struct {
	Status                  string                  `json:"status"`
	SyncText                string                  `json:"sync_text"`
	StatusSource            string                  `json:"status_source"`
	StatusUpdatedAt         string                  `json:"status_updated_at"`
	SnapshotFresh           bool                    `json:"snapshot_fresh"`
	SnapshotAgeSeconds      int64                   `json:"snapshot_age_seconds"`
	OnlineMetricLabel       string                  `json:"online_metric_label"`
	OnlineMetricLevel       string                  `json:"online_metric_level"`
	AlertMetricLabel        string                  `json:"alert_metric_label"`
	AlertMetricLevel        string                  `json:"alert_metric_level"`
	OnlineDeviceCount       int                     `json:"online_device_count"`
	OnlineControllableCount int                     `json:"online_controllable_count"`
	OnlineDeviceTrend       string                  `json:"online_device_trend"`
	RealEntityCount         int                     `json:"real_entity_count"`
	RealEntityTrend         string                  `json:"real_entity_trend"`
	RealPowerValue          float64                 `json:"real_power_value"`
	RealPowerUnit           string                  `json:"real_power_unit"`
	RealPowerTrend          string                  `json:"real_power_trend"`
	ActiveAlertCount        int                     `json:"active_alert_count"`
	ActiveAlertTrend        string                  `json:"active_alert_trend"`
	SnapshotExceptionCount  int                     `json:"snapshot_exception_count"`
	SnapshotExceptionTrend  string                  `json:"snapshot_exception_trend"`
	RealTelemetryCount      int                     `json:"real_telemetry_count"`
	RealTelemetrySummary    string                  `json:"real_telemetry_summary"`
	TrendValues             []AmisDashboardTrendRow `json:"trend_values"`
	TrendItems              []string                `json:"trend_items"`
	RoomItems               []string                `json:"room_items"`
	AlertItems              []string                `json:"alert_items"`
	SceneActions            []string                `json:"scene_actions"`
	RealControllableCount   int                     `json:"real_controllable_count"`
	RealReadOnlyCount       int                     `json:"real_readonly_count"`
}

// AmisDashboardTrendRow 描述低代码看板中的单条真实遥测趋势。
type AmisDashboardTrendRow struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Width int    `json:"width"`
}

// AmisAPIBinding 描述低代码 Schema 中可被验收追溯的 API 调用绑定。
type AmisAPIBinding struct {
	Label  string `json:"label"`
	Method string `json:"method"`
	URL    string `json:"url"`
	Source string `json:"source"`
}

// AmisLogicBinding 描述低代码 Schema 中可被验收追溯的交互逻辑绑定。
type AmisLogicBinding struct {
	Label  string `json:"label"`
	Action string `json:"action"`
	Target string `json:"target"`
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
	devices     *DeviceService
}

// NewAmisService 负责创建 Amis 子系统服务实例。
func NewAmisService(
	db *gorm.DB,
	redisClient *redis.Client,
	jwtManager *auth.JWTManager,
	authService *AuthService,
	deviceServices ...*DeviceService,
) *AmisService {
	var deviceService *DeviceService
	if len(deviceServices) > 0 {
		deviceService = deviceServices[0]
	}
	return &AmisService{
		db:          db,
		redis:       redisClient,
		jwtManager:  jwtManager,
		authService: authService,
		devices:     deviceService,
	}
}

// CreateSSOTicket 负责为当前主平台登录用户签发一次性 Amis 票据。
func (s *AmisService) CreateSSOTicket(ctx context.Context, userID uint) (string, error) {
	if userID == 0 {
		return "", fmt.Errorf("缺少当前登录用户，无法签发 Amis 单点登录票据")
	}

	user, err := s.getActiveUserByID(ctx, userID)
	if err != nil {
		return "", err
	}

	ticket := uuid.NewString()
	record := model.AmisSSOTicket{
		Ticket:    ticket,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(amisSSOTicketTTL),
	}
	if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
		return "", fmt.Errorf("写入 Amis 单点登录票据失败: %w", err)
	}

	return ticket, nil
}

// ConsumeSSOTicket 负责消费一次性票据并返回对应用户 ID。
func (s *AmisService) ConsumeSSOTicket(ctx context.Context, ticket string) (uint, error) {
	normalizedTicket := strings.TrimSpace(ticket)
	if normalizedTicket == "" {
		return 0, fmt.Errorf("Amis 单点登录票据不能为空")
	}

	var record model.AmisSSOTicket
	if err := s.db.WithContext(ctx).
		Where("ticket = ?", normalizedTicket).
		First(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, fmt.Errorf("Amis 单点登录票据已失效或不存在")
		}

		return 0, fmt.Errorf("校验 Amis 单点登录票据失败: %w", err)
	}

	if record.ConsumedAt != nil {
		return 0, fmt.Errorf("Amis 单点登录票据已被使用")
	}
	if time.Now().After(record.ExpiresAt) {
		return 0, fmt.Errorf("Amis 单点登录票据已失效或不存在")
	}

	now := time.Now()
	update := s.db.WithContext(ctx).
		Model(&model.AmisSSOTicket{}).
		Where("id = ? AND consumed_at IS NULL", record.ID).
		Update("consumed_at", now)
	if update.Error != nil {
		return 0, fmt.Errorf("消费 Amis 单点登录票据失败: %w", update.Error)
	}
	if update.RowsAffected == 0 {
		return 0, fmt.Errorf("Amis 单点登录票据已被使用")
	}

	return record.UserID, nil
}

// LoginByUserID 负责为指定用户直接签发 Amis 子系统会话。
func (s *AmisService) LoginByUserID(ctx context.Context, userID uint) (*AmisSessionResult, error) {
	sessionUser, err := s.authService.GetSessionUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	tokenPair, err := s.jwtManager.GenerateTokenPair(sessionUser.ID, sessionUser.Username, sessionUser.RoleCode)
	if err != nil {
		return nil, err
	}

	return s.buildSessionResult(sessionUser, tokenPair.AccessToken), nil
}

// BuildSessionResult 负责基于已有访问令牌恢复 Amis 会话。
func (s *AmisService) BuildSessionResult(ctx context.Context, accessToken string) (*AmisSessionResult, error) {
	claims, err := s.authService.ParseAccessToken(ctx, strings.TrimSpace(accessToken))
	if err != nil {
		return nil, err
	}

	sessionUser, err := s.authService.GetSessionUser(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	return s.buildSessionResult(sessionUser, accessToken), nil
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
		// 兼容早期默认看板把 HA 诊断实体计作“设备”的旧标签，只迁移已知默认指标。
		normalizedSchema, changed, normalizeErr := normalizeLegacyAmisSchema(page.SchemaJSON)
		if normalizeErr != nil {
			return nil, fmt.Errorf("校正 Amis 页面兼容字段失败: %w", normalizeErr)
		}
		if changed {
			if updateErr := s.db.WithContext(ctx).
				Model(page).
				UpdateColumn("schema_json", normalizedSchema).Error; updateErr != nil {
				return nil, fmt.Errorf("保存 Amis 页面兼容字段失败: %w", updateErr)
			}
			page.SchemaJSON = normalizedSchema
		}
		schemaJSON = page.SchemaJSON
		lastSavedAt = page.UpdatedAt.Format(time.RFC3339)
		hasCustomSchema = true
	}

	return &AmisProjectPageResult{
		Project:         toProjectListItem(*project),
		SchemaJSON:      schemaJSON,
		ComponentCount:  countAmisComponents(schemaJSON),
		ModuleCount:     countAmisModules(schemaJSON),
		APIBindings:     collectAmisAPIBindings(schemaJSON),
		LogicBindings:   collectAmisLogicBindings(schemaJSON),
		LastSavedAt:     lastSavedAt,
		HasCustomSchema: hasCustomSchema,
		EditorStatus:    "可编辑",
	}, nil
}

// GetDashboardRuntime 负责按当前工作空间聚合低代码默认看板的真实设备、遥测和场景数据。
func (s *AmisService) GetDashboardRuntime(ctx context.Context) (*AmisDashboardRuntimeResult, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var accessScope *DeviceAccessScope
	if s.devices != nil {
		accessScope, err = s.devices.ResolveDeviceAccessScope(ctx, deviceAccessLevelView)
		if err != nil {
			return nil, err
		}
	}

	return buildAmisDashboardRuntime(ctx, s.db, tenantCode, accessScope, s.devices)
}

// buildAmisDashboardRuntime 负责使用明确租户范围构造运行态快照，供编辑器轮询和发布快照复用。
func buildAmisDashboardRuntime(
	ctx context.Context,
	db *gorm.DB,
	tenantCode string,
	accessScope *DeviceAccessScope,
	deviceService *DeviceService,
) (*AmisDashboardRuntimeResult, error) {
	deviceQuery := db.WithContext(ctx).Where("tenant_code = ?", tenantCode)
	if accessScope != nil && accessScope.Restricted {
		if len(accessScope.DeviceIDs) == 0 {
			return emptyAmisDashboardRuntime(true), nil
		}
		deviceQuery = deviceQuery.Where("id IN ?", accessScope.DeviceIDs)
	}

	var devices []model.Device
	if err := deviceQuery.
		Order("id asc").
		Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("查询低代码看板设备数据失败: %w", err)
	}

	runtime := emptyAmisDashboardRuntime(false)

	type roomStatus struct {
		Total  int
		Online int
	}
	roomMap := make(map[string]*roomStatus)
	realDeviceKeys := make(map[string]struct{})
	statusTimes := make([]*time.Time, 0, len(devices))
	for _, device := range devices {
		if !device.IsRealSource() {
			continue
		}
		// 低代码看板展示持久化快照，不在轮询接口中重复探测现场网关。
		statusTimes = append(statusTimes, device.LastSyncAt)
		if productKey := strings.TrimSpace(device.ProductKey); productKey != "" {
			realDeviceKeys[productKey] = struct{}{}
		}
		if externalDeviceID := strings.TrimSpace(device.ExternalDeviceID); externalDeviceID != "" {
			realDeviceKeys[externalDeviceID] = struct{}{}
		}

		runtime.RealEntityCount++
		if device.Status == "online" {
			runtime.OnlineDeviceCount++
		}
		if isAmisControllableRealDevice(ctx, device, deviceService) {
			runtime.RealControllableCount++
			if device.Status == "online" {
				runtime.OnlineControllableCount++
			}
		} else {
			runtime.RealReadOnlyCount++
		}

		roomName := strings.TrimSpace(device.GroupName)
		if roomName == "" {
			roomName = "Home Assistant"
		}
		bucket := roomMap[roomName]
		if bucket == nil {
			bucket = &roomStatus{}
			roomMap[roomName] = bucket
		}
		bucket.Total++
		if device.Status == "online" {
			bucket.Online++
		}

		alarmInfo := strings.TrimSpace(device.AlarmInfo)
		if device.Status != "online" || alarmInfo != "" {
			level := "中"
			detail := alarmInfo
			if detail == "" {
				detail = "真实接入实体最近同步状态为离线"
			}
			if alarmInfo != "" {
				level = "高"
			}
			runtime.AlertItems = append(runtime.AlertItems, fmt.Sprintf("%s|%s|%s", level, device.Name, detail))
		}
	}

	runtime.SnapshotExceptionCount = len(runtime.AlertItems)
	runtime.OnlineDeviceTrend = fmt.Sprintf("%d 条真实接入实体，其中 %d 条最近同步为在线", runtime.RealEntityCount, runtime.OnlineDeviceCount)
	runtime.RealEntityTrend = fmt.Sprintf("%d 台可控硬件，%d 条只读实体", runtime.RealControllableCount, runtime.RealReadOnlyCount)
	if runtime.SnapshotExceptionCount == 0 {
		runtime.SnapshotExceptionTrend = "最近同步快照未记录异常"
	} else {
		runtime.SnapshotExceptionTrend = fmt.Sprintf("来自 %d 条最近同步异常状态", runtime.SnapshotExceptionCount)
	}
	latestStatusAt, snapshotFresh, snapshotAgeSeconds := evaluateDeviceStatusSnapshots(time.Now(), statusTimes)
	if !latestStatusAt.IsZero() {
		runtime.StatusUpdatedAt = latestStatusAt.Format(time.RFC3339)
		runtime.SyncText = "状态快照：" + latestStatusAt.Format("01-02 15:04:05")
	}
	runtime.SnapshotFresh = snapshotFresh
	runtime.SnapshotAgeSeconds = snapshotAgeSeconds
	if runtime.SnapshotFresh {
		runtime.ActiveAlertCount = runtime.SnapshotExceptionCount
		runtime.ActiveAlertTrend = runtime.SnapshotExceptionTrend
	} else if runtime.RealEntityCount > 0 {
		// 过期状态只保留历史数量，不再把旧离线记录计作当前待处理告警。
		runtime.OnlineMetricLabel = "历史快照在线"
		runtime.OnlineMetricLevel = "muted"
		runtime.AlertMetricLabel = "历史异常"
		runtime.AlertMetricLevel = "muted"
		runtime.SnapshotExceptionTrend = fmt.Sprintf("过期快照记录 %d 条异常，不能代表当前告警", runtime.SnapshotExceptionCount)
		runtime.OnlineDeviceTrend = fmt.Sprintf("%d 条真实接入实体，其中 %d 条历史快照为在线", runtime.RealEntityCount, runtime.OnlineDeviceCount)
		runtime.ActiveAlertTrend = "状态快照已过期，当前告警未知"
		if latestStatusAt.IsZero() {
			runtime.SyncText = "尚无设备状态同步时间"
		} else {
			runtime.SyncText = "历史快照：" + latestStatusAt.Format("01-02 15:04:05") + "（已过期）"
		}
		for index, item := range runtime.AlertItems {
			_, title, detail := splitAmisRuntimeTuple(item)
			runtime.AlertItems[index] = fmt.Sprintf("低|%s|历史快照记录：%s", title, detail)
		}
	}

	roomNames := make([]string, 0, len(roomMap))
	for roomName := range roomMap {
		roomNames = append(roomNames, roomName)
	}
	sort.Strings(roomNames)
	for _, roomName := range roomNames {
		bucket := roomMap[roomName]
		status := "最近同步存在离线"
		if !runtime.SnapshotFresh {
			status = "历史快照，当前状态未知"
		} else if bucket.Online == bucket.Total {
			status = "最近同步全部在线"
		}
		summaryLabel := "最近同步在线"
		if !runtime.SnapshotFresh {
			summaryLabel = "历史快照在线"
		}
		runtime.RoomItems = append(runtime.RoomItems, fmt.Sprintf(
			"%s|%d 条实体 · %d 条%s|%s",
			roomName,
			bucket.Total,
			bucket.Online,
			summaryLabel,
			status,
		))
	}

	// 趋势仅使用现场设备实际写入的遥测，避免把平台初始化样例当成现场数据。
	telemetryQuery := db.WithContext(ctx).
		Where("tenant_code = ? AND is_sample = ?", tenantCode, false)
	if len(realDeviceKeys) > 0 {
		realDeviceIDs := make([]uint, 0, len(devices))
		for _, device := range devices {
			if device.IsRealSource() {
				realDeviceIDs = append(realDeviceIDs, device.ID)
			}
		}
		telemetryQuery = telemetryQuery.Where("device_id IN ?", realDeviceIDs)
	} else {
		telemetryQuery = telemetryQuery.Where("1 = 0")
	}
	if accessScope != nil && accessScope.Restricted {
		telemetryQuery = telemetryQuery.Where("device_id IN ?", accessScope.DeviceIDs)
	}
	var telemetryPoints []model.TelemetryPoint
	if err := telemetryQuery.
		Order("reported_at desc").
		Limit(8).
		Find(&telemetryPoints).Error; err != nil {
		return nil, fmt.Errorf("查询低代码看板真实遥测失败: %w", err)
	}
	runtime.RealTelemetryCount = len(telemetryPoints)
	if runtime.RealTelemetryCount == 0 {
		runtime.RealTelemetrySummary = "暂无真实遥测采集数据"
	} else {
		runtime.RealTelemetrySummary = fmt.Sprintf("最近 %d 条数据来自现场接入设备", runtime.RealTelemetryCount)
	}

	maxValue := 0.0
	for _, point := range telemetryPoints {
		if value := absoluteFloat(point.NumericValue); value > maxValue {
			maxValue = value
		}
	}
	latestMetric := make(map[string]struct{})
	for _, point := range telemetryPoints {
		if _, ok := latestMetric[point.MetricType]; !ok {
			latestMetric[point.MetricType] = struct{}{}
			unit := strings.TrimSpace(point.Unit)
			runtime.TrendItems = append(runtime.TrendItems, fmt.Sprintf(
				"%s|%s%s|真实采集",
				amisMetricLabel(point.MetricType),
				formatAmisMetricValue(point.NumericValue),
				unit,
			))
		}
		if point.MetricType == "power" && runtime.RealPowerTrend == "" {
			runtime.RealPowerValue = roundToTwo(point.NumericValue)
			if strings.TrimSpace(point.Unit) != "" {
				runtime.RealPowerUnit = strings.TrimSpace(point.Unit)
			}
			runtime.RealPowerTrend = "来自现场设备最近一次真实采集"
		}
	}
	for index := len(telemetryPoints) - 1; index >= 0; index-- {
		point := telemetryPoints[index]
		width := 8
		if maxValue > 0 {
			width = int(absoluteFloat(point.NumericValue)/maxValue*84) + 8
		}
		runtime.TrendValues = append(runtime.TrendValues, AmisDashboardTrendRow{
			Label: point.ReportedAt.Format("15:04"),
			Value: formatAmisMetricValue(point.NumericValue) + strings.TrimSpace(point.Unit),
			Width: width,
		})
	}
	if runtime.RealPowerTrend == "" {
		runtime.RealPowerTrend = "暂无真实功率采集"
	}

	// 场景区只展示命中当前工作空间真实设备的执行记录，平台样例执行不会混入真实运行看板。
	executions, err := listAmisRealSceneExecutions(ctx, db, tenantCode, realDeviceKeys, 6)
	if err != nil {
		return nil, err
	}

	sceneNameMap := make(map[uint]string)
	if len(executions) > 0 {
		sceneIDs := make([]uint, 0, len(executions))
		for _, execution := range executions {
			sceneIDs = append(sceneIDs, execution.SceneID)
		}
		var scenes []model.SmartScene
		if err := db.WithContext(ctx).
			Where("tenant_code = ? AND id IN ?", tenantCode, sceneIDs).
			Find(&scenes).Error; err != nil {
			return nil, fmt.Errorf("查询低代码看板场景名称失败: %w", err)
		}
		for _, scene := range scenes {
			sceneNameMap[scene.ID] = scene.Name
		}
	}
	for _, execution := range executions {
		sceneName := strings.TrimSpace(sceneNameMap[execution.SceneID])
		if sceneName == "" {
			sceneName = strings.TrimSpace(execution.SceneCode)
		}
		detail := strings.TrimSpace(execution.ResultMessage)
		if detail == "" {
			detail = "场景执行结果已记录"
		}
		runtime.SceneActions = append(runtime.SceneActions, fmt.Sprintf(
			"%s|%s · %s",
			sceneName,
			detail,
			execution.CreatedAt.Format("01-02 15:04"),
		))
	}

	switch {
	case runtime.RealEntityCount == 0:
		runtime.Status = "暂无真实接入"
	case !runtime.SnapshotFresh:
		runtime.Status = "历史状态快照"
	case runtime.ActiveAlertCount > 0:
		runtime.Status = "最近同步存在异常"
	default:
		runtime.Status = "最近同步状态正常"
	}

	return runtime, nil
}

// emptyAmisDashboardRuntime 负责统一构造真实空态，避免无授权主体误看到工作空间聚合数据。
func emptyAmisDashboardRuntime(accessRestricted bool) *AmisDashboardRuntimeResult {
	runtime := &AmisDashboardRuntimeResult{
		Status:                 "暂无真实接入",
		SyncText:               "状态来源：最近同步快照",
		StatusSource:           "snapshot",
		OnlineMetricLabel:      "最近同步在线",
		OnlineMetricLevel:      "success",
		AlertMetricLabel:       "待处理告警",
		AlertMetricLevel:       "warning",
		OnlineDeviceTrend:      "0 条真实接入实体，其中 0 条最近同步为在线",
		RealEntityTrend:        "0 台可控硬件，0 条只读实体",
		RealPowerUnit:          "W",
		ActiveAlertTrend:       "最近同步快照未记录异常",
		SnapshotExceptionTrend: "最近同步快照未记录异常",
		RealTelemetrySummary:   "暂无真实遥测采集数据",
		TrendValues:            make([]AmisDashboardTrendRow, 0),
		TrendItems:             make([]string, 0),
		RoomItems:              make([]string, 0),
		AlertItems:             make([]string, 0),
		SceneActions:           make([]string, 0),
	}
	if accessRestricted {
		runtime.Status = "暂无授权设备"
		runtime.OnlineDeviceTrend = "当前主体未配置设备访问范围"
		runtime.RealEntityTrend = "请先配置设备查看权限"
		runtime.RealPowerTrend = "暂无授权设备遥测"
		runtime.ActiveAlertTrend = "无可查看的设备状态"
	}
	return runtime
}

// splitAmisRuntimeTuple 负责兼容低代码运行态列表使用的三段式文本。
func splitAmisRuntimeTuple(value string) (string, string, string) {
	parts := strings.SplitN(value, "|", 3)
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	return parts[0], parts[1], parts[2]
}

// listAmisRealSceneExecutions 负责筛选当前工作空间中实际命中 Home Assistant 设备的场景执行记录。
func listAmisRealSceneExecutions(
	ctx context.Context,
	db *gorm.DB,
	tenantCode string,
	realDeviceKeys map[string]struct{},
	limit int,
) ([]model.SmartSceneExecution, error) {
	if len(realDeviceKeys) == 0 || limit <= 0 {
		return []model.SmartSceneExecution{}, nil
	}

	const batchSize = 50
	executions := make([]model.SmartSceneExecution, 0, limit)
	for offset := 0; len(executions) < limit; offset += batchSize {
		// 分批向后查找，避免近期平台样例较多时遮住时间更早的真实硬件执行记录。
		var batch []model.SmartSceneExecution
		if err := db.WithContext(ctx).
			Where("tenant_code = ?", tenantCode).
			Order("created_at desc, id desc").
			Offset(offset).
			Limit(batchSize).
			Find(&batch).Error; err != nil {
			return nil, fmt.Errorf("查询低代码看板场景执行记录失败: %w", err)
		}

		for _, execution := range batch {
			if !amisExecutionTargetsRealDevice(execution.ActionResults, realDeviceKeys) {
				continue
			}
			executions = append(executions, execution)
			if len(executions) == limit {
				break
			}
		}
		if len(batch) < batchSize {
			break
		}
	}

	return executions, nil
}

// amisExecutionTargetsRealDevice 负责判断场景执行回执是否包含当前工作空间的真实设备。
func amisExecutionTargetsRealDevice(
	actionResults []model.SmartSceneActionResult,
	realDeviceKeys map[string]struct{},
) bool {
	for _, result := range actionResults {
		if _, ok := realDeviceKeys[strings.TrimSpace(result.DeviceKey)]; ok {
			return true
		}
	}
	return false
}

// isAmisControllableRealDevice 负责按真实驱动能力区分可控硬件与只读实体。
func isAmisControllableRealDevice(ctx context.Context, device model.Device, deviceService *DeviceService) bool {
	if deviceService != nil && deviceService.deviceGateway != nil {
		return deviceService.ensureDeviceControlAvailable(ctx, device) == nil
	}
	// 仅为没有网关服务的隔离测试保留 HA 实体域兼容，生产运行始终使用驱动元信息。
	if !isHomeAssistantDiscoveredDevice(device) {
		return false
	}
	domain := strings.ToLower(strings.TrimSpace(strings.SplitN(device.ExternalDeviceID, ".", 2)[0]))
	switch domain {
	case "light", "switch", "fan", "climate", "cover", "lock":
		return true
	default:
		return false
	}
}

// amisMetricLabel 负责把真实遥测指标编码转换为看板可读名称。
func amisMetricLabel(metricType string) string {
	switch strings.ToLower(strings.TrimSpace(metricType)) {
	case "power":
		return "功率"
	case "switch_state":
		return "开关状态"
	case "energy_kwh":
		return "能耗"
	case "temperature":
		return "温度"
	case "humidity":
		return "湿度"
	case "pm25":
		return "PM2.5"
	default:
		return strings.TrimSpace(metricType)
	}
}

// formatAmisMetricValue 负责以紧凑格式展示遥测数值，避免无意义的小数尾零。
func formatAmisMetricValue(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".")
}

// absoluteFloat 负责返回浮点数绝对值，用于计算趋势条宽度。
func absoluteFloat(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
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

	componentCount := countAmisComponents(schemaJSON)
	moduleCount := countAmisModules(schemaJSON)
	if err := s.db.WithContext(ctx).
		Model(&model.AppProject{}).
		Where("id = ? AND tenant_code = ?", project.ID, tenantCode).
		Updates(map[string]any{
			"component_count": componentCount,
			"module_count":    moduleCount,
			"updated_at":      time.Now(),
		}).Error; err != nil {
		return nil, fmt.Errorf("同步低代码项目统计失败: %w", err)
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

// normalizeLegacyAmisSchema 负责校正早期默认看板中的实体统计标签，不改动用户自定义组件内容。
func normalizeLegacyAmisSchema(schemaJSON string) (string, bool, error) {
	var payload any
	if err := json.Unmarshal([]byte(schemaJSON), &payload); err != nil {
		return "", false, fmt.Errorf("已保存的 Amis 页面不是合法 JSON: %w", err)
	}

	changed := normalizeLegacyAmisSchemaNode(payload)
	if !changed {
		return schemaJSON, false, nil
	}

	normalized, err := json.Marshal(payload)
	if err != nil {
		return "", false, fmt.Errorf("序列化 Amis 页面失败: %w", err)
	}
	return string(normalized), true, nil
}

// normalizeLegacyAmisSchemaNode 负责递归识别旧默认在线实体指标。
func normalizeLegacyAmisSchemaNode(node any) bool {
	switch value := node.(type) {
	case map[string]any:
		changed := false
		componentType, _ := value["type"].(string)
		label, _ := value["label"].(string)
		metricValue, _ := value["value"].(string)
		if componentType == "smart-dashboard-metric-card" &&
			(label == "在线设备" || label == "在线实体" || label == "最近同步在线") &&
			metricValue == "${runtime.online_device_count}" {
			value["label"] = "${runtime.online_metric_label}"
			value["level"] = "${runtime.online_metric_level}"
			changed = true
		}
		if componentType == "smart-dashboard-metric-card" &&
			label == "待处理告警" && metricValue == "${runtime.active_alert_count}" {
			value["label"] = "${runtime.alert_metric_label}"
			value["value"] = "${runtime.snapshot_exception_count}"
			value["trend"] = "${runtime.snapshot_exception_trend}"
			value["level"] = "${runtime.alert_metric_level}"
			changed = true
		}
		for _, child := range value {
			if normalizeLegacyAmisSchemaNode(child) {
				changed = true
			}
		}
		return changed
	case []any:
		changed := false
		for _, child := range value {
			if normalizeLegacyAmisSchemaNode(child) {
				changed = true
			}
		}
		return changed
	default:
		return false
	}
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
func (s *AmisService) buildSessionResult(sessionUser *AuthUser, accessToken string) *AmisSessionResult {
	return &AmisSessionResult{
		Token: AmisSessionToken{
			TokenValue: accessToken,
			TokenName:  amisTokenName,
			IsLogin:    true,
			LoginID:    fmt.Sprintf("%d", sessionUser.ID),
		},
		Userinfo: AmisSessionUser{
			ID:          fmt.Sprintf("%d", sessionUser.ID),
			Username:    sessionUser.Username,
			DisplayName: sessionUser.DisplayName,
			RoleCode:    sessionUser.RoleCode,
		},
		Workspace: AmisSessionWorkspace{
			TenantCode:    sessionUser.TenantCode,
			WorkspaceName: sessionUser.WorkspaceName,
		},
	}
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
		"body": []any{
			map[string]any{
				"type":          "service",
				"name":          "smart-home-runtime-service",
				"api":           map[string]any{"method": "get", "url": "/api/amis/runtime/dashboard"},
				"interval":      10000,
				"silentPolling": true,
				"showErrorMsg":  true,
				"messages":      map[string]any{"fetchFailed": "真实运行数据加载失败，请检查平台服务后重试。"},
				"body": []any{smartDashboardContainer("smart-dashboard-root", []any{
					smartDashboardContainer("smart-dashboard", []any{
						smartDashboardComponent("smart-dashboard-hero", map[string]any{
							"title":    "全屋运行概览",
							"subtitle": projectName + " · 设备、环境、能耗与安防状态统一监测",
							"status":   "${runtime.status}",
							"syncText": "${runtime.sync_text}",
						}),
						smartDashboardContainer("smart-dashboard__metrics", []any{
							smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "${runtime.online_metric_label}", "value": "${runtime.online_device_count}", "unit": "条", "trend": "${runtime.online_device_trend}", "level": "${runtime.online_metric_level}", "desktopSpan": 3}),
							smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "真实接入", "value": "${runtime.real_entity_count}", "unit": "条", "trend": "${runtime.real_entity_trend}", "desktopSpan": 3}),
							smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "实时功率", "value": "${runtime.real_power_value}", "unit": "${runtime.real_power_unit}", "trend": "${runtime.real_power_trend}", "desktopSpan": 3}),
							smartDashboardComponent("smart-dashboard-metric-card", map[string]any{"label": "${runtime.alert_metric_label}", "value": "${runtime.snapshot_exception_count}", "unit": "个", "trend": "${runtime.snapshot_exception_trend}", "level": "${runtime.alert_metric_level}", "desktopSpan": 3}),
						}),
						smartDashboardContainer("smart-dashboard__main", []any{
							smartDashboardComponent("smart-dashboard-trend-panel", map[string]any{
								"title":       "真实采集趋势",
								"subtitle":    "Home Assistant 遥测",
								"apiBinding":  "/api/amis/runtime/dashboard",
								"desktopSpan": 7,
								"values":      "${runtime.trend_values}",
								"items":       "${runtime.trend_items}",
							}),
							smartDashboardComponent("smart-dashboard-room-panel", map[string]any{
								"title":       "真实接入空间",
								"subtitle":    "设备状态",
								"apiBinding":  "/api/amis/runtime/dashboard",
								"desktopSpan": 5,
								"items":       "${runtime.room_items}",
							}),
						}),
						smartDashboardContainer("smart-dashboard__secondary", []any{
							smartDashboardComponent("smart-dashboard-alert-panel", map[string]any{
								"title":       "事件与风险",
								"subtitle":    "安防告警",
								"apiBinding":  "/api/amis/runtime/dashboard",
								"desktopSpan": 6,
								"items":       "${runtime.alert_items}",
							}),
							smartDashboardComponent("smart-dashboard-scene-panel", map[string]any{
								"title":       "自动化概览",
								"subtitle":    "场景联动",
								"apiBinding":  "/api/amis/runtime/dashboard",
								"desktopSpan": 6,
								"actions":     "${runtime.scene_actions}",
							}),
						}),
					}),
				})},
			},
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

// countAmisModules 负责统计低代码页面中面向验收展示的业务模块数量。
func countAmisModules(schemaJSON string) int {
	var payload any
	if err := json.Unmarshal([]byte(schemaJSON), &payload); err != nil {
		return 0
	}

	count := walkAmisModuleCount(payload)
	if count == 0 && walkAmisComponentCount(payload) > 0 {
		return 1
	}
	return count
}

// walkAmisModuleCount 负责递归识别 Dashboard 模块和常规业务组件。
func walkAmisModuleCount(node any) int {
	switch value := node.(type) {
	case map[string]any:
		count := 0
		if componentType, ok := value["type"].(string); ok {
			className, _ := value["className"].(string)
			if strings.HasPrefix(componentType, "smart-") ||
				strings.Contains(className, "smart-dashboard-hero") ||
				strings.Contains(className, "smart-dashboard__metrics") ||
				strings.Contains(className, "smart-dashboard__main") {
				count++
			}
		}
		for _, child := range value {
			count += walkAmisModuleCount(child)
		}
		return count
	case []any:
		count := 0
		for _, child := range value {
			count += walkAmisModuleCount(child)
		}
		return count
	default:
		return 0
	}
}

// collectAmisAPIBindings 负责从 Schema 中提取 API 绑定，供专家验收查看真实调用路径。
func collectAmisAPIBindings(schemaJSON string) []AmisAPIBinding {
	var payload any
	if err := json.Unmarshal([]byte(schemaJSON), &payload); err != nil {
		return []AmisAPIBinding{}
	}

	bindings := make([]AmisAPIBinding, 0)
	seen := map[string]struct{}{}
	walkAmisAPIBindings(payload, "", "schema", seen, &bindings)
	return bindings
}

// walkAmisAPIBindings 负责递归扫描常见 Amis API 字段与自定义 apiBinding 字段。
func walkAmisAPIBindings(node any, label string, source string, seen map[string]struct{}, bindings *[]AmisAPIBinding) {
	switch value := node.(type) {
	case map[string]any:
		nextLabel := firstNonEmptyString(value["label"], value["title"], value["name"], label)
		for _, key := range []string{"api", "url", "apiBinding", "readonlyDeviceApi", "readonlyAnalyticsApi", "readonlyQueryApi", "readonlyVisualizationApi"} {
			if raw, ok := value[key]; ok {
				appendAmisAPIBinding(raw, nextLabel, key, seen, bindings)
			}
		}
		for childKey, child := range value {
			if childKey == "api" {
				continue
			}
			walkAmisAPIBindings(child, nextLabel, childKey, seen, bindings)
		}
	case []any:
		for _, child := range value {
			walkAmisAPIBindings(child, label, source, seen, bindings)
		}
	}
}

// appendAmisAPIBinding 负责规范化并去重单个 API 绑定。
func appendAmisAPIBinding(raw any, label string, source string, seen map[string]struct{}, bindings *[]AmisAPIBinding) {
	method := "GET"
	url := ""
	switch value := raw.(type) {
	case string:
		url = strings.TrimSpace(value)
	case map[string]any:
		url = firstNonEmptyString(value["url"], value["api"])
		method = strings.ToUpper(firstNonEmptyString(value["method"], method))
	}
	if url == "" || !strings.HasPrefix(url, "/") {
		return
	}

	key := method + " " + url
	if _, ok := seen[key]; ok {
		return
	}
	seen[key] = struct{}{}

	normalizedLabel := strings.TrimSpace(label)
	if normalizedLabel == "" {
		normalizedLabel = "低代码页面绑定"
	}
	*bindings = append(*bindings, AmisAPIBinding{
		Label:  normalizedLabel,
		Method: method,
		URL:    url,
		Source: source,
	})
}

// collectAmisLogicBindings 负责从 Schema 中提取交互逻辑绑定。
func collectAmisLogicBindings(schemaJSON string) []AmisLogicBinding {
	var payload any
	if err := json.Unmarshal([]byte(schemaJSON), &payload); err != nil {
		return []AmisLogicBinding{}
	}

	bindings := make([]AmisLogicBinding, 0)
	seen := map[string]struct{}{}
	walkAmisLogicBindings(payload, "", seen, &bindings)
	return bindings
}

// walkAmisLogicBindings 负责递归扫描事件、动作与智能家居自定义交互标签。
func walkAmisLogicBindings(node any, label string, seen map[string]struct{}, bindings *[]AmisLogicBinding) {
	switch value := node.(type) {
	case map[string]any:
		nextLabel := firstNonEmptyString(value["label"], value["title"], value["name"], label)
		if interaction := firstNonEmptyString(value["defaultInteractionLabel"], value["interactionLabel"]); interaction != "" {
			appendAmisLogicBinding(nextLabel, interaction, firstNonEmptyString(value["apiBinding"]), seen, bindings)
		}
		if actions, ok := value["actions"]; ok {
			appendAmisLogicBinding(nextLabel, "动作编排", summarizeAmisActionTarget(actions), seen, bindings)
		}
		if onEvent, ok := value["onEvent"]; ok {
			appendAmisLogicBinding(nextLabel, "事件响应", summarizeAmisActionTarget(onEvent), seen, bindings)
		}
		for _, child := range value {
			walkAmisLogicBindings(child, nextLabel, seen, bindings)
		}
	case []any:
		for _, child := range value {
			walkAmisLogicBindings(child, label, seen, bindings)
		}
	}
}

// appendAmisLogicBinding 负责规范化并去重单个交互逻辑绑定。
func appendAmisLogicBinding(label string, action string, target string, seen map[string]struct{}, bindings *[]AmisLogicBinding) {
	normalizedAction := strings.TrimSpace(action)
	if normalizedAction == "" {
		return
	}
	normalizedLabel := strings.TrimSpace(label)
	if normalizedLabel == "" {
		normalizedLabel = "低代码交互"
	}
	normalizedTarget := strings.TrimSpace(target)
	if normalizedTarget == "" {
		normalizedTarget = "页面内交互"
	}
	key := normalizedLabel + "|" + normalizedAction + "|" + normalizedTarget
	if _, ok := seen[key]; ok {
		return
	}
	seen[key] = struct{}{}
	*bindings = append(*bindings, AmisLogicBinding{
		Label:  normalizedLabel,
		Action: normalizedAction,
		Target: normalizedTarget,
	})
}

// summarizeAmisActionTarget 负责把复杂动作结构压缩成可读验收说明。
func summarizeAmisActionTarget(value any) string {
	switch current := value.(type) {
	case string:
		return current
	case []any:
		parts := make([]string, 0, len(current))
		for _, item := range current {
			if text := summarizeAmisActionTarget(item); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, " / ")
	case map[string]any:
		return firstNonEmptyString(current["actionType"], current["api"], current["url"], current["componentId"], current["type"])
	default:
		return ""
	}
}

// firstNonEmptyString 负责从多个值中取第一个非空字符串。
func firstNonEmptyString(values ...any) string {
	for _, value := range values {
		text, ok := value.(string)
		if ok && strings.TrimSpace(text) != "" {
			return strings.TrimSpace(text)
		}
	}
	return ""
}
