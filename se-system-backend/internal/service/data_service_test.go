package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupDataServiceTestDB(t *testing.T) (*gorm.DB, *DataService, time.Time) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupDataServiceTestDB() 打开数据库失败: %v", err)
	}

	if err := db.AutoMigrate(
		&model.Tenant{},
		&model.Device{},
		&model.DeviceAccessPolicy{},
		&model.TelemetryPoint{},
		&model.DataCollectionRule{},
	); err != nil {
		t.Fatalf("setupDataServiceTestDB() 执行迁移失败: %v", err)
	}

	if err := db.Create(&model.Tenant{
		TenantCode:    defaultTenantCode,
		Name:          "样板间A",
		WorkspaceName: "样板间A工作空间",
		Status:        "active",
		IsCurrent:     true,
	}).Error; err != nil {
		t.Fatalf("setupDataServiceTestDB() 写入默认工作空间失败: %v", err)
	}
	if err := db.Create(&model.Tenant{
		TenantCode:    "sample-room-b",
		Name:          "样板间B",
		WorkspaceName: "样板间B工作空间",
		Status:        "active",
	}).Error; err != nil {
		t.Fatalf("setupDataServiceTestDB() 写入其它工作空间失败: %v", err)
	}

	baseTime := time.Date(2026, 5, 11, 10, 0, 0, 0, time.UTC)
	devices := []model.Device{
		{Name: "客厅温控器", ProductKey: "pk-living-thermostat", Category: "环境监测", TenantCode: defaultTenantCode, GroupName: "客厅", Status: "online"},
		{Name: "卧室传感器", ProductKey: "pk-bedroom-sensor", Category: "环境监测", TenantCode: defaultTenantCode, GroupName: "卧室", Status: "online"},
		{Name: "其它租户传感器", ProductKey: "pk-other-sensor", Category: "环境监测", TenantCode: "sample-room-b", GroupName: "其它", Status: "online"},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("setupDataServiceTestDB() 写入设备失败: %v", err)
	}

	points := []model.TelemetryPoint{
		{DeviceID: devices[0].ID, DeviceName: devices[0].Name, ProductKey: devices[0].ProductKey, TenantCode: defaultTenantCode, SourceType: "telemetry", MetricType: "temperature", NumericValue: 20, Unit: "℃", PayloadJSON: `{"room":"living"}`, ReportedAt: baseTime.Add(-2 * time.Hour)},
		{DeviceID: devices[0].ID, DeviceName: devices[0].Name, ProductKey: devices[0].ProductKey, TenantCode: defaultTenantCode, SourceType: "telemetry", MetricType: "temperature", NumericValue: 24, Unit: "℃", PayloadJSON: `{"room":"living"}`, ReportedAt: baseTime.Add(-1 * time.Hour)},
		{DeviceID: devices[1].ID, DeviceName: devices[1].Name, ProductKey: devices[1].ProductKey, TenantCode: defaultTenantCode, SourceType: "sensor", MetricType: "humidity", NumericValue: 55, Unit: "%", PayloadJSON: `{"room":"bedroom"}`, ReportedAt: baseTime.Add(-30 * time.Minute)},
		{DeviceID: devices[1].ID, DeviceName: devices[1].Name, ProductKey: devices[1].ProductKey, TenantCode: defaultTenantCode, SourceType: "telemetry", MetricType: "temperature", NumericValue: 28, Unit: "℃", PayloadJSON: `{"room":"bedroom"}`, ReportedAt: baseTime.Add(-15 * time.Minute)},
		{DeviceID: devices[0].ID, DeviceName: devices[0].Name, ProductKey: devices[0].ProductKey, TenantCode: defaultTenantCode, SourceType: "telemetry", IsSample: true, MetricType: "temperature", NumericValue: 88, Unit: "℃", PayloadJSON: `{"source":"sample"}`, ReportedAt: baseTime.Add(-10 * time.Minute)},
		{DeviceID: devices[2].ID, DeviceName: devices[2].Name, ProductKey: devices[2].ProductKey, TenantCode: "sample-room-b", SourceType: "telemetry", MetricType: "temperature", NumericValue: 99, Unit: "℃", PayloadJSON: `{"room":"other"}`, ReportedAt: baseTime},
	}
	if err := db.Create(&points).Error; err != nil {
		t.Fatalf("setupDataServiceTestDB() 写入时序数据失败: %v", err)
	}

	if err := db.Create(&model.DataCollectionRule{
		Name:            "其它工作空间采集规则",
		RuleCode:        "other-collection-rule",
		SourceType:      "telemetry",
		MetricTypes:     "temperature",
		TenantCode:      "sample-room-b",
		DeviceIDs:       "3",
		IntervalSeconds: 60,
		Status:          "active",
		CreatedBy:       "系统管理员",
	}).Error; err != nil {
		t.Fatalf("setupDataServiceTestDB() 写入其它工作空间采集规则失败: %v", err)
	}

	deviceService := NewDeviceService(db, nil, nil)
	return db, NewDataService(db, nil, deviceService), baseTime
}

