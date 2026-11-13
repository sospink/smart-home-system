package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/timeseries"

	"github.com/redis/go-redis/v9"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

const dataRetentionDays = 180

// DataService 负责数据采集、时序查询、统计分析与导出能力。
type DataService struct {
	db            *gorm.DB
	redis         *redis.Client
	devices       *DeviceService
	influx        *timeseries.InfluxStore
	retentionDays int
}

// NewDataService 负责创建数据服务实例。
func NewDataService(db *gorm.DB, redisClient *redis.Client, dependencies ...*DeviceService) *DataService {
	service := &DataService{
		db:            db,
		redis:         redisClient,
		retentionDays: dataRetentionDays,
	}
	if len(dependencies) > 0 {
		service.devices = dependencies[0]
	}

	return service
}

// SetInfluxStore 接入真实 InfluxDB 时序归档，MySQL 继续承担权限过滤与业务查询索引。
func (s *DataService) SetInfluxStore(store *timeseries.InfluxStore) {
	s.influx = store
}

// resolveTenantCode 负责统一解析当前用户会话工作空间，保证数据链路与权限租户链路一致。
func (s *DataService) resolveTenantCode(ctx context.Context, requestedTenantCode string) (string, error) {
	return resolveScopedTenantCode(ctx, s.db, s.redis, requestedTenantCode)
}

// scopedCollectionRuleQuery 负责为采集规则相关查询补齐当前工作空间过滤。
func (s *DataService) scopedCollectionRuleQuery(ctx context.Context, requestedTenantCode string) (*gorm.DB, string, error) {
	tenantCode, err := s.resolveTenantCode(ctx, requestedTenantCode)
	if err != nil {
		return nil, "", err
	}

	return s.db.WithContext(ctx).
		Model(&model.DataCollectionRule{}).
		Where("tenant_code = ?", tenantCode), tenantCode, nil
}

// scopedTelemetryQuery 负责为时序数据相关查询补齐当前工作空间过滤。
func (s *DataService) scopedTelemetryQuery(ctx context.Context) (*gorm.DB, string, error) {
	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return nil, "", err
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.TelemetryPoint{}).
		Where("tenant_code = ?", tenantCode)
	dbQuery, err = s.applyTelemetryDeviceAccess(ctx, tenantCode, dbQuery)
	if err != nil {
		return nil, "", err
	}

	return dbQuery, tenantCode, nil
}

// applyTelemetryDeviceAccess 负责让时序查询继承用户或应用项目的设备访问范围，避免绕过设备列表读取未授权数据。
func (s *DataService) applyTelemetryDeviceAccess(
	ctx context.Context,
	tenantCode string,
	dbQuery *gorm.DB,
) (*gorm.DB, error) {
	if s.devices == nil {
		return dbQuery, nil
	}

	scope, err := s.devices.resolveDeviceAccessScope(ctx, tenantCode, deviceAccessLevelView)
	if err != nil {
		return nil, err
	}
	if !scope.Restricted {
		return dbQuery, nil
	}
	if len(scope.DeviceIDs) == 0 {
		return dbQuery.Where("1 = 0"), nil
	}

	return dbQuery.Where("device_id IN ?", scope.DeviceIDs), nil
}

// DataCollectionRuleListQuery 描述数据采集规则分页查询参数。
type DataCollectionRuleListQuery struct {
	Page        int
	PageSize    int
	Keyword     string
	Status      string
	SourceType  string
	SourceScope string
}

// DataCollectionRuleInput 描述新增或编辑采集规则的输入。
type DataCollectionRuleInput struct {
	Name            string
	RuleCode        string
	SourceType      string
	MetricTypes     []string
	TenantCode      string
	DeviceIDs       []uint
	IntervalSeconds int
	Status          string
	CreatedBy       string
}

// DataCollectionRuleItem 描述采集规则列表项。
type DataCollectionRuleItem struct {
	ID              uint     `json:"id"`
	Name            string   `json:"name"`
	RuleCode        string   `json:"rule_code"`
	SourceType      string   `json:"source_type"`
	MetricTypes     []string `json:"metric_types"`
	TenantCode      string   `json:"tenant_code"`
	DeviceIDs       []uint   `json:"device_ids"`
	DeviceCount     int      `json:"device_count"`
	IntervalSeconds int      `json:"interval_seconds"`
	Status          string   `json:"status"`
	LatestRunAt     string   `json:"latest_run_at"`
	LatestResult    string   `json:"latest_result"`
	CreatedBy       string   `json:"created_by"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
}

// DataCollectionSummary 描述数据采集页顶部摘要。
type DataCollectionSummary struct {
	RuleCount       int64 `json:"rule_count"`
	ActiveRuleCount int64 `json:"active_rule_count"`
	LogCount        int64 `json:"log_count"`
	SourceTypeCount int   `json:"source_type_count"`
}

// DataCollectionRuleListResult 描述采集规则分页结果。
type DataCollectionRuleListResult struct {
	Items    []DataCollectionRuleItem `json:"items"`
	Total    int64                    `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
	Summary  DataCollectionSummary    `json:"summary"`
}

// DataCollectionLogQuery 描述数据采集日志查询参数。
type DataCollectionLogQuery struct {
	Page        int
	PageSize    int
	Keyword     string
	TenantCode  string
	SourceType  string
	SourceScope string
	DeviceID    uint
}

// DataCollectionLogItem 描述采集日志流中的单条记录。
type DataCollectionLogItem struct {
	ID           uint    `json:"id"`
	DeviceID     uint    `json:"device_id"`
	DeviceName   string  `json:"device_name"`
	ProductKey   string  `json:"product_key"`
	SourceType   string  `json:"source_type"`
	IsSample     bool    `json:"is_sample"`
	MetricType   string  `json:"metric_type"`
	NumericValue float64 `json:"numeric_value"`
	StringValue  string  `json:"string_value"`
	Unit         string  `json:"unit"`
	ReportedAt   string  `json:"reported_at"`
	PayloadJSON  string  `json:"payload_json"`
}

