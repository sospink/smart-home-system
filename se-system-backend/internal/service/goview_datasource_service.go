package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"
)

const (
	goviewDataSourceModeEdit      = "edit"
	goviewDataSourceModePublished = "published"
	goviewProjectStatePublished   = 1
)

// GoviewDataSourceDefinition 描述 GoView 可绑定的平台数据源。
type GoviewDataSourceDefinition struct {
	SourceCode     string   `json:"sourceCode"`
	Name           string   `json:"name"`
	Category       string   `json:"category"`
	Description    string   `json:"description"`
	PublicReadonly bool     `json:"publicReadonly"`
	RefreshSeconds int      `json:"refreshSeconds"`
	Tags           []string `json:"tags"`
}

// GoviewDataSourceCatalog 描述 GoView 平台数据源目录。
type GoviewDataSourceCatalog struct {
	Items                 []GoviewDataSourceDefinition `json:"items"`
	Total                 int                          `json:"total"`
	AdvancedExternalAllow bool                         `json:"advancedExternalAllow"`
}

// GoviewDataSourceQueryInput 描述 GoView 组件查询平台数据源的参数。
type GoviewDataSourceQueryInput struct {
	ProjectID   string         `json:"projectId"`
	ComponentID string         `json:"componentId"`
	SourceCode  string         `json:"sourceCode"`
	Mode        string         `json:"mode"`
	Params      map[string]any `json:"params"`
}

// GoviewDataSourceQueryResult 描述 GoView 平台数据源查询结果。
type GoviewDataSourceQueryResult struct {
	Dataset any            `json:"dataset"`
	Meta    map[string]any `json:"meta"`
}

// goviewStatusBucket 描述设备按分类或房间聚合后的状态数量。
type goviewStatusBucket struct {
	Label   string `json:"label"`
	Total   int    `json:"total"`
	Online  int    `json:"online"`
	Offline int    `json:"offline"`
	Warning int    `json:"warning"`
}

// goviewSceneLinkageItem 描述大屏使用的场景执行记录。
type goviewSceneLinkageItem struct {
	SceneName     string `json:"scene_name"`
	TriggerSource string `json:"trigger_source"`
	Action        string `json:"action"`
	Status        string `json:"status"`
	Message       string `json:"message"`
	ExecutedAt    string `json:"executed_at"`
}

// ListDataSources 负责返回 GoView 组件可绑定的平台数据源目录。
func (s *GoviewService) ListDataSources(ctx context.Context) (*GoviewDataSourceCatalog, error) {
	claims, _ := auth.ClaimsFromContext(ctx)
	items := goviewDataSourceDefinitions()

	return &GoviewDataSourceCatalog{
		Items:                 items,
		Total:                 len(items),
		AdvancedExternalAllow: claims != nil && strings.EqualFold(claims.RoleCode, "admin"),
	}, nil
}

// QueryDataSource 负责按 GoView 项目、组件与数据源编码查询平台托管数据。
func (s *GoviewService) QueryDataSource(
	ctx context.Context,
	input GoviewDataSourceQueryInput,
) (*GoviewDataSourceQueryResult, error) {
	source, ok := findGoviewDataSource(input.SourceCode)
	if !ok {
		return nil, fmt.Errorf("GoView 平台数据源不存在")
	}

	mode := normalizeGoviewDataSourceMode(input.Mode)
	project, userID, err := s.resolveGoviewDataSourceProject(ctx, input.ProjectID, mode)
	if err != nil {
		return nil, err
	}
	if mode == goviewDataSourceModePublished && !source.PublicReadonly {
		return nil, newAccessError("发布大屏只能访问只读平台数据源")
	}

	tenantCode := normalizeTenantCode(project.TenantCode)
	if tenantCode == "" {
		tenantCode = defaultTenantCode
	}

	queryContext := ctx
	if mode == goviewDataSourceModePublished {
		// 发布态没有浏览器登录态，使用服务端已验证项目的创建者身份重新计算最新设备访问范围。
		queryContext = auth.WithClaims(withInternalTenant(ctx, tenantCode), &auth.Claims{UserID: project.CreateUserID})
	}
	dataset, err := s.queryGoviewDataSourceDataset(queryContext, source.SourceCode, tenantCode, input.Params)
	if err != nil {
		return nil, err
	}

	return &GoviewDataSourceQueryResult{
		Dataset: dataset,
		Meta: map[string]any{
			"projectId":      project.ID,
			"componentId":    strings.TrimSpace(input.ComponentID),
			"sourceCode":     source.SourceCode,
			"sourceName":     source.Name,
			"mode":           mode,
			"tenantCode":     tenantCode,
			"userId":         userID,
			"publicReadonly": source.PublicReadonly,
		},
	}, nil
}

