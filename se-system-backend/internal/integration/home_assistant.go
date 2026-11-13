package integration

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const homeAssistantDriverCode = "home-assistant"

type homeAssistantAdapterOptions struct {
	token               string
	requestTimeout      time.Duration
	confirmationTimeout time.Duration
	httpClient          *http.Client
}

type homeAssistantAdapter struct {
	token               string
	requestTimeout      time.Duration
	confirmationTimeout time.Duration
	httpClient          *http.Client
}

type homeAssistantGatewayConfig struct {
	IncludeDomains  []string `json:"include_domains"`
	IncludeEntities []string `json:"include_entities"`
	ExcludeEntities []string `json:"exclude_entities"`
}

type homeAssistantState struct {
	EntityID    string         `json:"entity_id"`
	State       string         `json:"state"`
	Attributes  map[string]any `json:"attributes"`
	LastChanged string         `json:"last_changed"`
	LastUpdated string         `json:"last_updated"`
}

func newHomeAssistantAdapter(options homeAssistantAdapterOptions) Adapter {
	requestTimeout := options.requestTimeout
	if requestTimeout <= 0 {
		requestTimeout = 5 * time.Second
	}
	confirmationTimeout := options.confirmationTimeout
	if confirmationTimeout <= 0 {
		confirmationTimeout = 10 * time.Second
	}
	httpClient := options.httpClient
	if httpClient == nil {
		httpClient = newHomeAssistantHTTPClient(requestTimeout)
	}

	return &homeAssistantAdapter{
		token:               strings.TrimSpace(options.token),
		requestTimeout:      requestTimeout,
		confirmationTimeout: confirmationTimeout,
		httpClient:          httpClient,
	}
}

// Meta 负责声明 Home Assistant 真实接入能力。
func (a *homeAssistantAdapter) Meta() ProtocolDriverMeta {
	return ProtocolDriverMeta{
		Code:             homeAssistantDriverCode,
		Name:             "Home Assistant 接入驱动",
		ProtocolType:     ProtocolHomeAssistant,
		Version:          "v1.0-real",
		DefaultPort:      8123,
		Capabilities:     []Capability{CapabilityDiscover, CapabilityControl, CapabilityTelemetry},
		FieldAccessReady: true,
		ExecutionReady:   true,
		Description:      "通过 Home Assistant REST API 发现实体、同步状态、采集遥测并下发基础控制指令。",
	}
}

// DiscoverDevices 负责从 Home Assistant 实体注册状态中发现网关和子设备。
func (a *homeAssistantAdapter) DiscoverDevices(ctx context.Context, gateway GatewayConfig) ([]DiscoveredDevice, error) {
	states, baseURL, err := a.listStates(ctx, gateway)
	if err != nil {
		return nil, err
	}

	filter, err := parseHomeAssistantGatewayConfig(gateway.ConfigJSON)
	if err != nil {
		return nil, err
	}

	result := make([]DiscoveredDevice, 0, len(states))
	for _, state := range states {
		if !homeAssistantEntityIncluded(state.EntityID, filter) {
			continue
		}

		domain := homeAssistantEntityDomain(state.EntityID)
		result = append(result, DiscoveredDevice{
			ExternalDeviceID: state.EntityID,
			Name:             homeAssistantFriendlyName(state),
			ProductKey:       homeAssistantProductKey(gateway.TenantCode, gateway.GatewayCode, baseURL, state.EntityID),
			Category:         homeAssistantCategory(domain),
			GroupName:        "Home Assistant",
			ProtocolType:     ProtocolHomeAssistant,
			SourceType:       homeAssistantDriverCode,
			ModelCode:        homeAssistantModelCode(domain),
			Tags:             []string{"Home Assistant", domain},
			Description:      fmt.Sprintf("由 Home Assistant 实体 %s 自动发现。", state.EntityID),
			Status:           homeAssistantConnectivityStatus(state.State),
		})
	}

	return result, nil
}