// DataCollectionLogListResult 描述采集日志分页结果。
type DataCollectionLogListResult struct {
	Items    []DataCollectionLogItem `json:"items"`
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

// DataTimeseriesOverview 描述时序数据库总览信息。
type DataTimeseriesOverview struct {
	StorageMode        string   `json:"storage_mode"`
	StorageAvailable   bool     `json:"storage_available"`
	StorageStatus      string   `json:"storage_status"`
	InfluxOrg          string   `json:"influx_org"`
	InfluxBucket       string   `json:"influx_bucket"`
	ArchivedPointCount int64    `json:"archived_point_count"`
	RetentionDays      int      `json:"retention_days"`
	PointCount         int64    `json:"point_count"`
	DeviceCount        int64    `json:"device_count"`
	MetricTypeCount    int64    `json:"metric_type_count"`
	LatestReportedAt   string   `json:"latest_reported_at"`
	SourceTypes        []string `json:"source_types"`
	QueryCapabilities  []string `json:"query_capabilities"`
	CurrentEnvironment string   `json:"current_environment"`
}

// DataQueryParams 描述数据查询与导出的筛选参数。
type DataQueryParams struct {
	Page        int
	PageSize    int
	DeviceID    uint
	TenantCode  string
	SourceType  string
	SourceScope string
	MetricType  string
	Keyword     string
	StartAt     string
	EndAt       string
}

// DataCollectionRunResult 描述一次采集规则执行后的数据落库结果。
type DataCollectionRunResult struct {
	Rule         DataCollectionRuleItem `json:"rule"`
	CreatedCount int                    `json:"created_count"`
	RealCount    int                    `json:"real_count"`
	SampleCount  int                    `json:"sample_count"`
	Message      string                 `json:"message"`
}

// DataQueryItem 描述查询结果列表项。
type DataQueryItem struct {
	ID           uint    `json:"id"`
	DeviceID     uint    `json:"device_id"`
	DeviceName   string  `json:"device_name"`
	ProductKey   string  `json:"product_key"`
	TenantCode   string  `json:"tenant_code"`
	SourceType   string  `json:"source_type"`
	SourceLabel  string  `json:"source_label"`
	IsSample     bool    `json:"is_sample"`
	MetricType   string  `json:"metric_type"`
	MetricLabel  string  `json:"metric_label"`
	NumericValue float64 `json:"numeric_value"`
	StringValue  string  `json:"string_value"`
	Unit         string  `json:"unit"`
	ReportedAt   string  `json:"reported_at"`
	PayloadJSON  string  `json:"payload_json"`
}

// DataQueryResult 描述数据查询分页结果。
type DataQueryResult struct {
	Items    []DataQueryItem `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// DataFilterOption 描述当前账号可见的数据来源或指标筛选项。
type DataFilterOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Unit  string `json:"unit"`
	Count int64  `json:"count"`
}

// DataFilterOptionsResult 描述数据查询、统计和导出共用的动态筛选项。
type DataFilterOptionsResult struct {
	SourceTypes []DataFilterOption `json:"source_types"`
	MetricTypes []DataFilterOption `json:"metric_types"`
}

// AnalyticsSeriesPoint 描述统计分析和图表使用的序列点。
type AnalyticsSeriesPoint struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

// DataAnalyticsSummary 描述数据统计摘要。
type DataAnalyticsSummary struct {
	Count       int64   `json:"count"`
	Sum         float64 `json:"sum"`
	Average     float64 `json:"average"`
	Minimum     float64 `json:"minimum"`
	Maximum     float64 `json:"maximum"`
	LatestValue float64 `json:"latest_value"`
	DeviceCount int64   `json:"device_count"`
	MetricCount int64   `json:"metric_count"`
}

// DataAnalyticsResult 描述统计分析结果。
type DataAnalyticsResult struct {
	Summary           DataAnalyticsSummary   `json:"summary"`
	MetricType        string                 `json:"metric_type"`
	Unit              string                 `json:"unit"`
	Comparable        bool                   `json:"comparable"`
	ComparisonMessage string                 `json:"comparison_message"`
	TrendSeries       []AnalyticsSeriesPoint `json:"trend_series"`
	SourceBreakdown   []AnalyticsSeriesPoint `json:"source_breakdown"`
	DeviceRanking     []AnalyticsSeriesPoint `json:"device_ranking"`
}

// VisualizationChartDefinition 描述单个图表类型定义。
type VisualizationChartDefinition struct {
	Key         string                 `json:"key"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Series      []AnalyticsSeriesPoint `json:"series"`
	Categories  []string               `json:"categories"`
}

// VisualizationCatalog 描述数据可视化页所需图表集合。
type VisualizationCatalog struct {
	ChartCount       int                            `json:"chart_count"`
	DataPointCount   int                            `json:"data_point_count"`
	DeviceCount      int                            `json:"device_count"`
	LatestReportedAt string                         `json:"latest_reported_at"`
	Charts           []VisualizationChartDefinition `json:"charts"`
}

// ListCollectionRules 负责返回数据采集规则分页结果。
func (s *DataService) ListCollectionRules(
	ctx context.Context,
	query DataCollectionRuleListQuery,
) (*DataCollectionRuleListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery, _, err := s.scopedCollectionRuleQuery(ctx, "")
	if err != nil {
		return nil, err
	}
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"name LIKE ? OR rule_code LIKE ? OR latest_result LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}
	if strings.TrimSpace(query.Status) != "" {
		dbQuery = dbQuery.Where("status = ?", strings.TrimSpace(query.Status))
	}
	if strings.TrimSpace(query.SourceType) != "" {
		dbQuery = dbQuery.Where("source_type = ?", strings.TrimSpace(query.SourceType))
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计数据采集规则失败: %w", err)
	}

	var rules []model.DataCollectionRule
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("查询数据采集规则失败: %w", err)
	}

	items := make([]DataCollectionRuleItem, 0, len(rules))
	for _, rule := range rules {
		items = append(items, toDataCollectionRuleItem(rule))
	}

	summary, err := s.GetCollectionSummary(ctx, query.SourceScope)
	if err != nil {
		return nil, err
	}
	return &DataCollectionRuleListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Summary:  *summary,
	}, nil
}

// GetCollectionSummary 负责返回数据采集页顶部统计信息。
func (s *DataService) GetCollectionSummary(ctx context.Context, sourceScope ...string) (*DataCollectionSummary, error) {
	collectionRuleQuery, tenantCode, err := s.scopedCollectionRuleQuery(ctx, "")
	if err != nil {
		return nil, err
	}

	var ruleCount int64
	if err := collectionRuleQuery.Count(&ruleCount).Error; err != nil {
		return nil, fmt.Errorf("统计采集规则总数失败: %w", err)
	}

	var activeRuleCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.DataCollectionRule{}).
		Where("tenant_code = ?", tenantCode).
		Where("status = ?", "active").
		Count(&activeRuleCount).Error; err != nil {
		return nil, fmt.Errorf("统计启用采集规则失败: %w", err)
	}

	// 摘要与日志列表采用同一数据范围，避免切换真实数据和平台样例后统计数字失真。
	logQuery := s.db.WithContext(ctx).
		Model(&model.TelemetryPoint{}).
		Where("tenant_code = ?", tenantCode)
	logQuery, err = s.applyTelemetryDeviceAccess(ctx, tenantCode, logQuery)
	if err != nil {
		return nil, err
	}
	logQuery = applyTelemetrySourceScope(logQuery, firstSourceScope(sourceScope))
	var logCount int64
	if err := logQuery.Count(&logCount).Error; err != nil {
		return nil, fmt.Errorf("统计采集日志数量失败: %w", err)
	}

	var sourceTypeCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.DataCollectionRule{}).
		Where("tenant_code = ?", tenantCode).
		Distinct("source_type").
		Count(&sourceTypeCount).Error; err != nil {
		return nil, fmt.Errorf("统计采集来源类型失败: %w", err)
	}

	return &DataCollectionSummary{
		RuleCount:       ruleCount,
		ActiveRuleCount: activeRuleCount,
		LogCount:        logCount,
		SourceTypeCount: int(sourceTypeCount),
	}, nil
}

