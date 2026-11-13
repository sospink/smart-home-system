package timeseries

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
)

// InfluxStore 封装 InfluxDB OSS 健康检查、Bucket 校验与遥测归档能力。
type InfluxStore struct {
	client         influxdb2.Client
	org            string
	bucket         string
	retentionDays  int
	requestTimeout time.Duration
}

// InfluxStatus 描述当前真实时序归档服务状态。
type InfluxStatus struct {
	Available     bool
	StorageMode   string
	Org           string
	Bucket        string
	RetentionDays int
	Message       string
}

// NewInfluxStore 创建 InfluxDB 客户端；未开启时返回 nil，兼容测试与未部署环境。
func NewInfluxStore(cfg config.InfluxDBConfig) *InfluxStore {
	if !cfg.Enabled {
		return nil
	}

	client := influxdb2.NewClient(strings.TrimRight(strings.TrimSpace(cfg.URL), "/"), cfg.Token)
	return &InfluxStore{
		client:         client,
		org:            strings.TrimSpace(cfg.Org),
		bucket:         strings.TrimSpace(cfg.Bucket),
		retentionDays:  cfg.RetentionDays,
		requestTimeout: cfg.RequestTimeout,
	}
}

// Validate 验证 InfluxDB 健康状态、目标 Bucket 与真实保留策略。
func (s *InfluxStore) Validate(ctx context.Context) error {
	if s == nil || s.client == nil {
		return fmt.Errorf("InfluxDB 未配置")
	}

	checkCtx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()
	health, err := s.client.Health(checkCtx)
	if err != nil {
		return fmt.Errorf("检查 InfluxDB 健康状态失败: %w", err)
	}
	if health.Status != "pass" {
		return fmt.Errorf("InfluxDB 健康状态异常: %s", health.Status)
	}

	bucket, err := s.client.BucketsAPI().FindBucketByName(checkCtx, s.bucket)
	if err != nil {
		return fmt.Errorf("查询 InfluxDB Bucket 失败: %w", err)
	}
	if bucket == nil {
		return fmt.Errorf("InfluxDB Bucket 不存在")
	}
	expectedSeconds := int64(s.retentionDays) * 24 * 60 * 60
	if len(bucket.RetentionRules) == 0 || bucket.RetentionRules[0].EverySeconds < expectedSeconds {
		return fmt.Errorf("InfluxDB Bucket 保留期限少于 %d 天", s.retentionDays)
	}
	return nil
}

// Status 返回当前真实 InfluxDB 归档状态，供页面如实展示。
func (s *InfluxStore) Status(ctx context.Context) InfluxStatus {
	if s == nil {
		return InfluxStatus{
			StorageMode:   "MySQL 兼容时序存储",
			RetentionDays: 180,
			Message:       "InfluxDB 未启用，当前数据查询使用 MySQL 兼容时序存储。",
		}
	}
	status := InfluxStatus{
		StorageMode:   "InfluxDB OSS 归档 + MySQL 查询索引",
		Org:           s.org,
		Bucket:        s.bucket,
		RetentionDays: s.retentionDays,
	}
	if err := s.Validate(ctx); err != nil {
		status.Message = err.Error()
		return status
	}
	status.Available = true
	status.Message = "InfluxDB OSS 已连接，遥测数据同步归档并按 MySQL 索引执行权限查询。"
	return status
}

// WritePoints 将遥测数据点同步写入真实 InfluxDB Bucket。
func (s *InfluxStore) WritePoints(ctx context.Context, points []model.TelemetryPoint) error {
	if s == nil || len(points) == 0 {
		return nil
	}

	writeCtx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()
	writeAPI := s.client.WriteAPIBlocking(s.org, s.bucket)
	for _, point := range points {
		fields := map[string]any{
			"numeric_value": point.NumericValue,
			"string_value":  point.StringValue,
			"unit":          point.Unit,
			"payload_json":  point.PayloadJSON,
		}
		tags := map[string]string{
			"telemetry_id": strconv.FormatUint(uint64(point.ID), 10),
			"tenant_code":  point.TenantCode,
			"device_id":    strconv.FormatUint(uint64(point.DeviceID), 10),
			"device_name":  point.DeviceName,
			"product_key":  point.ProductKey,
			"source_type":  point.SourceType,
			"metric_type":  point.MetricType,
			"is_sample":    strconv.FormatBool(point.IsSample),
		}
		reportedAt := point.ReportedAt
		if reportedAt.IsZero() {
			reportedAt = time.Now()
		}
		if err := writeAPI.WritePoint(writeCtx, influxdb2.NewPoint("telemetry", tags, fields, reportedAt)); err != nil {
			return fmt.Errorf("写入 InfluxDB 遥测归档失败: %w", err)
		}
	}
	return nil
}

// CountPoints 查询指定工作空间在 InfluxDB 中的归档点数量，用于验收一致性展示。
func (s *InfluxStore) CountPoints(
	ctx context.Context,
	tenantCode string,
	isSample *bool,
	deviceIDs []uint,
) (int64, error) {
	if s == nil {
		return 0, nil
	}

	query := fmt.Sprintf(`from(bucket: %q)
  |> range(start: -%dd)
  |> filter(fn: (r) => r._measurement == "telemetry" and r.tenant_code == %q and r._field == "numeric_value")`, s.bucket, s.retentionDays, tenantCode)
	if isSample != nil {
		query += fmt.Sprintf("\n  |> filter(fn: (r) => r.is_sample == %q)", strconv.FormatBool(*isSample))
	}
	if len(deviceIDs) > 0 {
		filters := make([]string, 0, len(deviceIDs))
		for _, deviceID := range deviceIDs {
			filters = append(filters, fmt.Sprintf("r.device_id == %q", strconv.FormatUint(uint64(deviceID), 10)))
		}
		query += "\n  |> filter(fn: (r) => " + strings.Join(filters, " or ") + ")"
	}
	query += `
  |> count(column: "_value")`

	queryCtx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()
	result, err := s.client.QueryAPI(s.org).Query(queryCtx, query)
	if err != nil {
		return 0, fmt.Errorf("查询 InfluxDB 归档点数量失败: %w", err)
	}
	defer result.Close()
	var total int64
	for result.Next() {
		switch value := result.Record().Value().(type) {
		case int64:
			total += value
		case uint64:
			total += int64(value)
		}
	}
	if err := result.Err(); err != nil {
		return 0, fmt.Errorf("读取 InfluxDB 归档点数量失败: %w", err)
	}
	return total, nil
}

// BackfillFromMySQL 将已有 MySQL 时序索引幂等回填至 InfluxDB。
func (s *InfluxStore) BackfillFromMySQL(ctx context.Context, points []model.TelemetryPoint) error {
	return s.WritePoints(ctx, points)
}

// Close 释放 InfluxDB HTTP 客户端资源。
func (s *InfluxStore) Close() {
	if s == nil || s.client == nil {
		return
	}
	s.client.Close()
}