func TestDataServiceCollectionRulesTenantScopedCRUD(t *testing.T) {
	ctx := context.Background()
	db, service, _ := setupDataServiceTestDB(t)

	if _, err := service.CreateCollectionRule(ctx, DataCollectionRuleInput{
		Name:       "非法跨工作空间规则",
		RuleCode:   "other-env-telemetry",
		SourceType: "telemetry",
		TenantCode: "sample-room-b",
	}); !IsAccessError(err) {
		t.Fatalf("CreateCollectionRule(other tenant) error = %T %[1]v, want AccessError", err)
	}

	created, err := service.CreateCollectionRule(ctx, DataCollectionRuleInput{
		Name:            "环境遥测采集",
		RuleCode:        "env-telemetry",
		SourceType:      "telemetry",
		MetricTypes:     []string{"temperature", "humidity"},
		DeviceIDs:       []uint{1, 2},
		IntervalSeconds: 5,
		Status:          "active",
		CreatedBy:       "自动化测试",
	})
	if err != nil {
		t.Fatalf("CreateCollectionRule() error = %v, want nil", err)
	}
	if created.TenantCode != defaultTenantCode {
		t.Fatalf("CreateCollectionRule().TenantCode = %q, want %q", created.TenantCode, defaultTenantCode)
	}
	if created.DeviceCount != 2 {
		t.Fatalf("CreateCollectionRule().DeviceCount = %d, want 2", created.DeviceCount)
	}

	list, err := service.ListCollectionRules(ctx, DataCollectionRuleListQuery{Page: 1, PageSize: 10, SourceType: "telemetry"})
	if err != nil {
		t.Fatalf("ListCollectionRules() error = %v, want nil", err)
	}
	if list.Total != 1 {
		t.Fatalf("ListCollectionRules().Total = %d, want 1 current tenant rule", list.Total)
	}
	if list.Summary.LogCount != 4 {
		t.Fatalf("ListCollectionRules().Summary.LogCount = %d, want 4", list.Summary.LogCount)
	}

	updated, err := service.UpdateCollectionRule(ctx, created.ID, DataCollectionRuleInput{
		Name:            "环境遥测采集更新",
		RuleCode:        "env-telemetry",
		SourceType:      "sensor",
		MetricTypes:     []string{"humidity"},
		DeviceIDs:       []uint{2},
		IntervalSeconds: 10,
		Status:          "disabled",
		CreatedBy:       "自动化测试",
	})
	if err != nil {
		t.Fatalf("UpdateCollectionRule() error = %v, want nil", err)
	}
	if updated.SourceType != "sensor" || updated.Status != "disabled" {
		t.Fatalf("UpdateCollectionRule() = source %q status %q, want sensor/disabled", updated.SourceType, updated.Status)
	}

	var otherRule model.DataCollectionRule
	if err := db.Where("tenant_code = ?", "sample-room-b").First(&otherRule).Error; err != nil {
		t.Fatalf("First(other rule) error = %v, want nil", err)
	}
	if err := service.DeleteCollectionRule(ctx, otherRule.ID); !IsAccessError(err) {
		t.Fatalf("DeleteCollectionRule(other tenant) error = %T %[1]v, want AccessError", err)
	}
	if err := service.DeleteCollectionRule(ctx, created.ID); err != nil {
		t.Fatalf("DeleteCollectionRule(current tenant) error = %v, want nil", err)
	}
}