// CreateCollectionRule 负责新增数据采集规则。
func (s *DataService) CreateCollectionRule(
	ctx context.Context,
	input DataCollectionRuleInput,
) (*DataCollectionRuleItem, error) {
	tenantCode, err := s.resolveTenantCode(ctx, input.TenantCode)
	if err != nil {
		return nil, err
	}

	// 采集规则归属当前工作空间，避免通过表单把规则写入其它租户。
	input.TenantCode = tenantCode
	rule, err := buildCollectionRuleModel(input)
	if err != nil {
		return nil, err
	}

	rule.LatestResult = "规则已创建，等待下轮数据采集"

	if err := s.db.WithContext(ctx).Create(rule).Error; err != nil {
		return nil, fmt.Errorf("创建数据采集规则失败: %w", err)
	}

	item := toDataCollectionRuleItem(*rule)
	return &item, nil
}

// UpdateCollectionRule 负责保存指定采集规则。
func (s *DataService) UpdateCollectionRule(
	ctx context.Context,
	ruleID uint,
	input DataCollectionRuleInput,
) (*DataCollectionRuleItem, error) {
	tenantCode, err := s.resolveTenantCode(ctx, input.TenantCode)
	if err != nil {
		return nil, err
	}

	var rule model.DataCollectionRule
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		First(&rule, ruleID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标采集规则")
		}
		return nil, fmt.Errorf("查询数据采集规则失败: %w", err)
	}

	input.TenantCode = tenantCode
	nextRule, err := buildCollectionRuleModel(input)
	if err != nil {
		return nil, err
	}

	rule.Name = nextRule.Name
	rule.RuleCode = nextRule.RuleCode
	rule.SourceType = nextRule.SourceType
	rule.MetricTypes = nextRule.MetricTypes
	rule.TenantCode = nextRule.TenantCode
	rule.DeviceIDs = nextRule.DeviceIDs
	rule.IntervalSeconds = nextRule.IntervalSeconds
	rule.Status = nextRule.Status
	rule.CreatedBy = nextRule.CreatedBy
	rule.LatestResult = "规则已更新，下一轮采集将按新配置执行"

	if err := s.db.WithContext(ctx).Save(&rule).Error; err != nil {
		return nil, fmt.Errorf("保存数据采集规则失败: %w", err)
	}

	item := toDataCollectionRuleItem(rule)
	return &item, nil
}

// RunCollectionRuleByCode 负责供定时调度器按规则编码执行当前工作空间的数据采集。
func (s *DataService) RunCollectionRuleByCode(
	ctx context.Context,
	ruleCode string,
) (*DataCollectionRunResult, error) {
	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return nil, err
	}

	var rule model.DataCollectionRule
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND rule_code = ?", tenantCode, strings.TrimSpace(ruleCode)).
		First(&rule).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标数据采集规则")
		}
		return nil, fmt.Errorf("查询数据采集规则失败: %w", err)
	}

	return s.runCollectionRule(ctx, &rule)
}

// RunCollectionRuleByID 负责供管理页面按规则 ID 立即执行当前工作空间的数据采集。
func (s *DataService) RunCollectionRuleByID(
	ctx context.Context,
	ruleID uint,
) (*DataCollectionRunResult, error) {
	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return nil, err
	}

	var rule model.DataCollectionRule
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND id = ?", tenantCode, ruleID).
		First(&rule).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标数据采集规则")
		}
		return nil, fmt.Errorf("查询数据采集规则失败: %w", err)
	}

	return s.runCollectionRule(ctx, &rule)
}