// SyncDeviceState 负责回读单个 Home Assistant 实体的真实在线状态。
func (a *homeAssistantAdapter) SyncDeviceState(
	ctx context.Context,
	gateway GatewayConfig,
	device DeviceBinding,
) (*DeviceStateSnapshot, error) {
	state, _, err := a.getState(ctx, gateway, device.ExternalDeviceID)
	if err != nil {
		return nil, err
	}

	reportedAt := homeAssistantReportedAt(state)
	return &DeviceStateSnapshot{
		ExternalDeviceID: state.EntityID,
		Status:           homeAssistantConnectivityStatus(state.State),
		ReportedAt:       reportedAt,
		LastAction:       fmt.Sprintf("Home Assistant 状态=%s", state.State),
	}, nil
}

// ReadRealtimeStates 负责一次读取 Home Assistant 状态列表，并返回已绑定实体的当前状态。
func (a *homeAssistantAdapter) ReadRealtimeStates(
	ctx context.Context,
	gateway GatewayConfig,
	devices []DeviceBinding,
) ([]DeviceStateSnapshot, error) {
	if len(devices) == 0 {
		return []DeviceStateSnapshot{}, nil
	}

	// 批量接口只发起一次网络请求，避免监控页面按实体逐个轮询放大网关压力。
	states, _, err := a.listStates(ctx, gateway)
	if err != nil {
		return nil, err
	}
	stateMap := make(map[string]homeAssistantState, len(states))
	for _, state := range states {
		stateMap[strings.ToLower(strings.TrimSpace(state.EntityID))] = state
	}

	result := make([]DeviceStateSnapshot, 0, len(devices))
	for _, device := range devices {
		entityID := strings.TrimSpace(device.ExternalDeviceID)
		state, ok := stateMap[strings.ToLower(entityID)]
		if !ok {
			continue
		}
		result = append(result, DeviceStateSnapshot{
			ExternalDeviceID: state.EntityID,
			Status:           homeAssistantConnectivityStatus(state.State),
			ReportedAt:       homeAssistantReportedAt(state),
			LastAction:       fmt.Sprintf("Home Assistant 实时状态=%s", state.State),
		})
	}

	return result, nil
}

// SendCommand 负责调用 Home Assistant 服务，并在回读状态确认后返回成功。
func (a *homeAssistantAdapter) SendCommand(
	ctx context.Context,
	gateway GatewayConfig,
	device DeviceBinding,
	request CommandRequest,
) (*CommandResult, error) {
	if strings.TrimSpace(device.ExternalDeviceID) == "" {
		return nil, fmt.Errorf("Home Assistant 实体 ID 不能为空")
	}

	domain := homeAssistantEntityDomain(device.ExternalDeviceID)
	if domain != "light" && domain != "switch" && domain != "fan" {
		return nil, fmt.Errorf("Home Assistant 实体 %s 不支持基础开关控制", device.ExternalDeviceID)
	}

	service := ""
	expectedState := ""
	switch request.Command {
	case "turn_on":
		service = "turn_on"
		expectedState = "on"
	case "turn_off":
		service = "turn_off"
		expectedState = "off"
	default:
		return nil, fmt.Errorf("Home Assistant 暂不支持控制指令 %s", request.Command)
	}

	baseURL, err := homeAssistantBaseURL(gateway)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]string{"entity_id": device.ExternalDeviceID})
	if err != nil {
		return nil, fmt.Errorf("序列化 Home Assistant 控制请求失败: %w", err)
	}
	if err := a.request(ctx, baseURL, http.MethodPost, "/api/services/"+domain+"/"+service, payload, nil); err != nil {
		return nil, err
	}

	deadline := time.Now().Add(a.confirmationTimeout)
	for {
		state, _, stateErr := a.getState(ctx, gateway, device.ExternalDeviceID)
		if stateErr == nil && strings.EqualFold(state.State, expectedState) {
			return &CommandResult{
				Success:    true,
				NextStatus: "online",
				Message:    fmt.Sprintf("%s 已通过 Home Assistant 执行%s并确认状态", device.Name, homeAssistantCommandLabel(request.Command)),
				ExecutedAt: time.Now(),
			}, nil
		}
		if time.Now().After(deadline) {
			if stateErr != nil {
				return nil, fmt.Errorf("Home Assistant 控制后状态确认失败: %w", stateErr)
			}
			return nil, fmt.Errorf("Home Assistant 控制后状态确认超时，期望=%s 实际=%s", expectedState, state.State)
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("Home Assistant 状态确认已取消: %w", ctx.Err())
		case <-time.After(350 * time.Millisecond):
		}
	}
}