func TestDataServiceCollectionRuleDefaultsToDisabled(t *testing.T) {
	ctx := context.Background()
	_, service, _ := setupDataServiceTestDB(t)

	created, err := service.CreateCollectionRule(ctx, DataCollectionRuleInput{
		Name:       "默认停用采集规则",
		RuleCode:   "default-disabled-rule",
		SourceType: "status",
	})
	if err != nil {
		t.Fatalf("CreateCollectionRule(default status) error = %v, want nil", err)
	}
	if created.Status != "disabled" {
		t.Errorf("CreateCollectionRule(default status) = %q, want disabled", created.Status)
	}
}

func TestDataServiceTelemetryQueryOverviewAndAnalytics(t *testing.T) {
	ctx := context.Background()
	_, service, baseTime := setupDataServiceTestDB(t)

	overview, err := service.GetTimeseriesOverview(ctx)
	if err != nil {
		t.Fatalf("GetTimeseriesOverview() error = %v, want nil", err)
	}
	if overview.RetentionDays != dataRetentionDays {
		t.Fatalf("GetTimeseriesOverview().RetentionDays = %d, want %d", overview.RetentionDays, dataRetentionDays)
	}
	if overview.PointCount != 4 || overview.DeviceCount != 2 || overview.MetricTypeCount != 2 {
		t.Fatalf("GetTimeseriesOverview() = points %d devices %d metrics %d, want 4/2/2", overview.PointCount, overview.DeviceCount, overview.MetricTypeCount)
	}
	if strings.Contains(strings.Join(overview.SourceTypes, ","), "other") {
		t.Fatalf("GetTimeseriesOverview().SourceTypes leaked other tenant values: %v", overview.SourceTypes)
	}

	sampleOverview, err := service.GetTimeseriesOverview(ctx, "sample")
	if err != nil {
		t.Fatalf("GetTimeseriesOverview(sample) error = %v, want nil", err)
	}
	if sampleOverview.PointCount != 1 || sampleOverview.DeviceCount != 1 || sampleOverview.MetricTypeCount != 1 {
		t.Fatalf("GetTimeseriesOverview(sample) = points %d devices %d metrics %d, want 1/1/1", sampleOverview.PointCount, sampleOverview.DeviceCount, sampleOverview.MetricTypeCount)
	}
	allOverview, err := service.GetTimeseriesOverview(ctx, "all")
	if err != nil {
		t.Fatalf("GetTimeseriesOverview(all) error = %v, want nil", err)
	}
	if allOverview.PointCount != 5 {
		t.Fatalf("GetTimeseriesOverview(all).PointCount = %d, want 5", allOverview.PointCount)
	}

	sampleQuery, err := service.QueryTelemetry(ctx, DataQueryParams{Page: 1, PageSize: 10, SourceScope: "sample"})
	if err != nil {
		t.Fatalf("QueryTelemetry(sample) error = %v, want nil", err)
	}
	if sampleQuery.Total != 1 || !sampleQuery.Items[0].IsSample {
		t.Fatalf("QueryTelemetry(sample) = total %d item %+v, want one sample point", sampleQuery.Total, sampleQuery.Items)
	}
	filterOptions, err := service.GetFilterOptions(ctx, "real")
	if err != nil {
		t.Fatalf("GetFilterOptions(real) error = %v, want nil", err)
	}
	if len(filterOptions.SourceTypes) != 2 || len(filterOptions.MetricTypes) != 2 {
		t.Fatalf("GetFilterOptions(real) = sources %d metrics %d, want 2/2", len(filterOptions.SourceTypes), len(filterOptions.MetricTypes))
	}
	for _, option := range filterOptions.MetricTypes {
		if option.Value == "temperature" && (option.Label != "温度" || option.Unit != "℃" || option.Count != 3) {
			t.Fatalf("GetFilterOptions(real) temperature option = %+v, want 温度/℃/3", option)
		}
	}
	sampleFilterOptions, err := service.GetFilterOptions(ctx, "sample")
	if err != nil {
		t.Fatalf("GetFilterOptions(sample) error = %v, want nil", err)
	}
	if len(sampleFilterOptions.MetricTypes) != 1 || sampleFilterOptions.MetricTypes[0].Value != "temperature" || sampleFilterOptions.MetricTypes[0].Count != 1 {
		t.Fatalf("GetFilterOptions(sample).MetricTypes = %+v, want one temperature sample", sampleFilterOptions.MetricTypes)
	}

	queryResult, err := service.QueryTelemetry(ctx, DataQueryParams{
		Page:       1,
		PageSize:   10,
		SourceType: "telemetry",
		MetricType: "temperature",
		StartAt:    baseTime.Add(-90 * time.Minute).Format(time.RFC3339),
		EndAt:      baseTime.Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("QueryTelemetry() error = %v, want nil", err)
	}
	if queryResult.Total != 2 {
		t.Fatalf("QueryTelemetry().Total = %d, want 2", queryResult.Total)
	}
	for _, item := range queryResult.Items {
		if item.TenantCode != defaultTenantCode {
			t.Fatalf("QueryTelemetry() leaked tenant %q", item.TenantCode)
		}
	}

	logs, err := service.ListCollectionLogs(ctx, DataCollectionLogQuery{
		Page:       1,
		PageSize:   10,
		SourceType: "sensor",
		Keyword:    "卧室",
	})
	if err != nil {
		t.Fatalf("ListCollectionLogs() error = %v, want nil", err)
	}
	if logs.Total != 1 || logs.Items[0].MetricType != "humidity" {
		t.Fatalf("ListCollectionLogs() = total %d metric %q, want 1 humidity", logs.Total, logs.Items[0].MetricType)
	}

	analytics, err := service.GetAnalytics(ctx, DataQueryParams{MetricType: "temperature"})
	if err != nil {
		t.Fatalf("GetAnalytics() error = %v, want nil", err)
	}
	if analytics.Summary.Count != 3 || analytics.Summary.Sum != 72 || analytics.Summary.Average != 24 {
		t.Fatalf("GetAnalytics().Summary = count %d sum %.2f average %.2f, want 3/72/24", analytics.Summary.Count, analytics.Summary.Sum, analytics.Summary.Average)
	}
	if analytics.Summary.Minimum != 20 || analytics.Summary.Maximum != 28 || analytics.Summary.LatestValue != 28 {
		t.Fatalf("GetAnalytics().Summary min/max/latest = %.2f/%.2f/%.2f, want 20/28/28", analytics.Summary.Minimum, analytics.Summary.Maximum, analytics.Summary.LatestValue)
	}
	if analytics.Summary.DeviceCount != 2 || analytics.Summary.MetricCount != 1 {
		t.Fatalf("GetAnalytics().Summary devices/metrics = %d/%d, want 2/1", analytics.Summary.DeviceCount, analytics.Summary.MetricCount)
	}
	if len(analytics.DeviceRanking) == 0 || analytics.DeviceRanking[0].Label != "卧室传感器" {
		t.Fatalf("GetAnalytics().DeviceRanking = %+v, want 卧室传感器 first by average", analytics.DeviceRanking)
	}
	if len(analytics.TrendSeries) == 0 || !strings.HasPrefix(analytics.TrendSeries[0].Label, "05-11 ") {
		t.Fatalf("GetAnalytics().TrendSeries first label = %q, want 05-11 HH:mm", analytics.TrendSeries[0].Label)
	}
	if analytics.MetricType != "temperature" || analytics.Unit != "℃" || !analytics.Comparable {
		t.Fatalf("GetAnalytics() metric/unit/comparable = %q/%q/%v, want temperature/℃/true", analytics.MetricType, analytics.Unit, analytics.Comparable)
	}
	if analytics.DeviceRanking[0].Value != 28 {
		t.Fatalf("GetAnalytics().DeviceRanking first value = %.2f, want 卧室均值 28", analytics.DeviceRanking[0].Value)
	}
	withoutMetric, err := service.GetAnalytics(ctx, DataQueryParams{})
	if err != nil {
		t.Fatalf("GetAnalytics(without metric) error = %v, want nil", err)
	}
	if withoutMetric.Comparable || withoutMetric.Summary.Count != 0 || !strings.Contains(withoutMetric.ComparisonMessage, "单一指标") {
		t.Fatalf("GetAnalytics(without metric) = %+v, want non-comparable empty result", withoutMetric)
	}
}

func TestDataServiceVisualizationCatalogUsesScopedRealTelemetry(t *testing.T) {
	ctx := context.Background()
	db, service, _ := setupDataServiceTestDB(t)

	catalog, err := service.GetVisualizationCatalog(ctx)
	if err != nil {
		t.Fatalf("GetVisualizationCatalog() error = %v, want nil", err)
	}
	if catalog.ChartCount != 10 || len(catalog.Charts) != 10 {
		t.Fatalf("GetVisualizationCatalog() charts = %d/%d, want 10/10", catalog.ChartCount, len(catalog.Charts))
	}
	if catalog.DataPointCount != 4 || catalog.DeviceCount != 2 || catalog.LatestReportedAt == "" {
		t.Fatalf("GetVisualizationCatalog() summary = points %d devices %d latest %q, want 4/2/non-empty", catalog.DataPointCount, catalog.DeviceCount, catalog.LatestReportedAt)
	}
	for _, chart := range catalog.Charts {
		for _, point := range chart.Series {
			if point.Value == 88 || point.Value == 99 || strings.Contains(point.Label, "其它租户") {
				t.Fatalf("GetVisualizationCatalog() leaked sample or other tenant point: chart %q point %+v", chart.Key, point)
			}
		}
	}

	if err := db.Where("tenant_code = ? AND is_sample = ?", defaultTenantCode, false).Delete(&model.TelemetryPoint{}).Error; err != nil {
		t.Fatalf("Delete(real telemetry) error = %v, want nil", err)
	}
	emptyCatalog, err := service.GetVisualizationCatalog(ctx)
	if err != nil {
		t.Fatalf("GetVisualizationCatalog(empty) error = %v, want nil", err)
	}
	if emptyCatalog.DataPointCount != 0 || emptyCatalog.DeviceCount != 0 || emptyCatalog.LatestReportedAt != "" {
		t.Fatalf("GetVisualizationCatalog(empty) summary = %+v, want empty", emptyCatalog)
	}
	for _, chart := range emptyCatalog.Charts {
		if len(chart.Series) != 0 {
			t.Fatalf("GetVisualizationCatalog(empty) chart %q series = %+v, want empty", chart.Key, chart.Series)
		}
	}
}

func TestDataServicePublishedProjectOnlyReadsAuthorizedDeviceTelemetry(t *testing.T) {
	db, service, _ := setupDataServiceTestDB(t)
	if err := db.Create(&model.DeviceAccessPolicy{
		TenantCode: defaultTenantCode, TenantName: "样板间A工作空间", TargetType: "project", TargetID: 77,
		TargetCode: "authorized-project", TargetName: "授权应用", AccessLevel: deviceAccessLevelView,
		DeviceIDs: "1", DeviceNames: "客厅温控器",
	}).Error; err != nil {
		t.Fatalf("Create(project policy) error = %v, want nil", err)
	}
	ctx := WithPublishedProjectAccess(context.Background(), defaultTenantCode, 77)

	query, err := service.QueryTelemetry(ctx, DataQueryParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("QueryTelemetry(project scope) error = %v, want nil", err)
	}
	if query.Total != 2 {
		t.Fatalf("QueryTelemetry(project scope).Total = %d, want 2", query.Total)
	}
	for _, item := range query.Items {
		if item.DeviceID != 1 {
			t.Fatalf("QueryTelemetry(project scope) leaked device %d, want only 1", item.DeviceID)
		}
	}

	analytics, err := service.GetAnalytics(ctx, DataQueryParams{MetricType: "temperature"})
	if err != nil {
		t.Fatalf("GetAnalytics(project scope) error = %v, want nil", err)
	}
	if analytics.Summary.Count != 2 || analytics.Summary.Sum != 44 || analytics.Summary.DeviceCount != 1 {
		t.Fatalf("GetAnalytics(project scope).Summary = %+v, want count/sum/devices 2/44/1", analytics.Summary)
	}

	catalog, err := service.GetVisualizationCatalog(ctx)
	if err != nil {
		t.Fatalf("GetVisualizationCatalog(project scope) error = %v, want nil", err)
	}
	if catalog.DataPointCount != 2 || catalog.DeviceCount != 1 {
		t.Fatalf("GetVisualizationCatalog(project scope) = points %d devices %d, want 2/1", catalog.DataPointCount, catalog.DeviceCount)
	}

	overview, err := service.GetTimeseriesOverview(ctx)
	if err != nil {
		t.Fatalf("GetTimeseriesOverview(project scope) error = %v, want nil", err)
	}
	if overview.PointCount != 2 || overview.DeviceCount != 1 || overview.MetricTypeCount != 1 {
		t.Fatalf("GetTimeseriesOverview(project scope) = points/devices/metrics %d/%d/%d, want 2/1/1", overview.PointCount, overview.DeviceCount, overview.MetricTypeCount)
	}
}

func TestDataServiceRunCollectionRulePersistsScopedSource(t *testing.T) {
	ctx := context.Background()
	db, service, _ := setupDataServiceTestDB(t)

	var realDevice model.Device
	if err := db.Where("tenant_code = ? AND product_key = ?", defaultTenantCode, "pk-living-thermostat").First(&realDevice).Error; err != nil {
		t.Fatalf("First(real device) error = %v, want nil", err)
	}
	if err := db.Model(&realDevice).Updates(map[string]any{
		"source_type": "home-assistant",
		"source_kind": model.DeviceSourceKindReal,
	}).Error; err != nil {
		t.Fatalf("Update(real device source) error = %v, want nil", err)
	}

	var sampleDevice model.Device
	if err := db.Where("tenant_code = ? AND product_key = ?", defaultTenantCode, "pk-bedroom-sensor").First(&sampleDevice).Error; err != nil {
		t.Fatalf("First(sample device) error = %v, want nil", err)
	}

	rule, err := service.CreateCollectionRule(ctx, DataCollectionRuleInput{
		Name:            "设备状态采集",
		RuleCode:        "status-collection",
		SourceType:      "status",
		DeviceIDs:       []uint{realDevice.ID, sampleDevice.ID},
		IntervalSeconds: 60,
		Status:          "active",
		CreatedBy:       "自动化测试",
	})
	if err != nil {
		t.Fatalf("CreateCollectionRule() error = %v, want nil", err)
	}

	result, err := service.RunCollectionRuleByID(ctx, rule.ID)
	if err != nil {
		t.Fatalf("RunCollectionRuleByID() error = %v, want nil", err)
	}
	if result.CreatedCount != 2 || result.RealCount != 1 || result.SampleCount != 1 {
		t.Fatalf("RunCollectionRuleByID() counts = total %d real %d sample %d, want 2/1/1", result.CreatedCount, result.RealCount, result.SampleCount)
	}
	if !strings.Contains(result.Message, "真实 1 条，平台样例 1 条") {
		t.Fatalf("RunCollectionRuleByID().Message = %q, want scoped counts", result.Message)
	}

	var point model.TelemetryPoint
	if err := db.Where("source_type = ? AND metric_type = ? AND device_id = ?", "status", "online", realDevice.ID).Order("id desc").First(&point).Error; err != nil {
		t.Fatalf("First(collected point) error = %v, want nil", err)
	}
	if point.TenantCode != defaultTenantCode || point.DeviceID != realDevice.ID || point.IsSample {
		t.Fatalf("collected point = tenant %q device %d sample %v, want scoped real point", point.TenantCode, point.DeviceID, point.IsSample)
	}
	var samplePoint model.TelemetryPoint
	if err := db.Where("source_type = ? AND metric_type = ? AND device_id = ?", "status", "online", sampleDevice.ID).Order("id desc").First(&samplePoint).Error; err != nil {
		t.Fatalf("First(sample collected point) error = %v, want nil", err)
	}
	if !samplePoint.IsSample {
		t.Fatalf("sample collected point IsSample = false, want true")
	}

	if _, err := service.RunCollectionRuleByCode(withInternalTenant(ctx, "sample-room-b"), rule.RuleCode); !IsAccessError(err) {
		t.Fatalf("RunCollectionRuleByCode(other tenant) error = %T %[1]v, want AccessError", err)
	}
	if _, err := service.RunCollectionRuleByID(withInternalTenant(ctx, "sample-room-b"), rule.ID); !IsAccessError(err) {
		t.Fatalf("RunCollectionRuleByID(other tenant) error = %T %[1]v, want AccessError", err)
	}
}

func TestDataServiceRunCollectionRuleRejectsSyntheticSensorReading(t *testing.T) {
	ctx := context.Background()
	db, service, _ := setupDataServiceTestDB(t)

	var device model.Device
	if err := db.Where("tenant_code = ?", defaultTenantCode).First(&device).Error; err != nil {
		t.Fatalf("First(device) error = %v, want nil", err)
	}
	rule, err := service.CreateCollectionRule(ctx, DataCollectionRuleInput{
		Name:            "传感器同步规则",
		RuleCode:        "sensor-sync-rule",
		SourceType:      "sensor",
		DeviceIDs:       []uint{device.ID},
		IntervalSeconds: 60,
		Status:          "active",
	})
	if err != nil {
		t.Fatalf("CreateCollectionRule() error = %v, want nil", err)
	}

	var countBefore int64
	if err := db.Model(&model.TelemetryPoint{}).Count(&countBefore).Error; err != nil {
		t.Fatalf("Count(before) error = %v, want nil", err)
	}
	if _, err := service.RunCollectionRuleByID(ctx, rule.ID); err == nil || !strings.Contains(err.Error(), "设备接入网关同步") {
		t.Fatalf("RunCollectionRuleByID(sensor) error = %v, want gateway sync diagnosis", err)
	}
	var countAfter int64
	if err := db.Model(&model.TelemetryPoint{}).Count(&countAfter).Error; err != nil {
		t.Fatalf("Count(after) error = %v, want nil", err)
	}
	if countAfter != countBefore {
		t.Fatalf("telemetry count after sensor run = %d, want unchanged %d", countAfter, countBefore)
	}
	var persistedRule model.DataCollectionRule
	if err := db.First(&persistedRule, rule.ID).Error; err != nil {
		t.Fatalf("First(persisted rule) error = %v, want nil", err)
	}
	if !strings.Contains(persistedRule.LatestResult, "采集失败") || persistedRule.LatestRunAt == nil {
		t.Fatalf("sensor rule result = %q runAt %v, want persisted failure", persistedRule.LatestResult, persistedRule.LatestRunAt)
	}
}

func TestDataServiceExportFormatsAndEmptyResult(t *testing.T) {
	ctx := context.Background()
	_, service, _ := setupDataServiceTestDB(t)

	csvContent, csvContentType, csvFilename, err := service.ExportTelemetry(ctx, DataQueryParams{MetricType: "humidity"}, "csv")
	if err != nil {
		t.Fatalf("ExportTelemetry(csv) error = %v, want nil", err)
	}
	if !strings.Contains(csvContentType, "text/csv") || !strings.HasSuffix(csvFilename, ".csv") {
		t.Fatalf("ExportTelemetry(csv) content type %q filename %q, want csv", csvContentType, csvFilename)
	}
	if !strings.Contains(string(csvContent), "卧室传感器") || !strings.Contains(string(csvContent), "humidity") {
		t.Fatalf("ExportTelemetry(csv) content = %q, want exported humidity row", string(csvContent))
	}

	jsonContent, jsonContentType, jsonFilename, err := service.ExportTelemetry(ctx, DataQueryParams{MetricType: "temperature"}, "json")
	if err != nil {
		t.Fatalf("ExportTelemetry(json) error = %v, want nil", err)
	}
	if !strings.Contains(jsonContentType, "application/json") || !strings.HasSuffix(jsonFilename, ".json") {
		t.Fatalf("ExportTelemetry(json) content type %q filename %q, want json", jsonContentType, jsonFilename)
	}
	var jsonRows []DataQueryItem
	if err := json.Unmarshal(jsonContent, &jsonRows); err != nil {
		t.Fatalf("ExportTelemetry(json) unmarshal error = %v", err)
	}
	if len(jsonRows) != 3 {
		t.Fatalf("ExportTelemetry(json) rows = %d, want 3", len(jsonRows))
	}

	sampleJSON, _, _, err := service.ExportTelemetry(ctx, DataQueryParams{SourceScope: "sample"}, "json")
	if err != nil {
		t.Fatalf("ExportTelemetry(sample json) error = %v, want nil", err)
	}
	var sampleRows []DataQueryItem
	if err := json.Unmarshal(sampleJSON, &sampleRows); err != nil {
		t.Fatalf("ExportTelemetry(sample json) unmarshal error = %v", err)
	}
	if len(sampleRows) != 1 || !sampleRows[0].IsSample || sampleRows[0].NumericValue != 88 {
		t.Fatalf("ExportTelemetry(sample json) rows = %+v, want only sample point", sampleRows)
	}

	excelContent, excelContentType, excelFilename, err := service.ExportTelemetry(ctx, DataQueryParams{MetricType: "temperature"}, "xlsx")
	if err != nil {
		t.Fatalf("ExportTelemetry(xlsx) error = %v, want nil", err)
	}
	if !strings.Contains(excelContentType, "spreadsheetml") || !strings.HasSuffix(excelFilename, ".xlsx") {
		t.Fatalf("ExportTelemetry(xlsx) content type %q filename %q, want xlsx", excelContentType, excelFilename)
	}
	workbook, err := excelize.OpenReader(bytes.NewReader(excelContent))
	if err != nil {
		t.Fatalf("ExportTelemetry(xlsx) open error = %v", err)
	}
	header, err := workbook.GetCellValue("数据导出", "A1")
	if err != nil {
		t.Fatalf("ExportTelemetry(xlsx) read A1 error = %v", err)
	}
	if header != "数据点ID" {
		t.Fatalf("ExportTelemetry(xlsx) A1 = %q, want 数据点ID", header)
	}

	emptyResult, err := service.QueryTelemetry(ctx, DataQueryParams{Keyword: "不存在的数据"})
	if err != nil {
		t.Fatalf("QueryTelemetry(empty) error = %v, want nil", err)
	}
	if emptyResult.Total != 0 || len(emptyResult.Items) != 0 {
		t.Fatalf("QueryTelemetry(empty) = total %d items %d, want empty result for frontend intercept", emptyResult.Total, len(emptyResult.Items))
	}
}