// runCollectionRule 负责执行已完成工作空间校验的采集规则并如实记录结果。
func (s *DataService) runCollectionRule(
	ctx context.Context,
	rule *model.DataCollectionRule,
) (*DataCollectionRunResult, error) {
	if rule.Status != "active" {
		return nil, fmt.Errorf("目标数据采集规则未启用")
	}

	deviceIDs := splitDeviceIDList(rule.DeviceIDs)
	if len(deviceIDs) == 0 {
		return nil, fmt.Errorf("目标数据采集规则尚未绑定设备")
	}

	var devices []model.Device
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND id IN ?", rule.TenantCode, deviceIDs).
		Order("id asc").
		Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("查询采集规则绑定设备失败: %w", err)
	}
	if len(devices) != len(deviceIDs) {
		return nil, fmt.Errorf("采集规则包含当前工作空间不可访问或已删除的设备")
	}

	executedAt := time.Now()
	points, err := s.buildCollectionPoints(ctx, *rule, devices, executedAt)
	if err != nil {
		rule.LatestRunAt = &executedAt
		rule.LatestResult = "采集失败：" + err.Error()
		_ = s.db.WithContext(ctx).Save(&rule).Error
		return nil, err
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(points) > 0 {
			if err := tx.CreateInBatches(points, 100).Error; err != nil {
				return fmt.Errorf("写入采集时序数据失败: %w", err)
			}
		}
		realCount, sampleCount := countCollectionPointScopes(points)
		rule.LatestRunAt = &executedAt
		rule.LatestResult = formatCollectionRunMessage(len(points), realCount, sampleCount)
		if err := tx.Save(&rule).Error; err != nil {
			return fmt.Errorf("更新采集规则执行结果失败: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if s.influx != nil {
		// MySQL 事务成功后再归档；InfluxDB 失败必须返回明确错误，避免页面把未归档记录当作双写成功。
		if err := s.influx.WritePoints(ctx, points); err != nil {
			rule.LatestResult = "MySQL 索引已写入，但 InfluxDB 归档失败：" + err.Error()
			if saveErr := s.db.WithContext(ctx).Save(rule).Error; saveErr != nil {
				return nil, fmt.Errorf("保存 InfluxDB 归档失败结果失败: %w", saveErr)
			}
			return nil, err
		}
	}

	realCount, sampleCount := countCollectionPointScopes(points)
	return &DataCollectionRunResult{
		Rule:         toDataCollectionRuleItem(*rule),
		CreatedCount: len(points),
		RealCount:    realCount,
		SampleCount:  sampleCount,
		Message:      rule.LatestResult,
	}, nil
}

// countCollectionPointScopes 负责统计本次采集中的真实数据与平台样例数据数量。
func countCollectionPointScopes(points []model.TelemetryPoint) (int, int) {
	realCount := 0
	sampleCount := 0
	for _, point := range points {
		if point.IsSample {
			sampleCount++
			continue
		}
		realCount++
	}

	return realCount, sampleCount
}

// formatCollectionRunMessage 负责生成与实际数据性质一致的采集结果文案。
func formatCollectionRunMessage(createdCount int, realCount int, sampleCount int) string {
	switch {
	case createdCount == 0:
		return "采集成功，本次没有新增数据"
	case sampleCount == 0:
		return fmt.Sprintf("采集成功，写入 %d 条真实数据", realCount)
	case realCount == 0:
		return fmt.Sprintf("采集成功，写入 %d 条平台样例数据", sampleCount)
	default:
		return fmt.Sprintf("采集成功，写入 %d 条数据（真实 %d 条，平台样例 %d 条）", createdCount, realCount, sampleCount)
	}
}

// buildCollectionPoints 负责把设备当前真实状态或操作事件转换为可追溯时序点。
func (s *DataService) buildCollectionPoints(
	ctx context.Context,
	rule model.DataCollectionRule,
	devices []model.Device,
	reportedAt time.Time,
) ([]model.TelemetryPoint, error) {
	points := make([]model.TelemetryPoint, 0, len(devices)*2)
	switch rule.SourceType {
	case "status":
		for _, device := range devices {
			onlineValue := 0.0
			if device.Status == "online" {
				onlineValue = 1
			}
			payload, err := json.Marshal(map[string]any{
				"status": device.Status,
				"source": device.SourceType,
			})
			if err != nil {
				return nil, fmt.Errorf("生成设备状态采集载荷失败: %w", err)
			}
			points = append(points, model.TelemetryPoint{
				DeviceID: device.ID, DeviceName: device.Name, ProductKey: device.ProductKey,
				TenantCode: device.TenantCode, SourceType: "status", MetricType: "online",
				IsSample:     !device.IsRealSource(),
				NumericValue: onlineValue, StringValue: device.Status, PayloadJSON: string(payload),
				ReportedAt: reportedAt,
			})
		}
	case "operation":
		windowStart := reportedAt.Add(-time.Duration(rule.IntervalSeconds) * time.Second)
		for _, device := range devices {
			var total int64
			if err := s.db.WithContext(ctx).Model(&model.DeviceIntegrationEvent{}).
				Where("tenant_code = ? AND device_id = ? AND created_at >= ?", rule.TenantCode, device.ID, windowStart).
				Count(&total).Error; err != nil {
				return nil, fmt.Errorf("统计设备操作记录失败: %w", err)
			}
			var successCount int64
			if err := s.db.WithContext(ctx).Model(&model.DeviceIntegrationEvent{}).
				Where("tenant_code = ? AND device_id = ? AND created_at >= ? AND status = ?", rule.TenantCode, device.ID, windowStart, "success").
				Count(&successCount).Error; err != nil {
				return nil, fmt.Errorf("统计设备成功操作记录失败: %w", err)
			}
			successRate := 0.0
			if total > 0 {
				successRate = float64(successCount) / float64(total) * 100
			}
			payload, err := json.Marshal(map[string]any{
				"window_start": windowStart.Format(time.RFC3339),
				"window_end":   reportedAt.Format(time.RFC3339),
				"total":        total,
				"success":      successCount,
			})
			if err != nil {
				return nil, fmt.Errorf("生成设备操作采集载荷失败: %w", err)
			}
			points = append(points,
				model.TelemetryPoint{
					DeviceID: device.ID, DeviceName: device.Name, ProductKey: device.ProductKey,
					TenantCode: device.TenantCode, SourceType: "operation", MetricType: "command_count",
					IsSample:     !device.IsRealSource(),
					NumericValue: float64(total), Unit: "次", PayloadJSON: string(payload), ReportedAt: reportedAt,
				},
				model.TelemetryPoint{
					DeviceID: device.ID, DeviceName: device.Name, ProductKey: device.ProductKey,
					TenantCode: device.TenantCode, SourceType: "operation", MetricType: "success_rate",
					IsSample:     !device.IsRealSource(),
					NumericValue: successRate, Unit: "%", PayloadJSON: string(payload), ReportedAt: reportedAt,
				},
			)
		}
	default:
		return nil, fmt.Errorf("传感器数据由设备接入网关同步，当前规则不能重复生成传感器读数")
	}

	return points, nil
}

// DeleteCollectionRule 负责删除指定采集规则。
func (s *DataService) DeleteCollectionRule(ctx context.Context, ruleID uint) error {
	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return err
	}

	result := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", ruleID).
		Delete(&model.DataCollectionRule{})
	if result.Error != nil {
		return fmt.Errorf("删除数据采集规则失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return newAccessError("当前工作空间下未找到目标采集规则")
	}

	return nil
}

// ListCollectionLogs 负责返回数据采集日志流。
func (s *DataService) ListCollectionLogs(
	ctx context.Context,
	query DataCollectionLogQuery,
) (*DataCollectionLogListResult, error) {
	result, err := s.QueryTelemetry(ctx, DataQueryParams{
		Page:        query.Page,
		PageSize:    query.PageSize,
		DeviceID:    query.DeviceID,
		TenantCode:  query.TenantCode,
		SourceType:  query.SourceType,
		SourceScope: query.SourceScope,
		Keyword:     query.Keyword,
	})
	if err != nil {
		return nil, err
	}

	items := make([]DataCollectionLogItem, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, DataCollectionLogItem{
			ID:           item.ID,
			DeviceID:     item.DeviceID,
			DeviceName:   item.DeviceName,
			ProductKey:   item.ProductKey,
			SourceType:   item.SourceType,
			IsSample:     item.IsSample,
			MetricType:   item.MetricType,
			NumericValue: item.NumericValue,
			StringValue:  item.StringValue,
			Unit:         item.Unit,
			ReportedAt:   item.ReportedAt,
			PayloadJSON:  item.PayloadJSON,
		})
	}

	return &DataCollectionLogListResult{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}, nil
}