// PullTelemetry 负责把 Home Assistant 实体状态转换为平台真实遥测数据。
func (a *homeAssistantAdapter) PullTelemetry(
	ctx context.Context,
	gateway GatewayConfig,
	device DeviceBinding,
) ([]TelemetryEnvelope, error) {
	state, _, err := a.getState(ctx, gateway, device.ExternalDeviceID)
	if err != nil {
		return nil, err
	}

	reportedAt := homeAssistantReportedAt(state)
	result := make([]TelemetryEnvelope, 0, 6)
	appendMetric := func(code string, label string, value float64, textValue string, unit string) {
		result = append(result, TelemetryEnvelope{
			ExternalDeviceID: device.ExternalDeviceID,
			MetricCode:       code,
			MetricLabel:      label,
			Value:            value,
			TextValue:        textValue,
			Unit:             unit,
			SourceType:       homeAssistantDriverCode,
			ReportedAt:       reportedAt,
			Payload: map[string]any{
				"entity_id": device.ExternalDeviceID,
				"state":     state.State,
			},
		})
	}

	if numericState, parseErr := strconv.ParseFloat(state.State, 64); parseErr == nil {
		appendMetric("state", "实体数值", numericState, state.State, homeAssistantStringAttribute(state.Attributes, "unit_of_measurement"))
	} else if state.State == "on" || state.State == "off" {
		value := 0.0
		if state.State == "on" {
			value = 1
		}
		// 开关状态是无量纲布尔值，不能与带 W 单位的真实功率混用统计。
		appendMetric("switch_state", "开关状态", value, state.State, "")
	}

	for _, metric := range []struct {
		attribute string
		code      string
		label     string
		unit      string
		transform func(float64) float64
	}{
		{attribute: "brightness", code: "brightness", label: "亮度", unit: "%", transform: func(value float64) float64 { return value / 255 * 100 }},
		{attribute: "color_temp_kelvin", code: "color_temperature", label: "色温", unit: "K"},
		{attribute: "current_temperature", code: "temperature", label: "当前温度", unit: "°C"},
		{attribute: "humidity", code: "humidity", label: "湿度", unit: "%"},
		{attribute: "battery_level", code: "battery", label: "电量", unit: "%"},
		{attribute: "current_position", code: "position", label: "当前位置", unit: "%"},
	} {
		value, ok := homeAssistantNumberAttribute(state.Attributes, metric.attribute)
		if !ok {
			continue
		}
		if metric.transform != nil {
			value = metric.transform(value)
		}
		appendMetric(metric.code, metric.label, value, "", metric.unit)
	}

	return result, nil
}

// Health 负责验证 Home Assistant 地址、凭据和 API 可达性，错误以运行态返回便于页面诊断。
func (a *homeAssistantAdapter) Health(ctx context.Context, gateway GatewayConfig) (*GatewayRuntimeStatus, error) {
	status := &GatewayRuntimeStatus{
		GatewayCode:     gateway.GatewayCode,
		DriverCode:      homeAssistantDriverCode,
		Status:          "offline",
		LastHeartbeatAt: time.Now(),
	}
	if strings.TrimSpace(gateway.DriverType) != homeAssistantDriverCode {
		status.LastError = "当前网关未启用 Home Assistant 驱动"
		return status, nil
	}
	if strings.TrimSpace(a.token) == "" {
		status.LastError = "未通过后端环境变量配置 Home Assistant 长期访问令牌"
		return status, nil
	}

	baseURL, err := homeAssistantBaseURL(gateway)
	if err != nil {
		status.LastError = err.Error()
		return status, nil
	}
	status.ConfigDigest = baseURL
	if err := a.request(ctx, baseURL, http.MethodGet, "/api/", nil, nil); err != nil {
		status.LastError = err.Error()
		return status, nil
	}

	status.Status = "ready"
	return status, nil
}