// resolveGoviewDataSourceProject 负责根据编辑态或发布态解析项目访问范围。
func (s *GoviewService) resolveGoviewDataSourceProject(
	ctx context.Context,
	projectID string,
	mode string,
) (*model.GoviewProject, uint, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return nil, 0, fmt.Errorf("GoView 项目 ID 不能为空")
	}

	if mode == goviewDataSourceModePublished {
		project, err := s.findActiveGoviewProject(ctx, projectID)
		if err != nil {
			return nil, 0, err
		}
		if project.State != goviewProjectStatePublished {
			return nil, 0, newAccessError("GoView 项目未发布，不能公开查询数据源")
		}
		return project, 0, nil
	}

	claims, ok := auth.ClaimsFromContext(ctx)
	if !ok || claims.UserID == 0 {
		return nil, 0, newAccessError("编辑态查询 GoView 数据源需要登录")
	}
	project, err := s.getEditableProject(ctx, projectID, claims.UserID)
	if err != nil {
		return nil, claims.UserID, err
	}

	return project, claims.UserID, nil
}

// queryGoviewDataSourceDataset 负责把数据源编码分发到现有平台服务。
func (s *GoviewService) queryGoviewDataSourceDataset(
	ctx context.Context,
	sourceCode string,
	tenantCode string,
	params map[string]any,
) (any, error) {
	switch sourceCode {
	case "devices-list":
		sourceScope := normalizeGoviewDeviceSourceScope(params)
		return s.devices.ListDevices(ctx, DeviceListQuery{
			Page:        intFromAny(params["page"]),
			PageSize:    intFromAny(params["pageSize"]),
			Keyword:     stringFromAny(params["keyword"]),
			Status:      stringFromAny(params["status"]),
			Category:    stringFromAny(params["category"]),
			TenantCode:  tenantCode,
			SourceScope: sourceScope,
		})
	case "devices-status-overview":
		return s.buildDeviceStatusOverview(ctx, tenantCode, params)
	case "collection-logs":
		return s.data.ListCollectionLogs(ctx, DataCollectionLogQuery{
			Page:       intFromAny(params["page"]),
			PageSize:   intFromAny(params["pageSize"]),
			Keyword:    stringFromAny(params["keyword"]),
			TenantCode: tenantCode,
			SourceType: stringFromAny(params["sourceType"]),
			DeviceID:   uintFromAny(params["deviceId"]),
		})
	case "visualization-catalog":
		return s.data.GetVisualizationCatalog(ctx)
	case "data-analytics":
		return s.data.GetAnalytics(ctx, buildGoviewDataQueryParams(tenantCode, params))
	case "environment-trend":
		query := buildGoviewDataQueryParams(tenantCode, params)
		if strings.TrimSpace(query.SourceType) == "" {
			query.SourceType = "home-assistant"
		}
		if strings.TrimSpace(query.MetricType) == "" {
			query.MetricType = "temperature"
		}
		return s.data.GetAnalytics(ctx, query)
	case "energy-analytics":
		query := buildGoviewDataQueryParams(tenantCode, params)
		if strings.TrimSpace(query.SourceType) == "" {
			query.SourceType = "home-assistant"
		}
		if strings.TrimSpace(query.MetricType) == "" {
			query.MetricType = "energy_kwh"
		}
		return s.data.GetAnalytics(ctx, query)
	case "alert-events":
		query := buildGoviewDataQueryParams(tenantCode, params)
		if strings.TrimSpace(query.SourceType) == "" {
			query.SourceType = "alert"
		}
		alerts, err := s.data.QueryTelemetry(ctx, query)
		if err != nil {
			return nil, err
		}
		overview, err := s.buildDeviceStatusOverview(ctx, tenantCode, params)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"items":                alerts.Items,
			"total":                alerts.Total,
			"offline":              overview["offline"],
			"status_source":        overview["status_source"],
			"status_updated_at":    overview["status_updated_at"],
			"snapshot_fresh":       overview["snapshot_fresh"],
			"snapshot_age_seconds": overview["snapshot_age_seconds"],
		}, nil
	case "scene-linkage":
		return s.buildSceneLinkageDataset(ctx, tenantCode, params)
	case "timeseries-query":
		return s.data.QueryTelemetry(ctx, buildGoviewDataQueryParams(tenantCode, params))
	default:
		return nil, fmt.Errorf("GoView 平台数据源暂不支持查询")
	}
}