// GetTimeseriesOverview 负责返回时序数据库页总览。
func (s *DataService) GetTimeseriesOverview(ctx context.Context, sourceScope ...string) (*DataTimeseriesOverview, error) {
	telemetryQuery, tenantCode, err := s.scopedTelemetryQuery(ctx)
	if err != nil {
		return nil, err
	}
	telemetryQuery = applyTelemetrySourceScope(telemetryQuery, firstSourceScope(sourceScope))

	var pointCount int64
	if err := telemetryQuery.Count(&pointCount).Error; err != nil {
		return nil, fmt.Errorf("统计时序数据点数量失败: %w", err)
	}

	var deviceCount int64
	if err := telemetryQuery.Session(&gorm.Session{}).
		Distinct("device_id").
		Count(&deviceCount).Error; err != nil {
		return nil, fmt.Errorf("统计时序设备数量失败: %w", err)
	}

	var metricTypeCount int64
	if err := telemetryQuery.Session(&gorm.Session{}).
		Distinct("metric_type").
		Count(&metricTypeCount).Error; err != nil {
		return nil, fmt.Errorf("统计时序指标类型失败: %w", err)
	}

	var latestPoint model.TelemetryPoint
	if err := telemetryQuery.Session(&gorm.Session{}).
		Order("reported_at desc").
		First(&latestPoint).Error; err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("查询最新时序数据失败: %w", err)
	}

	sourceTypes, err := s.listSourceTypes(ctx, firstSourceScope(sourceScope))
	if err != nil {
		return nil, err
	}

	storageStatus := s.influx.Status(ctx)
	archivedPointCount := int64(0)
	if storageStatus.Available {
		var sampleFilter *bool
		switch strings.ToLower(strings.TrimSpace(firstSourceScope(sourceScope))) {
		case "real":
			value := false
			sampleFilter = &value
		case "sample":
			value := true
			sampleFilter = &value
		}
		deviceIDs := []uint(nil)
		if s.devices != nil {
			scope, scopeErr := s.devices.resolveDeviceAccessScope(ctx, tenantCode, deviceAccessLevelView)
			if scopeErr != nil {
				return nil, scopeErr
			}
			if scope.Restricted {
				deviceIDs = scope.DeviceIDs
				if len(deviceIDs) == 0 {
					storageStatus.Message = "InfluxDB OSS 已连接，当前账号没有可访问的归档设备数据。"
				} else {
					archivedPointCount, err = s.influx.CountPoints(ctx, tenantCode, sampleFilter, deviceIDs)
				}
			} else {
				archivedPointCount, err = s.influx.CountPoints(ctx, tenantCode, sampleFilter, nil)
			}
		} else {
			archivedPointCount, err = s.influx.CountPoints(ctx, tenantCode, sampleFilter, nil)
		}
		if err != nil {
			storageStatus.Available = false
			storageStatus.Message = err.Error()
		}
	}

	return &DataTimeseriesOverview{
		StorageMode:        storageStatus.StorageMode,
		StorageAvailable:   storageStatus.Available,
		StorageStatus:      storageStatus.Message,
		InfluxOrg:          storageStatus.Org,
		InfluxBucket:       storageStatus.Bucket,
		ArchivedPointCount: archivedPointCount,
		RetentionDays:      storageStatus.RetentionDays,
		PointCount:         pointCount,
		DeviceCount:        deviceCount,
		MetricTypeCount:    metricTypeCount,
		LatestReportedAt:   formatTimeString(latestPoint.ReportedAt),
		SourceTypes:        sourceTypes,
		CurrentEnvironment: storageStatus.Message,
		QueryCapabilities: []string{
			"支持按时间范围、设备编号、指标类型组合查询",
			fmt.Sprintf("InfluxDB Bucket 数据保留期限为 %d 天", storageStatus.RetentionDays),
			"支持聚合统计、趋势曲线与导出能力",
		},
	}, nil
}

// QueryTelemetry 负责按筛选条件返回时序数据分页列表。
func (s *DataService) QueryTelemetry(
	ctx context.Context,
	query DataQueryParams,
) (*DataQueryResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery, err := s.buildTelemetryQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计时序数据失败: %w", err)
	}

	var points []model.TelemetryPoint
	if err := dbQuery.
		Order("reported_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&points).Error; err != nil {
		return nil, fmt.Errorf("查询时序数据失败: %w", err)
	}

	items := make([]DataQueryItem, 0, len(points))
	for _, point := range points {
		items = append(items, toDataQueryItem(point))
	}

	return &DataQueryResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetFilterOptions 负责按当前工作空间、设备权限和数据性质返回真实存在的筛选项。
func (s *DataService) GetFilterOptions(
	ctx context.Context,
	sourceScope string,
) (*DataFilterOptionsResult, error) {
	dbQuery, err := s.buildTelemetryQuery(ctx, DataQueryParams{SourceScope: sourceScope})
	if err != nil {
		return nil, err
	}

	type optionRow struct {
		Value string
		Unit  string
		Count int64
	}

	var sourceRows []optionRow
	if err := dbQuery.Session(&gorm.Session{}).
		Select("source_type AS value, '' AS unit, COUNT(*) AS count").
		Group("source_type").
		Order("source_type asc").
		Scan(&sourceRows).Error; err != nil {
		return nil, fmt.Errorf("查询数据来源筛选项失败: %w", err)
	}

	var metricRows []optionRow
	if err := dbQuery.Session(&gorm.Session{}).
		Select("metric_type AS value, COALESCE(MAX(unit), '') AS unit, COUNT(*) AS count").
		Group("metric_type").
		Order("metric_type asc").
		Scan(&metricRows).Error; err != nil {
		return nil, fmt.Errorf("查询数据指标筛选项失败: %w", err)
	}

	sourceOptions := make([]DataFilterOption, 0, len(sourceRows))
	for _, row := range sourceRows {
		sourceOptions = append(sourceOptions, DataFilterOption{
			Value: row.Value,
			Label: dataSourceTypeLabel(row.Value),
			Count: row.Count,
		})
	}
	metricOptions := make([]DataFilterOption, 0, len(metricRows))
	for _, row := range metricRows {
		metricOptions = append(metricOptions, DataFilterOption{
			Value: row.Value,
			Label: dataMetricTypeLabel(row.Value),
			Unit:  row.Unit,
			Count: row.Count,
		})
	}

	return &DataFilterOptionsResult{
		SourceTypes: sourceOptions,
		MetricTypes: metricOptions,
	}, nil
}

// GetAnalytics 负责返回聚合统计、趋势与排行数据。
func (s *DataService) GetAnalytics(
	ctx context.Context,
	query DataQueryParams,
) (*DataAnalyticsResult, error) {
	metricType := strings.TrimSpace(query.MetricType)
	if metricType == "" {
		return &DataAnalyticsResult{
			Summary:           DataAnalyticsSummary{},
			Comparable:        false,
			ComparisonMessage: "请选择单一指标后查看可比较的统计结果",
			TrendSeries:       []AnalyticsSeriesPoint{},
			SourceBreakdown:   []AnalyticsSeriesPoint{},
			DeviceRanking:     []AnalyticsSeriesPoint{},
		}, nil
	}
	query.MetricType = metricType
	dbQuery, err := s.buildTelemetryQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	var points []model.TelemetryPoint
	if err := dbQuery.Order("reported_at asc").Find(&points).Error; err != nil {
		return nil, fmt.Errorf("查询统计分析数据失败: %w", err)
	}

	if len(points) == 0 {
		return &DataAnalyticsResult{
			Summary:           DataAnalyticsSummary{},
			MetricType:        metricType,
			Comparable:        true,
			ComparisonMessage: "当前筛选条件下暂无可分析数据",
			TrendSeries:       []AnalyticsSeriesPoint{},
			SourceBreakdown:   []AnalyticsSeriesPoint{},
			DeviceRanking:     []AnalyticsSeriesPoint{},
		}, nil
	}

	// 单一指标内逐条汇总，避免把温度、功率、在线状态等不同量纲混合计算。
	sum := 0.0
	minimum := points[0].NumericValue
	maximum := points[0].NumericValue
	deviceSet := make(map[uint]struct{})
	metricSet := make(map[string]struct{})
	sourceCounts := make(map[string]float64)
	deviceValues := make(map[string][]float64)
	trendValues := make(map[string][]float64)
	unit := strings.TrimSpace(points[0].Unit)

	for _, point := range points {
		sum += point.NumericValue
		if point.NumericValue < minimum {
			minimum = point.NumericValue
		}
		if point.NumericValue > maximum {
			maximum = point.NumericValue
		}
		deviceSet[point.DeviceID] = struct{}{}
		metricSet[point.MetricType] = struct{}{}
		sourceCounts[dataSourceTypeLabel(point.SourceType)]++
		deviceValues[point.DeviceName] = append(deviceValues[point.DeviceName], point.NumericValue)
		label := point.ReportedAt.Format("01-02 15:04")
		trendValues[label] = append(trendValues[label], point.NumericValue)
		if unit == "" && strings.TrimSpace(point.Unit) != "" {
			unit = strings.TrimSpace(point.Unit)
		}
	}

	trendSeries := averageMapToSeries(trendValues)
	sourceSeries := mapToSeries(sourceCounts)
	deviceSeries := averageMapToSeries(deviceValues)
	sort.Slice(deviceSeries, func(i, j int) bool {
		return deviceSeries[i].Value > deviceSeries[j].Value
	})
	if len(deviceSeries) > 5 {
		deviceSeries = deviceSeries[:5]
	}

	latestPoint := points[len(points)-1]
	return &DataAnalyticsResult{
		Summary: DataAnalyticsSummary{
			Count:       int64(len(points)),
			Sum:         roundToTwo(sum),
			Average:     roundToTwo(sum / float64(len(points))),
			Minimum:     roundToTwo(minimum),
			Maximum:     roundToTwo(maximum),
			LatestValue: roundToTwo(latestPoint.NumericValue),
			DeviceCount: int64(len(deviceSet)),
			MetricCount: int64(len(metricSet)),
		},
		MetricType:        metricType,
		Unit:              unit,
		Comparable:        true,
		ComparisonMessage: fmt.Sprintf("当前按%s统计", dataMetricTypeLabel(metricType)),
		TrendSeries:       trendSeries,
		SourceBreakdown:   sourceSeries,
		DeviceRanking:     deviceSeries,
	}, nil
}