func (a *homeAssistantAdapter) listStates(
	ctx context.Context,
	gateway GatewayConfig,
) ([]homeAssistantState, string, error) {
	baseURL, err := homeAssistantBaseURL(gateway)
	if err != nil {
		return nil, "", err
	}

	var states []homeAssistantState
	if err := a.request(ctx, baseURL, http.MethodGet, "/api/states", nil, &states); err != nil {
		return nil, "", err
	}
	return states, baseURL, nil
}

func (a *homeAssistantAdapter) getState(
	ctx context.Context,
	gateway GatewayConfig,
	entityID string,
) (homeAssistantState, string, error) {
	baseURL, err := homeAssistantBaseURL(gateway)
	if err != nil {
		return homeAssistantState{}, "", err
	}
	if strings.TrimSpace(entityID) == "" {
		return homeAssistantState{}, "", fmt.Errorf("Home Assistant 实体 ID 不能为空")
	}

	var state homeAssistantState
	path := "/api/states/" + url.PathEscape(strings.TrimSpace(entityID))
	if err := a.request(ctx, baseURL, http.MethodGet, path, nil, &state); err != nil {
		return homeAssistantState{}, "", err
	}
	return state, baseURL, nil
}

func (a *homeAssistantAdapter) request(
	ctx context.Context,
	baseURL string,
	method string,
	path string,
	body []byte,
	result any,
) error {
	if strings.TrimSpace(a.token) == "" {
		return fmt.Errorf("Home Assistant 长期访问令牌未配置")
	}

	requestContext, cancel := context.WithTimeout(ctx, a.requestTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(requestContext, method, baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建 Home Assistant 请求失败: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+a.token)
	request.Header.Set("Content-Type", "application/json")

	response, err := a.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("连接 Home Assistant 失败: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 2<<10))
		message := strings.TrimSpace(string(responseBody))
		if response.StatusCode == http.StatusUnauthorized {
			message = "长期访问令牌无效或权限不足"
		}
		return fmt.Errorf("Home Assistant 请求失败: HTTP %d %s", response.StatusCode, message)
	}
	if result == nil || response.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 16<<20)).Decode(result); err != nil {
		return fmt.Errorf("解析 Home Assistant 响应失败: %w", err)
	}
	return nil
}

func parseHomeAssistantGatewayConfig(content string) (homeAssistantGatewayConfig, error) {
	config := homeAssistantGatewayConfig{
		IncludeDomains: []string{"light", "switch", "sensor", "binary_sensor", "climate", "cover", "lock", "fan"},
	}
	if strings.TrimSpace(content) == "" || strings.TrimSpace(content) == "{}" {
		return config, nil
	}
	if err := json.Unmarshal([]byte(content), &config); err != nil {
		return homeAssistantGatewayConfig{}, fmt.Errorf("Home Assistant 网关实体筛选配置不是合法 JSON: %w", err)
	}
	return config, nil
}

func homeAssistantBaseURL(gateway GatewayConfig) (string, error) {
	host := strings.TrimSpace(gateway.Host)
	if host == "" {
		return "", fmt.Errorf("Home Assistant 地址不能为空")
	}
	if !strings.Contains(host, "://") {
		host = "http://" + host
	}

	parsed, err := url.Parse(host)
	if err != nil {
		return "", fmt.Errorf("Home Assistant 地址非法: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("Home Assistant 仅支持 HTTP 或 HTTPS 地址")
	}
	if parsed.Hostname() == "" {
		return "", fmt.Errorf("Home Assistant 地址缺少主机名")
	}
	if parsed.User != nil || (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("Home Assistant 地址不能包含账号、路径、查询参数或片段")
	}
	if !homeAssistantHostAllowed(parsed.Hostname()) {
		return "", fmt.Errorf("Home Assistant 仅允许连接本机、私有网络 IP 或 .local 地址")
	}
	if parsed.Port() == "" && gateway.Port > 0 {
		parsed.Host = net.JoinHostPort(parsed.Hostname(), strconv.Itoa(gateway.Port))
	}
	parsed.Path = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func homeAssistantHostAllowed(host string) bool {
	normalized := strings.ToLower(strings.TrimSpace(host))
	if normalized == "localhost" || strings.HasSuffix(normalized, ".local") {
		return true
	}
	ip := net.ParseIP(normalized)
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast())
}

func newHomeAssistantHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network string, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, fmt.Errorf("解析 Home Assistant 连接地址失败: %w", err)
		}
		addresses, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, fmt.Errorf("解析 Home Assistant 主机失败: %w", err)
		}
		for _, resolved := range addresses {
			if homeAssistantHostAllowed(resolved.IP.String()) {
				return dialer.DialContext(ctx, network, net.JoinHostPort(resolved.IP.String(), port))
			}
		}
		return nil, fmt.Errorf("Home Assistant 主机未解析到允许的私有网络地址")
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return fmt.Errorf("Home Assistant 请求不允许自动重定向")
		},
	}
}

