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

	"github.com/redis/go-redis/v9"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

const dataRetentionDays = 180

// DataService 负责数据采集、时序查询、统计分析与导出能力。
type DataService struct {
	db            *gorm.DB
	redis         *redis.Client
	retentionDays int
}

// NewDataService 负责创建数据服务实例。
func NewDataService(db *gorm.DB, redisClient *redis.Client) *DataService {
	return &DataService{
		db:            db,
		redis:         redisClient,
		retentionDays: dataRetentionDays,
	}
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

	return s.db.WithContext(ctx).
		Model(&model.TelemetryPoint{}).
		Where("tenant_code = ?", tenantCode), tenantCode, nil
}

// DataCollectionRuleListQuery 描述数据采集规则分页查询参数。
type DataCollectionRuleListQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	Status     string
	SourceType string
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
	Page       int
	PageSize   int
	Keyword    string
	SourceType string
	DeviceID   uint
}

// DataCollectionLogItem 描述采集日志流中的单条记录。
type DataCollectionLogItem struct {
	ID           uint    `json:"id"`
	DeviceID     uint    `json:"device_id"`
	DeviceName   string  `json:"device_name"`
	ProductKey   string  `json:"product_key"`
	SourceType   string  `json:"source_type"`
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
	Page       int
	PageSize   int
	DeviceID   uint
	SourceType string
	MetricType string
	Keyword    string
	StartAt    string
	EndAt      string
}

// DataQueryItem 描述查询结果列表项。
type DataQueryItem struct {
	ID           uint    `json:"id"`
	DeviceID     uint    `json:"device_id"`
	DeviceName   string  `json:"device_name"`
	ProductKey   string  `json:"product_key"`
	TenantCode   string  `json:"tenant_code"`
	SourceType   string  `json:"source_type"`
	MetricType   string  `json:"metric_type"`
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
	Summary         DataAnalyticsSummary   `json:"summary"`
	TrendSeries     []AnalyticsSeriesPoint `json:"trend_series"`
	SourceBreakdown []AnalyticsSeriesPoint `json:"source_breakdown"`
	DeviceRanking   []AnalyticsSeriesPoint `json:"device_ranking"`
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
	ChartCount int                            `json:"chart_count"`
	Charts     []VisualizationChartDefinition `json:"charts"`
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

	summary, err := s.GetCollectionSummary(ctx)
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
func (s *DataService) GetCollectionSummary(ctx context.Context) (*DataCollectionSummary, error) {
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

	var logCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.TelemetryPoint{}).
		Where("tenant_code = ?", tenantCode).
		Count(&logCount).Error; err != nil {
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

	now := time.Now()
	rule.LatestRunAt = &now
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

	now := time.Now()
	rule.Name = nextRule.Name
	rule.RuleCode = nextRule.RuleCode
	rule.SourceType = nextRule.SourceType
	rule.MetricTypes = nextRule.MetricTypes
	rule.TenantCode = nextRule.TenantCode
	rule.DeviceIDs = nextRule.DeviceIDs
	rule.IntervalSeconds = nextRule.IntervalSeconds
	rule.Status = nextRule.Status
	rule.CreatedBy = nextRule.CreatedBy
	rule.LatestRunAt = &now
	rule.LatestResult = "规则已更新，下一轮采集将按新配置执行"

	if err := s.db.WithContext(ctx).Save(&rule).Error; err != nil {
		return nil, fmt.Errorf("保存数据采集规则失败: %w", err)
	}

	item := toDataCollectionRuleItem(rule)
	return &item, nil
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
		Page:       query.Page,
		PageSize:   query.PageSize,
		DeviceID:   query.DeviceID,
		SourceType: query.SourceType,
		Keyword:    query.Keyword,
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
func (s *DataService) GetTimeseriesOverview(ctx context.Context) (*DataTimeseriesOverview, error) {
	telemetryQuery, tenantCode, err := s.scopedTelemetryQuery(ctx)
	if err != nil {
		return nil, err
	}

	var pointCount int64
	if err := telemetryQuery.Count(&pointCount).Error; err != nil {
		return nil, fmt.Errorf("统计时序数据点数量失败: %w", err)
	}

	var deviceCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.TelemetryPoint{}).
		Where("tenant_code = ?", tenantCode).
		Distinct("device_id").
		Count(&deviceCount).Error; err != nil {
		return nil, fmt.Errorf("统计时序设备数量失败: %w", err)
	}

	var metricTypeCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.TelemetryPoint{}).
		Where("tenant_code = ?", tenantCode).
		Distinct("metric_type").
		Count(&metricTypeCount).Error; err != nil {
		return nil, fmt.Errorf("统计时序指标类型失败: %w", err)
	}

	var latestPoint model.TelemetryPoint
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Order("reported_at desc").
		First(&latestPoint).Error; err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("查询最新时序数据失败: %w", err)
	}

	sourceTypes, err := s.listSourceTypes(ctx)
	if err != nil {
		return nil, err
	}

	return &DataTimeseriesOverview{
		StorageMode:        "MySQL 兼容时序存储",
		RetentionDays:      s.retentionDays,
		PointCount:         pointCount,
		DeviceCount:        deviceCount,
		MetricTypeCount:    metricTypeCount,
		LatestReportedAt:   formatTimeString(latestPoint.ReportedAt),
		SourceTypes:        sourceTypes,
		CurrentEnvironment: "当前演示环境使用 MySQL 结构化落库，后续可平滑升级到 InfluxDB。",
		QueryCapabilities: []string{
			"支持按时间范围、设备编号、指标类型组合查询",
			"支持过去 180 天数据保留口径演示",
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

// GetAnalytics 负责返回聚合统计、趋势与排行数据。
func (s *DataService) GetAnalytics(
	ctx context.Context,
	query DataQueryParams,
) (*DataAnalyticsResult, error) {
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
			Summary: DataAnalyticsSummary{},
		}, nil
	}

	// 逐条汇总，保证统计逻辑和图表口径完全一致。
	sum := 0.0
	minimum := points[0].NumericValue
	maximum := points[0].NumericValue
	deviceSet := make(map[uint]struct{})
	metricSet := make(map[string]struct{})
	sourceMap := make(map[string]float64)
	deviceMap := make(map[string]float64)
	trendMap := make(map[string]float64)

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
		sourceMap[point.SourceType] += point.NumericValue
		deviceMap[point.DeviceName] += point.NumericValue
		label := point.ReportedAt.Format("04-14 15:04")
		trendMap[label] += point.NumericValue
	}

	trendSeries := mapToSeries(trendMap)
	sourceSeries := mapToSeries(sourceMap)
	deviceSeries := mapToSeries(deviceMap)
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
		TrendSeries:     trendSeries,
		SourceBreakdown: sourceSeries,
		DeviceRanking:   deviceSeries,
	}, nil
}