// GetVisualizationCatalog 负责返回不少于 10 种图表类型，并使用当前工作空间最近的真实遥测构造预览序列。
func (s *DataService) GetVisualizationCatalog(ctx context.Context) (*VisualizationCatalog, error) {
	dbQuery, _, err := s.scopedTelemetryQuery(ctx)
	if err != nil {
		return nil, err
	}

	// 只读取非样例数据，避免图表目录把平台样例冒充当前工作空间真实业务结果。
	var recentPoints []model.TelemetryPoint
	if err := dbQuery.
		Where("is_sample = ?", false).
		Order("reported_at desc, id desc").
		Limit(12).
		Find(&recentPoints).Error; err != nil {
		return nil, fmt.Errorf("查询数据可视化真实遥测失败: %w", err)
	}

	baseSeries := make([]AnalyticsSeriesPoint, 0, len(recentPoints))
	deviceSet := make(map[uint]struct{}, len(recentPoints))
	for index := len(recentPoints) - 1; index >= 0; index-- {
		point := recentPoints[index]
		label := fmt.Sprintf("%s · %s", point.DeviceName, point.MetricType)
		baseSeries = append(baseSeries, AnalyticsSeriesPoint{
			Label: label,
			Value: roundToTwo(point.NumericValue),
		})
		deviceSet[point.DeviceID] = struct{}{}
	}

	latestReportedAt := ""
	if len(recentPoints) > 0 {
		latestReportedAt = formatTimeString(recentPoints[0].ReportedAt)
	}

	charts := []VisualizationChartDefinition{
		{Key: "line", Name: "折线图", Description: "展示最近真实遥测的变化顺序。", Series: baseSeries},
		{Key: "bar", Name: "柱状图", Description: "对比最近真实遥测数值。", Series: baseSeries},
		{Key: "area", Name: "面积图", Description: "展示最近真实遥测的变化范围。", Series: baseSeries},
		{Key: "pie", Name: "饼图", Description: "展示最近真实遥测数值占比。", Series: baseSeries},
		{Key: "gauge", Name: "仪表盘", Description: "展示最新一条真实遥测数值。", Series: latestVisualizationSeries(baseSeries)},
		{Key: "radar", Name: "雷达图", Description: "展示最近真实遥测的多维对比。", Series: baseSeries},
		{Key: "scatter", Name: "散点图", Description: "展示最近真实遥测的离散分布。", Series: baseSeries},
		{Key: "heatmap", Name: "热力图", Description: "展示最近真实遥测的数值热度。", Series: baseSeries},
		{Key: "funnel", Name: "漏斗图", Description: "按最近真实遥测值展示层级差异。", Series: baseSeries},
		{Key: "treemap", Name: "矩形树图", Description: "按最近真实遥测值展示占比。", Series: baseSeries},
	}

	return &VisualizationCatalog{
		ChartCount:       len(charts),
		DataPointCount:   len(recentPoints),
		DeviceCount:      len(deviceSet),
		LatestReportedAt: latestReportedAt,
		Charts:           charts,
	}, nil
}

// latestVisualizationSeries 负责为单值图表选取最新遥测，并在空数据时保持空序列。
func latestVisualizationSeries(series []AnalyticsSeriesPoint) []AnalyticsSeriesPoint {
	if len(series) == 0 {
		return []AnalyticsSeriesPoint{}
	}

	return []AnalyticsSeriesPoint{series[len(series)-1]}
}

// ExportTelemetry 负责按指定格式导出数据查询结果。
func (s *DataService) ExportTelemetry(
	ctx context.Context,
	query DataQueryParams,
	format string,
) ([]byte, string, string, error) {
	dbQuery, err := s.buildTelemetryQuery(ctx, query)
	if err != nil {
		return nil, "", "", err
	}

	var points []model.TelemetryPoint
	if err := dbQuery.Order("reported_at desc").Find(&points).Error; err != nil {
		return nil, "", "", fmt.Errorf("导出前查询数据失败: %w", err)
	}

	filenamePrefix := "smart-home-data-export-" + time.Now().Format("20060102-150405")
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		content, err := s.exportCSV(points)
		return content, "text/csv; charset=utf-8", filenamePrefix + ".csv", err
	case "xlsx", "excel":
		content, err := s.exportExcel(points)
		return content, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", filenamePrefix + ".xlsx", err
	default:
		content, err := s.exportJSON(points)
		return content, "application/json; charset=utf-8", filenamePrefix + ".json", err
	}
}

