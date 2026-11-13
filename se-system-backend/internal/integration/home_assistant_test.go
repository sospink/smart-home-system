package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type homeAssistantFixture struct {
	mu             sync.Mutex
	lightState     string
	serviceHit     int
	ignoreCommands bool
}

func (f *homeAssistantFixture) handler(writer http.ResponseWriter, request *http.Request) {
	if request.Header.Get("Authorization") != "Bearer test-token" {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	switch {
	case request.Method == http.MethodGet && request.URL.Path == "/api/":
		_, _ = writer.Write([]byte(`{"message":"API running."}`))
	case request.Method == http.MethodGet && request.URL.Path == "/api/states":
		f.mu.Lock()
		state := f.lightState
		f.mu.Unlock()
		_ = json.NewEncoder(writer).Encode([]homeAssistantState{
			{
				EntityID:    "light.training_downlight",
				State:       state,
				Attributes:  map[string]any{"friendly_name": "实训筒灯", "brightness": 128.0, "color_temp_kelvin": 4000.0},
				LastUpdated: time.Now().Format(time.RFC3339Nano),
			},
			{EntityID: "sensor.gateway_ip", State: "192.168.1.20", Attributes: map[string]any{"friendly_name": "网关 IP"}},
		})
	case request.Method == http.MethodGet && request.URL.Path == "/api/states/light.training_downlight":
		f.mu.Lock()
		state := f.lightState
		f.mu.Unlock()
		_ = json.NewEncoder(writer).Encode(homeAssistantState{
			EntityID:    "light.training_downlight",
			State:       state,
			Attributes:  map[string]any{"friendly_name": "实训筒灯", "brightness": 128.0, "color_temp_kelvin": 4000.0},
			LastUpdated: time.Now().Format(time.RFC3339Nano),
		})
	case request.Method == http.MethodPost && request.URL.Path == "/api/services/light/turn_on":
		f.mu.Lock()
		if !f.ignoreCommands {
			f.lightState = "on"
		}
		f.serviceHit++
		f.mu.Unlock()
		_, _ = writer.Write([]byte(`[]`))
	case request.Method == http.MethodPost && request.URL.Path == "/api/services/light/turn_off":
		f.mu.Lock()
		if !f.ignoreCommands {
			f.lightState = "off"
		}
		f.serviceHit++
		f.mu.Unlock()
		_, _ = writer.Write([]byte(`[]`))
	default:
		http.NotFound(writer, request)
	}
}

func TestHomeAssistantAdapterRequiresStateConfirmation(t *testing.T) {
	fixture := &homeAssistantFixture{lightState: "off", ignoreCommands: true}
	server := httptest.NewServer(http.HandlerFunc(fixture.handler))
	t.Cleanup(server.Close)

	adapter := newHomeAssistantAdapter(homeAssistantAdapterOptions{
		token:               "test-token",
		requestTimeout:      time.Second,
		confirmationTimeout: 50 * time.Millisecond,
		httpClient:          server.Client(),
	})
	_, err := adapter.SendCommand(context.Background(), GatewayConfig{
		GatewayCode: "gateway-test",
		Host:        server.URL,
		DriverType:  homeAssistantDriverCode,
	}, DeviceBinding{
		Name:             "实训筒灯",
		ExternalDeviceID: "light.training_downlight",
	}, CommandRequest{Command: "turn_on"})
	if err == nil {
		t.Fatal("SendCommand(turn_on without state change) error = nil, want confirmation timeout")
	}
}

func TestHomeAssistantFriendlyNameNormalizesWhitespace(t *testing.T) {
	state := homeAssistantState{Attributes: map[string]any{"friendly_name": "筒灯  灯\n"}}
	if got := homeAssistantFriendlyName(state); got != "筒灯 灯" {
		t.Fatalf("homeAssistantFriendlyName() = %q, want %q", got, "筒灯 灯")
	}
}

func TestHomeAssistantEntitySemantics(t *testing.T) {
	// HA 诊断与传感实体不得被误归类为安防设备或绑定安防控制模型。
	testCases := []struct {
		domain    string
		category  string
		modelCode string
	}{
		{domain: "light", category: "light", modelCode: "model-light-basic"},
		{domain: "sensor", category: "sensor", modelCode: "model-sensor-basic"},
		{domain: "binary_sensor", category: "sensor", modelCode: "model-sensor-basic"},
		{domain: "button", category: "other", modelCode: ""},
	}

	for _, testCase := range testCases {
		if got := homeAssistantCategory(testCase.domain); got != testCase.category {
			t.Errorf("homeAssistantCategory(%q) = %q, want %q", testCase.domain, got, testCase.category)
		}
		if got := homeAssistantModelCode(testCase.domain); got != testCase.modelCode {
			t.Errorf("homeAssistantModelCode(%q) = %q, want %q", testCase.domain, got, testCase.modelCode)
		}
	}
}

func TestHomeAssistantAdapterDiscoversSyncsControlsAndCollectsTelemetry(t *testing.T) {
	fixture := &homeAssistantFixture{lightState: "off"}
	server := httptest.NewServer(http.HandlerFunc(fixture.handler))
	t.Cleanup(server.Close)

	adapter := newHomeAssistantAdapter(homeAssistantAdapterOptions{
		token:               "test-token",
		requestTimeout:      time.Second,
		confirmationTimeout: time.Second,
		httpClient:          server.Client(),
	})
	gateway := GatewayConfig{
		GatewayCode: "gateway-test",
		Host:        server.URL,
		DriverType:  homeAssistantDriverCode,
		ConfigJSON:  `{"include_entities":["light.training_downlight"]}`,
	}

	health, err := adapter.Health(context.Background(), gateway)
	if err != nil || health.Status != "ready" {
		t.Fatalf("Health() = %#v, %v, want ready", health, err)
	}

	devices, err := adapter.DiscoverDevices(context.Background(), gateway)
	if err != nil {
		t.Fatalf("DiscoverDevices() error = %v", err)
	}
	if len(devices) != 1 || devices[0].ExternalDeviceID != "light.training_downlight" {
		t.Fatalf("DiscoverDevices() = %#v, want one light", devices)
	}

	binding := DeviceBinding{
		Name:             devices[0].Name,
		ExternalDeviceID: devices[0].ExternalDeviceID,
		ProtocolType:     devices[0].ProtocolType,
		SourceType:       devices[0].SourceType,
	}
	snapshot, err := adapter.SyncDeviceState(context.Background(), gateway, binding)
	if err != nil || snapshot.Status != "online" {
		t.Fatalf("SyncDeviceState() = %#v, %v, want online connectivity", snapshot, err)
	}

	result, err := adapter.SendCommand(context.Background(), gateway, binding, CommandRequest{Command: "turn_on"})
	if err != nil || !result.Success || result.NextStatus != "online" {
		t.Fatalf("SendCommand() = %#v, %v, want confirmed success", result, err)
	}
	fixture.mu.Lock()
	serviceHit := fixture.serviceHit
	fixture.mu.Unlock()
	if serviceHit != 1 {
		t.Fatalf("Home Assistant service hit = %d, want 1", serviceHit)
	}

	telemetry, err := adapter.PullTelemetry(context.Background(), gateway, binding)
	if err != nil {
		t.Fatalf("PullTelemetry() error = %v", err)
	}
	if len(telemetry) < 3 {
		t.Fatalf("PullTelemetry() count = %d, want switch state, brightness and color temperature", len(telemetry))
	}
	metricCodes := make(map[string]struct{}, len(telemetry))
	for _, item := range telemetry {
		metricCodes[item.MetricCode] = struct{}{}
	}
	for _, expected := range []string{"switch_state", "brightness", "color_temperature"} {
		if _, ok := metricCodes[expected]; !ok {
			t.Errorf("PullTelemetry() missing metric %q, got %#v", expected, metricCodes)
		}
	}
	if _, ok := metricCodes["power"]; ok {
		t.Error("PullTelemetry() must not encode on/off state as power")
	}
}

func TestHomeAssistantAdapterReadRealtimeStatesUsesSingleBatchRequest(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/api/states" {
			http.NotFound(writer, request)
			return
		}
		if request.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
			return
		}

		requestCount++
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode([]homeAssistantState{
			{EntityID: "light.bound", State: "on", LastUpdated: "2026-07-30T08:00:00+08:00"},
			{EntityID: "sensor.unknown", State: "unknown", LastUpdated: "2026-07-30T08:00:01+08:00"},
			{EntityID: "binary_sensor.unavailable", State: "unavailable", LastUpdated: "2026-07-30T08:00:02+08:00"},
			{EntityID: "sensor.not_bound", State: "22", LastUpdated: "2026-07-30T08:00:03+08:00"},
		})
	}))
	t.Cleanup(server.Close)

	adapter := newHomeAssistantAdapter(homeAssistantAdapterOptions{
		token:          "test-token",
		requestTimeout: time.Second,
		httpClient:     server.Client(),
	})
	reader, ok := adapter.(RealtimeStateReader)
	if !ok {
		t.Fatal("Home Assistant adapter does not implement RealtimeStateReader")
	}
	snapshots, err := reader.ReadRealtimeStates(context.Background(), GatewayConfig{
		GatewayCode: "gateway-test",
		Host:        server.URL,
		DriverType:  homeAssistantDriverCode,
	}, []DeviceBinding{
		{ExternalDeviceID: "light.bound"},
		{ExternalDeviceID: "sensor.unknown"},
		{ExternalDeviceID: "binary_sensor.unavailable"},
		{ExternalDeviceID: "sensor.missing"},
	})
	if err != nil {
		t.Fatalf("ReadRealtimeStates() error = %v, want nil", err)
	}
	if requestCount != 1 {
		t.Fatalf("ReadRealtimeStates() request count = %d, want 1", requestCount)
	}
	if len(snapshots) != 3 {
		t.Fatalf("ReadRealtimeStates() snapshot count = %d, want 3 bound entities", len(snapshots))
	}

	statusByEntityID := make(map[string]string, len(snapshots))
	for _, snapshot := range snapshots {
		statusByEntityID[snapshot.ExternalDeviceID] = snapshot.Status
	}
	if statusByEntityID["light.bound"] != "online" {
		t.Errorf("light.bound status = %q, want online", statusByEntityID["light.bound"])
	}
	if statusByEntityID["sensor.unknown"] != "offline" {
		t.Errorf("sensor.unknown status = %q, want offline", statusByEntityID["sensor.unknown"])
	}
	if statusByEntityID["binary_sensor.unavailable"] != "offline" {
		t.Errorf("binary_sensor.unavailable status = %q, want offline", statusByEntityID["binary_sensor.unavailable"])
	}
	if _, found := statusByEntityID["sensor.not_bound"]; found {
		t.Error("ReadRealtimeStates() returned an unbound Home Assistant entity")
	}
}

func TestHomeAssistantAdapterRejectsUnsafeOrMissingConfiguration(t *testing.T) {
	adapter := newHomeAssistantAdapter(homeAssistantAdapterOptions{})
	health, err := adapter.Health(context.Background(), GatewayConfig{
		GatewayCode: "gateway-test",
		Host:        "http://192.168.1.10",
		DriverType:  homeAssistantDriverCode,
	})
	if err != nil {
		t.Fatalf("Health() error = %v, want status diagnosis", err)
	}
	if health.Status != "offline" || health.LastError == "" {
		t.Fatalf("Health() = %#v, want offline diagnosis", health)
	}

	if _, err := homeAssistantBaseURL(GatewayConfig{Host: "https://example.com", Port: 8123}); err == nil {
		t.Fatal("homeAssistantBaseURL(public host) error = nil, want rejection")
	}
	if _, err := parseHomeAssistantGatewayConfig(`{"include_entities":`); err == nil {
		t.Fatal("parseHomeAssistantGatewayConfig(invalid JSON) error = nil, want rejection")
	}
}