// GetVisualizationCatalog 负责返回不少于 10 种图表类型的演示数据。
func (s *DataService) GetVisualizationCatalog(ctx context.Context) (*VisualizationCatalog, error) {
	baseSeries := []AnalyticsSeriesPoint{
		{Label: "客厅", Value: 42},
		{Label: "卧室", Value: 36},
		{Label: "玄关", Value: 18},
		{Label: "书房", Value: 27},
		{Label: "阳台", Value: 16},
	}

	charts := []VisualizationChartDefinition{
		{Key: "line", Name: "折线图", Description: "展示设备在线率趋势。", Series: baseSeries},
		{Key: "bar", Name: "柱状图", Description: "展示分空间能耗统计。", Series: baseSeries},
		{Key: "area", Name: "面积图", Description: "展示环境指标变化范围。", Series: baseSeries},
		{Key: "pie", Name: "饼图", Description: "展示告警类型占比。", Series: baseSeries[:4]},
		{Key: "gauge", Name: "仪表盘", Description: "展示当前系统健康度。", Series: []AnalyticsSeriesPoint{{Label: "健康度", Value: 86}}},
		{Key: "radar", Name: "雷达图", Description: "展示多维设备表现。", Series: baseSeries[:5]},
		{Key: "scatter", Name: "散点图", Description: "展示能耗和温度关联。", Series: baseSeries},
		{Key: "heatmap", Name: "热力图", Description: "展示全天采集热度。", Series: baseSeries},
		{Key: "funnel", Name: "漏斗图", Description: "展示告警处理流转。", Series: baseSeries[:4]},
		{Key: "treemap", Name: "矩形树图", Description: "展示多空间能耗占比。", Series: baseSeries},
	}

	return &VisualizationCatalog{
		ChartCount: len(charts),
		Charts:     charts,
	}, nil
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
	dbQuery, _, err := s.scopedTelemetryQuery(ctx)
	if err != nil {
		return nil, err
	}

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
		{"数据点ID", "设备ID", "设备名称", "ProductKey", "数据来源", "指标类型", "数值", "单位", "上报时间", "原始载荷"},
	}
	for _, point := range points {
		rows = append(rows, []string{
			fmt.Sprintf("%d", point.ID),
			fmt.Sprintf("%d", point.DeviceID),
			point.DeviceName,
			point.ProductKey,
			point.SourceType,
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

	headers := []string{"数据点ID", "设备ID", "设备名称", "ProductKey", "数据来源", "指标类型", "数值", "单位", "上报时间", "原始载荷"}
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
			point.SourceType,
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
func (s *DataService) listSourceTypes(ctx context.Context) ([]string, error) {
	telemetryQuery, _, err := s.scopedTelemetryQuery(ctx)
	if err != nil {
		return nil, err
	}

	var sourceTypes []string
	if err := telemetryQuery.
		Distinct("source_type").
		Order("source_type asc").
		Pluck("source_type", &sourceTypes).Error; err != nil {
		return nil, fmt.Errorf("查询数据来源类型失败: %w", err)
	}

	return sourceTypes, nil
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

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = "active"
	}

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
		MetricType:   point.MetricType,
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