// buildTelemetryQuery 负责按统一口径构造时序数据查询条件。
func (s *DataService) buildTelemetryQuery(
	ctx context.Context,
	query DataQueryParams,
) (*gorm.DB, error) {
	tenantCode, err := s.resolveTenantCode(ctx, query.TenantCode)
	if err != nil {
		return nil, err
	}
	dbQuery := s.db.WithContext(ctx).
		Model(&model.TelemetryPoint{}).
		Where("tenant_code = ?", tenantCode)
	dbQuery, err = s.applyTelemetryDeviceAccess(ctx, tenantCode, dbQuery)
	if err != nil {
		return nil, err
	}
	dbQuery = applyTelemetrySourceScope(dbQuery, query.SourceScope)

	if query.DeviceID > 0 {
		dbQuery = dbQuery.Where("device_id = ?", query.DeviceID)
	}
	if strings.TrimSpace(query.SourceType) != "" {
		dbQuery = dbQuery.Where("source_type = ?", strings.TrimSpace(query.SourceType))
	}
	if strings.TrimSpace(query.MetricType) != "" {
		dbQuery = dbQuery.Where("metric_type = ?", strings.TrimSpace(query.MetricType))
	}
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"device_name LIKE ? OR product_key LIKE ? OR payload_json LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	startAt, endAt, err := parseTimeRange(query.StartAt, query.EndAt)
	if err != nil {
		return nil, err
	}
	if !startAt.IsZero() {
		dbQuery = dbQuery.Where("reported_at >= ?", startAt)
	}
	if !endAt.IsZero() {
		dbQuery = dbQuery.Where("reported_at <= ?", endAt)
	}

	return dbQuery, nil
}

// exportCSV 负责生成 CSV 导出内容。
func (s *DataService) exportCSV(points []model.TelemetryPoint) ([]byte, error) {
	buffer := &bytes.Buffer{}
	writer := csv.NewWriter(buffer)

	rows := [][]string{
		{"数据点ID", "设备ID", "设备名称", "ProductKey", "数据来源", "来源编码", "指标类型", "指标编码", "数值", "单位", "上报时间", "原始载荷"},
	}
	for _, point := range points {
		rows = append(rows, []string{
			fmt.Sprintf("%d", point.ID),
			fmt.Sprintf("%d", point.DeviceID),
			point.DeviceName,
			point.ProductKey,
			dataSourceTypeLabel(point.SourceType),
			point.SourceType,
			dataMetricTypeLabel(point.MetricType),
			point.MetricType,
			fmt.Sprintf("%.2f", point.NumericValue),
			point.Unit,
			point.ReportedAt.Format(time.RFC3339),
			point.PayloadJSON,
		})
	}

	if err := writer.WriteAll(rows); err != nil {
		return nil, fmt.Errorf("生成 CSV 导出内容失败: %w", err)
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("写入 CSV 导出内容失败: %w", err)
	}

	return buffer.Bytes(), nil
}

// exportExcel 负责生成 Excel 导出内容。
func (s *DataService) exportExcel(points []model.TelemetryPoint) ([]byte, error) {
	file := excelize.NewFile()
	sheetName := "数据导出"
	file.SetSheetName("Sheet1", sheetName)

	headers := []string{"数据点ID", "设备ID", "设备名称", "ProductKey", "数据来源", "来源编码", "指标类型", "指标编码", "数值", "单位", "上报时间", "原始载荷"}
	for index, header := range headers {
		cell, err := excelize.CoordinatesToCellName(index+1, 1)
		if err != nil {
			return nil, fmt.Errorf("生成 Excel 表头坐标失败: %w", err)
		}
		if err := file.SetCellValue(sheetName, cell, header); err != nil {
			return nil, fmt.Errorf("写入 Excel 表头失败: %w", err)
		}
	}

	for rowIndex, point := range points {
		row := rowIndex + 2
		values := []any{
			point.ID,
			point.DeviceID,
			point.DeviceName,
			point.ProductKey,
			dataSourceTypeLabel(point.SourceType),
			point.SourceType,
			dataMetricTypeLabel(point.MetricType),
			point.MetricType,
			point.NumericValue,
			point.Unit,
			point.ReportedAt.Format(time.RFC3339),
			point.PayloadJSON,
		}
		for columnIndex, value := range values {
			cell, err := excelize.CoordinatesToCellName(columnIndex+1, row)
			if err != nil {
				return nil, fmt.Errorf("生成 Excel 单元格坐标失败: %w", err)
			}
			if err := file.SetCellValue(sheetName, cell, value); err != nil {
				return nil, fmt.Errorf("写入 Excel 单元格失败: %w", err)
			}
		}
	}

	buffer := &bytes.Buffer{}
	if err := file.Write(buffer); err != nil {
		return nil, fmt.Errorf("生成 Excel 导出内容失败: %w", err)
	}

	return buffer.Bytes(), nil
}

// exportJSON 负责生成 JSON 导出内容。
func (s *DataService) exportJSON(points []model.TelemetryPoint) ([]byte, error) {
	items := make([]DataQueryItem, 0, len(points))
	for _, point := range points {
		items = append(items, toDataQueryItem(point))
	}

	content, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("生成 JSON 导出内容失败: %w", err)
	}

	return content, nil
}

// listSourceTypes 负责返回当前系统已采集的数据来源类型。
func (s *DataService) listSourceTypes(ctx context.Context, sourceScope string) ([]string, error) {
	telemetryQuery, _, err := s.scopedTelemetryQuery(ctx)
	if err != nil {
		return nil, err
	}

	telemetryQuery = applyTelemetrySourceScope(telemetryQuery, sourceScope)
	var sourceTypes []string
	if err := telemetryQuery.
		Distinct("source_type").
		Order("source_type asc").
		Pluck("source_type", &sourceTypes).Error; err != nil {
		return nil, fmt.Errorf("查询数据来源类型失败: %w", err)
	}

	return sourceTypes, nil
}

// applyTelemetrySourceScope 负责统一隔离真实时序数据与平台样例数据。
func applyTelemetrySourceScope(db *gorm.DB, sourceScope string) *gorm.DB {
	switch strings.ToLower(strings.TrimSpace(sourceScope)) {
	case "sample":
		return db.Where("is_sample = ?", true)
	case "all":
		return db
	default:
		return db.Where("is_sample = ?", false)
	}
}

// firstSourceScope 负责读取可选来源范围，默认使用真实数据。
func firstSourceScope(values []string) string {
	if len(values) == 0 {
		return "real"
	}
	return values[0]
}

// buildCollectionRuleModel 负责对采集规则输入做统一清洗和默认值补齐。
func buildCollectionRuleModel(input DataCollectionRuleInput) (*model.DataCollectionRule, error) {
	trimmedName := strings.TrimSpace(input.Name)
	if trimmedName == "" {
		return nil, fmt.Errorf("规则名称不能为空")
	}

	trimmedRuleCode := strings.TrimSpace(input.RuleCode)
	if trimmedRuleCode == "" {
		trimmedRuleCode = strings.ToLower(strings.ReplaceAll(trimmedName, " ", "-"))
	}

	sourceType := strings.TrimSpace(input.SourceType)
	if sourceType == "" {
		return nil, fmt.Errorf("数据来源不能为空")
	}

	intervalSeconds := input.IntervalSeconds
	if intervalSeconds <= 0 {
		intervalSeconds = 60
	}

	status := normalizeCollectionRuleStatus(input.Status)

	createdBy := strings.TrimSpace(input.CreatedBy)
	if createdBy == "" {
		createdBy = "系统管理员"
	}

	return &model.DataCollectionRule{
		Name:            trimmedName,
		RuleCode:        trimmedRuleCode,
		SourceType:      sourceType,
		MetricTypes:     joinMetricTypeList(input.MetricTypes),
		TenantCode:      strings.TrimSpace(input.TenantCode),
		DeviceIDs:       joinDeviceIDList(input.DeviceIDs),
		IntervalSeconds: intervalSeconds,
		Status:          status,
		CreatedBy:       createdBy,
	}, nil
}