// buildDeviceStatusOverview 负责聚合当前工作空间设备状态，供大屏总览类组件使用。
func (s *GoviewService) buildDeviceStatusOverview(
	ctx context.Context,
	tenantCode string,
	params map[string]any,
) (map[string]any, error) {
	devices, err := s.devices.ListDevices(ctx, DeviceListQuery{
		Page:        1,
		PageSize:    intOrDefault(params["pageSize"], 200),
		Category:    stringFromAny(params["category"]),
		TenantCode:  tenantCode,
		SourceScope: normalizeGoviewDeviceSourceScope(params),
	})
	if err != nil {
		return nil, err
	}

	statusCount := map[string]int{"online": 0, "offline": 0, "warning": 0}
	categoryBuckets := make(map[string]*goviewStatusBucket)
	roomBuckets := make(map[string]*goviewStatusBucket)
	realTotal := 0
	realControllableTotal := 0
	realReadonlyTotal := 0
	statusTimes := make([]*time.Time, 0, len(devices.Items))
	for _, device := range devices.Items {
		// GoView 高频刷新只读取平台最近同步快照，避免每个组件放大现场网关请求。
		statusTimes = append(statusTimes, device.LastSyncAt)
		status := strings.ToLower(strings.TrimSpace(device.Status))
		if status != "online" && status != "warning" {
			status = "offline"
		}
		statusCount[status]++
		if device.IsRealSource() {
			realTotal++
			if goviewDeviceSupportsControl(device) {
				realControllableTotal++
			} else {
				realReadonlyTotal++
			}
		}

		category := strings.TrimSpace(device.Category)
		if category == "" {
			category = "未分类"
		}
		categoryBucket := categoryBuckets[category]
		if categoryBucket == nil {
			categoryBucket = &goviewStatusBucket{Label: category}
			categoryBuckets[category] = categoryBucket
		}
		categoryBucket.Total++
		increaseGoviewStatusBucket(categoryBucket, status)

		room := strings.TrimSpace(device.GroupName)
		if room == "" {
			room = "未分组"
		}
		roomBucket := roomBuckets[room]
		if roomBucket == nil {
			roomBucket = &goviewStatusBucket{Label: room}
			roomBuckets[room] = roomBucket
		}
		roomBucket.Total++
		increaseGoviewStatusBucket(roomBucket, status)
	}

	categoryStatuses := make([]goviewStatusBucket, 0, len(categoryBuckets))
	for _, bucket := range categoryBuckets {
		categoryStatuses = append(categoryStatuses, *bucket)
	}
	sort.Slice(categoryStatuses, func(i, j int) bool {
		if categoryStatuses[i].Total == categoryStatuses[j].Total {
			return categoryStatuses[i].Label < categoryStatuses[j].Label
		}
		return categoryStatuses[i].Total > categoryStatuses[j].Total
	})

	rooms := make([]goviewStatusBucket, 0, len(roomBuckets))
	for _, bucket := range roomBuckets {
		rooms = append(rooms, *bucket)
	}
	sort.Slice(rooms, func(i, j int) bool {
		if rooms[i].Total == rooms[j].Total {
			return rooms[i].Label < rooms[j].Label
		}
		return rooms[i].Total > rooms[j].Total
	})

	latestStatusAt, snapshotFresh, snapshotAgeSeconds := evaluateDeviceStatusSnapshots(time.Now(), statusTimes)
	latestStatusText := ""
	if !latestStatusAt.IsZero() {
		latestStatusText = latestStatusAt.Format(time.RFC3339)
	}
	return map[string]any{
		"total":                   devices.Total,
		"online":                  statusCount["online"],
		"offline":                 statusCount["offline"],
		"warning":                 statusCount["warning"],
		"real_total":              realTotal,
		"real_controllable_total": realControllableTotal,
		"real_readonly_total":     realReadonlyTotal,
		"sample_total":            int(devices.Total) - realTotal,
		"category_statuses":       categoryStatuses,
		"rooms":                   rooms,
		"status_source":           "snapshot",
		"status_updated_at":       latestStatusText,
		"snapshot_fresh":          snapshotFresh,
		"snapshot_age_seconds":    snapshotAgeSeconds,
		"refresh_hint":            "GoView 按组件刷新间隔读取平台最近同步快照",
	}, nil
}

// normalizeGoviewDeviceSourceScope 负责让正式大屏默认只读取真实接入实体，同时保留显式切换能力。
func normalizeGoviewDeviceSourceScope(params map[string]any) string {
	scope := strings.ToLower(strings.TrimSpace(stringFromAny(params["sourceScope"])))
	switch scope {
	case "sample", "all", "real":
		return scope
	default:
		return "real"
	}
}