func homeAssistantEntityIncluded(entityID string, config homeAssistantGatewayConfig) bool {
	normalized := strings.ToLower(strings.TrimSpace(entityID))
	for _, excluded := range config.ExcludeEntities {
		if normalized == strings.ToLower(strings.TrimSpace(excluded)) {
			return false
		}
	}
	if len(config.IncludeEntities) > 0 {
		for _, included := range config.IncludeEntities {
			if normalized == strings.ToLower(strings.TrimSpace(included)) {
				return true
			}
		}
		return false
	}

	domain := homeAssistantEntityDomain(normalized)
	for _, includedDomain := range config.IncludeDomains {
		if domain == strings.ToLower(strings.TrimSpace(includedDomain)) {
			return true
		}
	}
	return false
}

func homeAssistantEntityDomain(entityID string) string {
	domain, _, found := strings.Cut(strings.ToLower(strings.TrimSpace(entityID)), ".")
	if !found {
		return "unknown"
	}
	return domain
}

func homeAssistantFriendlyName(state homeAssistantState) string {
	if friendlyName, ok := state.Attributes["friendly_name"].(string); ok && strings.TrimSpace(friendlyName) != "" {
		return strings.Join(strings.Fields(friendlyName), " ")
	}
	return state.EntityID
}

func homeAssistantProductKey(tenantCode string, gatewayCode string, baseURL string, entityID string) string {
	digest := sha256.Sum256([]byte(tenantCode + "|" + gatewayCode + "|" + baseURL + "|" + entityID))
	return "ha-" + hex.EncodeToString(digest[:12])
}

func homeAssistantCategory(domain string) string {
	switch domain {
	case "light", "switch":
		return "light"
	case "climate", "fan":
		return "air_conditioner"
	case "lock":
		return "access_control"
	case "cover":
		return "curtain"
	case "sensor", "binary_sensor":
		return "sensor"
	default:
		return "other"
	}
}

func homeAssistantModelCode(domain string) string {
	switch domain {
	case "light", "switch":
		return "model-light-basic"
	case "climate", "fan":
		return "model-ac-smart"
	case "sensor", "binary_sensor":
		return "model-sensor-basic"
	default:
		return ""
	}
}

func homeAssistantConnectivityStatus(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "", "unknown", "unavailable":
		return "offline"
	default:
		return "online"
	}
}

func homeAssistantReportedAt(state homeAssistantState) time.Time {
	for _, value := range []string{state.LastUpdated, state.LastChanged} {
		if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return parsed
		}
	}
	return time.Now()
}

func homeAssistantNumberAttribute(attributes map[string]any, name string) (float64, bool) {
	switch value := attributes[name].(type) {
	case float64:
		return value, true
	case json.Number:
		number, err := value.Float64()
		return number, err == nil
	case string:
		number, err := strconv.ParseFloat(value, 64)
		return number, err == nil
	default:
		return 0, false
	}
}

func homeAssistantStringAttribute(attributes map[string]any, name string) string {
	value, _ := attributes[name].(string)
	return strings.TrimSpace(value)
}

func homeAssistantCommandLabel(command string) string {
	if command == "turn_off" {
		return "关闭"
	}
	return "开启"
}