// normalizeCollectionRuleStatus 负责限制采集规则状态，未知或缺省状态统一保持停用。
func normalizeCollectionRuleStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "active":
		return "active"
	default:
		// 缺省配置保持停用，避免未确认的规则直接进入后台采集调度。
		return "disabled"
	}
}

// toDataCollectionRuleItem 负责把规则模型转换为前端列表项。
func toDataCollectionRuleItem(rule model.DataCollectionRule) DataCollectionRuleItem {
	deviceIDs := splitDeviceIDList(rule.DeviceIDs)
	return DataCollectionRuleItem{
		ID:              rule.ID,
		Name:            rule.Name,
		RuleCode:        rule.RuleCode,
		SourceType:      rule.SourceType,
		MetricTypes:     splitMetricTypeList(rule.MetricTypes),
		TenantCode:      rule.TenantCode,
		DeviceIDs:       deviceIDs,
		DeviceCount:     len(deviceIDs),
		IntervalSeconds: rule.IntervalSeconds,
		Status:          rule.Status,
		LatestRunAt:     formatTimeStringPtr(rule.LatestRunAt),
		LatestResult:    rule.LatestResult,
		CreatedBy:       rule.CreatedBy,
		CreatedAt:       formatTimeString(rule.CreatedAt),
		UpdatedAt:       formatTimeString(rule.UpdatedAt),
	}
}

// toDataQueryItem 负责把时序数据点转换为前端列表项。
func toDataQueryItem(point model.TelemetryPoint) DataQueryItem {
	return DataQueryItem{
		ID:           point.ID,
		DeviceID:     point.DeviceID,
		DeviceName:   point.DeviceName,
		ProductKey:   point.ProductKey,
		TenantCode:   point.TenantCode,
		SourceType:   point.SourceType,
		SourceLabel:  dataSourceTypeLabel(point.SourceType),
		IsSample:     point.IsSample,
		MetricType:   point.MetricType,
		MetricLabel:  dataMetricTypeLabel(point.MetricType),
		NumericValue: roundToTwo(point.NumericValue),
		StringValue:  point.StringValue,
		Unit:         point.Unit,
		ReportedAt:   formatTimeString(point.ReportedAt),
		PayloadJSON:  point.PayloadJSON,
	}
}

// parseTimeRange 负责解析前端传入的时间范围筛选。
func parseTimeRange(startAt string, endAt string) (time.Time, time.Time, error) {
	var parsedStart time.Time
	if strings.TrimSpace(startAt) != "" {
		value, err := time.Parse(time.RFC3339, startAt)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("开始时间格式非法")
		}
		parsedStart = value
	}

	var parsedEnd time.Time
	if strings.TrimSpace(endAt) != "" {
		value, err := time.Parse(time.RFC3339, endAt)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("结束时间格式非法")
		}
		parsedEnd = value
	}

	return parsedStart, parsedEnd, nil
}

// mapToSeries 负责把键值映射转换为前端图表序列。
func mapToSeries(source map[string]float64) []AnalyticsSeriesPoint {
	labels := make([]string, 0, len(source))
	for label := range source {
		labels = append(labels, label)
	}
	sort.Strings(labels)

	series := make([]AnalyticsSeriesPoint, 0, len(labels))
	for _, label := range labels {
		series = append(series, AnalyticsSeriesPoint{
			Label: label,
			Value: roundToTwo(source[label]),
		})
	}

	return series
}

// averageMapToSeries 负责把按标签收集的同指标数值转换为均值序列。
func averageMapToSeries(source map[string][]float64) []AnalyticsSeriesPoint {
	averages := make(map[string]float64, len(source))
	for label, values := range source {
		if len(values) == 0 {
			continue
		}
		sum := 0.0
		for _, value := range values {
			sum += value
		}
		averages[label] = sum / float64(len(values))
	}

	return mapToSeries(averages)
}

// dataSourceTypeLabel 负责把数据来源编码转换为用户可读名称。
func dataSourceTypeLabel(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "home-assistant":
		return "Home Assistant"
	case "status":
		return "状态数据"
	case "sensor":
		return "传感器数据"
	case "operation":
		return "操作日志"
	case "telemetry":
		return "设备遥测"
	case "alert":
		return "告警数据"
	default:
		return strings.TrimSpace(value)
	}
}

// dataMetricTypeLabel 负责把常见指标编码转换为用户可读名称。
func dataMetricTypeLabel(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "online":
		return "在线状态"
	case "online_rate":
		return "在线率"
	case "response_time":
		return "响应时间"
	case "temperature":
		return "温度"
	case "humidity":
		return "湿度"
	case "pm25":
		return "PM2.5"
	case "power":
		return "功率"
	case "switch_state":
		return "开关状态"
	case "brightness":
		return "亮度"
	case "color_temperature":
		return "色温"
	case "battery":
		return "电量"
	case "position":
		return "当前位置"
	case "command_count":
		return "指令次数"
	case "success_rate":
		return "成功率"
	case "energy_kwh":
		return "累计能耗"
	default:
		return strings.TrimSpace(value)
	}
}

// splitMetricTypeList 负责把逗号分隔字符串还原为指标类型切片。
func splitMetricTypeList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}

	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}

// joinMetricTypeList 负责把指标类型切片写回为逗号分隔文本。
func joinMetricTypeList(values []string) string {
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}

	return strings.Join(cleaned, ",")
}

// splitDeviceIDList 负责把逗号分隔设备 ID 文本还原为数字列表。
func splitDeviceIDList(raw string) []uint {
	if strings.TrimSpace(raw) == "" {
		return []uint{}
	}

	parts := strings.Split(raw, ",")
	result := make([]uint, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		var value uint
		if _, err := fmt.Sscanf(trimmed, "%d", &value); err == nil {
			result = append(result, value)
		}
	}

	return result
}

// joinDeviceIDList 负责把设备 ID 列表写回数据库文本字段。
func joinDeviceIDList(values []uint) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, fmt.Sprintf("%d", value))
	}

	return strings.Join(parts, ",")
}

// formatTimeString 负责统一时间字符串输出，避免前端再做二次格式化判断。
func formatTimeString(value time.Time) string {
	if value.IsZero() {
		return ""
	}

	return value.Format(time.RFC3339)
}

// formatTimeStringPtr 负责处理可空时间字段。
func formatTimeStringPtr(value *time.Time) string {
	if value == nil {
		return ""
	}

	return formatTimeString(*value)
}

// roundToTwo 负责统一保留两位小数，便于图表与统计卡展示。
func roundToTwo(value float64) float64 {
	return float64(int(value*100+0.5)) / 100
}