// goviewDeviceSupportsControl 复用设备服务的驱动能力结果，不受当前调用者控制权限影响。
func goviewDeviceSupportsControl(device model.Device) bool {
	return device.IsRealSource() && device.ControlSupported
}

// increaseGoviewStatusBucket 负责把设备状态累加到 GoView 分组统计中。
func increaseGoviewStatusBucket(bucket *goviewStatusBucket, status string) {
	switch status {
	case "online":
		bucket.Online++
	case "warning":
		bucket.Warning++
	default:
		bucket.Offline++
	}
}

// buildSceneLinkageDataset 负责读取场景执行记录并补齐场景名称，避免大屏使用静态联动数据。
func (s *GoviewService) buildSceneLinkageDataset(
	ctx context.Context,
	tenantCode string,
	params map[string]any,
) (map[string]any, error) {
	pageSize := intOrDefault(params["pageSize"], 20)
	if pageSize > 100 {
		pageSize = 100
	}

	visibleDevices, err := s.devices.ListDevices(ctx, DeviceListQuery{
		Page:        1,
		PageSize:    500,
		TenantCode:  tenantCode,
		SourceScope: "all",
	})
	if err != nil {
		return nil, err
	}
	visibleDeviceKeys := make(map[string]struct{}, len(visibleDevices.Items)*2)
	for _, device := range visibleDevices.Items {
		if productKey := strings.TrimSpace(device.ProductKey); productKey != "" {
			visibleDeviceKeys[productKey] = struct{}{}
		}
		if externalDeviceID := strings.TrimSpace(device.ExternalDeviceID); externalDeviceID != "" {
			visibleDeviceKeys[externalDeviceID] = struct{}{}
		}
	}
	if len(visibleDeviceKeys) == 0 {
		return map[string]any{"items": []goviewSceneLinkageItem{}, "total": 0}, nil
	}

	const batchSize = 100
	executions := make([]model.SmartSceneExecution, 0, pageSize)
	for offset := 0; len(executions) < pageSize; offset += batchSize {
		// 分批筛选，避免近期未授权记录遮住时间更早的可见场景执行。
		var batch []model.SmartSceneExecution
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ?", tenantCode).
			Order("created_at desc, id desc").
			Offset(offset).
			Limit(batchSize).
			Find(&batch).Error; err != nil {
			return nil, fmt.Errorf("查询 GoView 场景联动记录失败: %w", err)
		}
		for _, execution := range batch {
			if !goviewExecutionWithinDeviceScope(execution.ActionResults, visibleDeviceKeys) {
				continue
			}
			executions = append(executions, execution)
			if len(executions) == pageSize {
				break
			}
		}
		if len(batch) < batchSize {
			break
		}
	}

	sceneIDs := make([]uint, 0, len(executions))
	for _, execution := range executions {
		sceneIDs = append(sceneIDs, execution.SceneID)
	}
	sceneNameMap := make(map[uint]string)
	if len(sceneIDs) > 0 {
		var scenes []model.SmartScene
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ? AND id IN ?", tenantCode, sceneIDs).
			Find(&scenes).Error; err != nil {
			return nil, fmt.Errorf("查询 GoView 场景名称失败: %w", err)
		}
		for _, scene := range scenes {
			sceneNameMap[scene.ID] = scene.Name
		}
	}

	items := make([]goviewSceneLinkageItem, 0, len(executions))
	for _, execution := range executions {
		sceneName := strings.TrimSpace(sceneNameMap[execution.SceneID])
		if sceneName == "" {
			sceneName = execution.SceneCode
		}
		status := strings.ToLower(strings.TrimSpace(execution.ResultStatus))
		switch status {
		case "success":
			status = "成功"
		case "running", "processing":
			status = "处理中"
		case "failed", "error":
			status = "失败"
		}
		items = append(items, goviewSceneLinkageItem{
			SceneName:     sceneName,
			TriggerSource: execution.TriggerSource,
			Action:        execution.ResultMessage,
			Status:        status,
			Message:       execution.ResultMessage,
			ExecutedAt:    execution.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	return map[string]any{
		"items": items,
		"total": len(items),
	}, nil
}

// goviewExecutionWithinDeviceScope 负责确认场景执行的全部设备动作均在当前可见范围内。
func goviewExecutionWithinDeviceScope(
	actionResults []model.SmartSceneActionResult,
	visibleDeviceKeys map[string]struct{},
) bool {
	if len(actionResults) == 0 {
		return false
	}
	for _, actionResult := range actionResults {
		if _, ok := visibleDeviceKeys[strings.TrimSpace(actionResult.DeviceKey)]; !ok {
			return false
		}
	}
	return true
}

func goviewDataSourceDefinitions() []GoviewDataSourceDefinition {
	return []GoviewDataSourceDefinition{
		{SourceCode: "devices-list", Name: "设备列表", Category: "设备接入与管理", Description: "分页读取当前工作空间设备列表。", PublicReadonly: true, RefreshSeconds: 5, Tags: []string{"设备", "列表"}},
		{SourceCode: "devices-status-overview", Name: "设备状态总览", Category: "设备接入与管理", Description: "聚合在线、离线、告警和分类数量。", PublicReadonly: true, RefreshSeconds: 1, Tags: []string{"设备", "实时"}},
		{SourceCode: "environment-trend", Name: "环境趋势", Category: "数据服务与分析", Description: "按温湿度等指标读取趋势统计。", PublicReadonly: true, RefreshSeconds: 5, Tags: []string{"环境", "趋势"}},
		{SourceCode: "energy-analytics", Name: "能耗统计", Category: "数据服务与分析", Description: "按能耗指标读取聚合、趋势和排行。", PublicReadonly: true, RefreshSeconds: 5, Tags: []string{"能源", "统计"}},
		{SourceCode: "alert-events", Name: "告警事件", Category: "数据服务与分析", Description: "读取告警类时序与事件数据。", PublicReadonly: true, RefreshSeconds: 3, Tags: []string{"安防", "告警"}},
		{SourceCode: "scene-linkage", Name: "场景联动记录", Category: "数据服务与分析", Description: "读取场景联动与操作事件数据。", PublicReadonly: true, RefreshSeconds: 3, Tags: []string{"场景", "联动"}},
		{SourceCode: "data-analytics", Name: "数据统计分析", Category: "数据服务与分析", Description: "读取当前工作空间时序数据统计结果。", PublicReadonly: true, RefreshSeconds: 5, Tags: []string{"统计", "分析"}},
		{SourceCode: "timeseries-query", Name: "时序数据查询", Category: "数据服务与分析", Description: "分页读取当前工作空间时序数据明细。", PublicReadonly: true, RefreshSeconds: 5, Tags: []string{"时序", "明细"}},
		{SourceCode: "visualization-catalog", Name: "图表类型目录", Category: "数据服务与分析", Description: "读取可视化图表类型与预置序列。", PublicReadonly: true, RefreshSeconds: 30, Tags: []string{"图表", "目录"}},
		{SourceCode: "collection-logs", Name: "采集日志流", Category: "数据服务与分析", Description: "读取平台数据采集日志。", PublicReadonly: true, RefreshSeconds: 3, Tags: []string{"采集", "日志"}},
	}
}

func findGoviewDataSource(sourceCode string) (GoviewDataSourceDefinition, bool) {
	sourceCode = strings.TrimSpace(sourceCode)
	for _, item := range goviewDataSourceDefinitions() {
		if item.SourceCode == sourceCode {
			return item, true
		}
	}
	return GoviewDataSourceDefinition{}, false
}

func normalizeGoviewDataSourceMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), goviewDataSourceModePublished) {
		return goviewDataSourceModePublished
	}
	return goviewDataSourceModeEdit
}

func buildGoviewDataQueryParams(tenantCode string, params map[string]any) DataQueryParams {
	return DataQueryParams{
		Page:       intFromAny(params["page"]),
		PageSize:   intFromAny(params["pageSize"]),
		DeviceID:   uintFromAny(params["deviceId"]),
		TenantCode: tenantCode,
		SourceType: stringFromAny(params["sourceType"]),
		MetricType: stringFromAny(params["metricType"]),
		Keyword:    stringFromAny(params["keyword"]),
		StartAt:    stringFromAny(params["startAt"]),
		EndAt:      stringFromAny(params["endAt"]),
	}
}

func stringFromAny(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func intFromAny(value any) int {
	var parsed int
	if _, err := fmt.Sscan(stringFromAny(value), &parsed); err != nil {
		return 0
	}
	return parsed
}

func intOrDefault(value any, fallback int) int {
	if parsed := intFromAny(value); parsed > 0 {
		return parsed
	}
	return fallback
}

func uintFromAny(value any) uint {
	parsed := intFromAny(value)
	if parsed <= 0 {
		return 0
	}
	return uint(parsed)
}
