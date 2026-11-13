package timeseries

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"
)

type influxRequestCapture struct {
	mu      sync.Mutex
	writes  []string
	queries []string
}

func (c *influxRequestCapture) appendWrite(body string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.writes = append(c.writes, body)
}

func (c *influxRequestCapture) appendQuery(body string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.queries = append(c.queries, body)
}

func newInfluxProtocolTestServer(t *testing.T, retentionSeconds int64) (*httptest.Server, *influxRequestCapture) {
	t.Helper()

	capture := &influxRequestCapture{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"name":"influxdb","status":"pass"}`)
		case "/api/v2/buckets":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"buckets": []map[string]any{{
					"id":             "bucket-id",
					"orgID":          "org-id",
					"name":           "telemetry",
					"retentionRules": []map[string]any{{"type": "expire", "everySeconds": retentionSeconds}},
				}},
			})
		case "/api/v2/write":
			body, _ := io.ReadAll(r.Body)
			capture.appendWrite(string(body))
			w.WriteHeader(http.StatusNoContent)
		case "/api/v2/query":
			body, _ := io.ReadAll(r.Body)
			capture.appendQuery(string(body))
			w.Header().Set("Content-Type", "text/csv")
			_, _ = io.WriteString(w, `#datatype,string,long,dateTime:RFC3339,dateTime:RFC3339,long
#group,false,false,true,true,false
#default,_result,,,,
,result,table,_start,_stop,_value
,,0,2026-01-01T00:00:00Z,2026-12-31T23:59:59Z,2
`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server, capture
}

func newInfluxProtocolTestStore(serverURL string, retentionDays int) *InfluxStore {
	return NewInfluxStore(config.InfluxDBConfig{
		Enabled:        true,
		URL:            serverURL,
		Token:          "test-token",
		Org:            "smart-home-system",
		Bucket:         "telemetry",
		RetentionDays:  retentionDays,
		RequestTimeout: time.Second,
	})
}

func TestInfluxStoreValidateAndStatus(t *testing.T) {
	server, _ := newInfluxProtocolTestServer(t, 180*24*60*60)
	store := newInfluxProtocolTestStore(server.URL, 180)
	t.Cleanup(store.Close)

	if err := store.Validate(context.Background()); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
	status := store.Status(context.Background())
	if !status.Available || status.RetentionDays != 180 || status.Bucket != "telemetry" {
		t.Errorf("Status() = available %v retention %d bucket %q, want true/180/telemetry", status.Available, status.RetentionDays, status.Bucket)
	}

	shortServer, _ := newInfluxProtocolTestServer(t, 179*24*60*60)
	shortStore := newInfluxProtocolTestStore(shortServer.URL, 180)
	t.Cleanup(shortStore.Close)
	if err := shortStore.Validate(context.Background()); err == nil || !strings.Contains(err.Error(), "少于 180 天") {
		t.Errorf("Validate(short retention) error = %v, want contains 少于 180 天", err)
	}
}

func TestInfluxStoreWritePointsAndCountScopedArchive(t *testing.T) {
	server, capture := newInfluxProtocolTestServer(t, 180*24*60*60)
	store := newInfluxProtocolTestStore(server.URL, 180)
	t.Cleanup(store.Close)

	point := model.TelemetryPoint{
		ID:           42,
		DeviceID:     5,
		DeviceName:   "验收测试设备",
		ProductKey:   "acceptance-device",
		TenantCode:   "sample-room-a",
		SourceType:   "acceptance",
		IsSample:     false,
		MetricType:   "online",
		NumericValue: 1,
		StringValue:  "test-only",
		Unit:         "bool",
		PayloadJSON:  `{"source":"test"}`,
		ReportedAt:   time.Date(2026, 7, 30, 10, 0, 0, 0, time.UTC),
	}
	if err := store.WritePoints(context.Background(), []model.TelemetryPoint{point}); err != nil {
		t.Fatalf("WritePoints() error = %v, want nil", err)
	}
	if len(capture.writes) != 1 {
		t.Fatalf("WritePoints() request count = %d, want 1", len(capture.writes))
	}
	for _, expected := range []string{"telemetry", "telemetry_id=42", "tenant_code=sample-room-a", "device_id=5", "is_sample=false", "numeric_value=1"} {
		if !strings.Contains(capture.writes[0], expected) {
			t.Errorf("WritePoints() body = %q, want contains %q", capture.writes[0], expected)
		}
	}

	real := false
	count, err := store.CountPoints(context.Background(), "sample-room-a", &real, []uint{5, 6})
	if err != nil {
		t.Fatalf("CountPoints() error = %v, want nil", err)
	}
	if count != 2 {
		t.Errorf("CountPoints() = %d, want 2", count)
	}
	if len(capture.queries) != 1 {
		t.Fatalf("CountPoints() request count = %d, want 1", len(capture.queries))
	}
	var requestBody struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal([]byte(capture.queries[0]), &requestBody); err != nil {
		t.Fatalf("CountPoints() request JSON error = %v, want nil", err)
	}
	for _, expected := range []string{`tenant_code == "sample-room-a"`, `is_sample == "false"`, `device_id == "5"`, `device_id == "6"`} {
		if !strings.Contains(requestBody.Query, expected) {
			t.Errorf("CountPoints() query = %q, want contains %q", requestBody.Query, expected)
		}
	}
	parsedURL, err := url.Parse(server.URL)
	if err != nil || parsedURL.Host == "" {
		t.Fatalf("url.Parse(%q) = %v/%v, want valid URL", server.URL, parsedURL, err)
	}
}

func TestInfluxStoreDisabledUsesExplicitMySQLCompatibilityMode(t *testing.T) {
	store := NewInfluxStore(config.InfluxDBConfig{Enabled: false})
	if store != nil {
		t.Fatalf("NewInfluxStore(disabled) = %#v, want nil", store)
	}
	status := store.Status(context.Background())
	if status.Available || status.StorageMode != "MySQL 兼容时序存储" || !strings.Contains(status.Message, "InfluxDB 未启用") {
		t.Errorf("Status(disabled) = available %v mode %q message %q, want explicit MySQL compatibility mode", status.Available, status.StorageMode, status.Message)
	}
}
