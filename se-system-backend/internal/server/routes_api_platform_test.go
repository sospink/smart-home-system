package server

import (
	"encoding/json"
	"testing"
)

// TestAPIPlatformDebuggerRequestMapping 验证危险写操作确认从 HTTP JSON 完整透传到服务层。
func TestAPIPlatformDebuggerRequestMapping(t *testing.T) {
	var request apiPlatformDebuggerExecuteRequest
	if err := json.Unmarshal([]byte(`{
		"entry_id":"devices-control",
		"method":"POST",
		"path_params":{"id":"9"},
		"query_params":{"sourceScope":"real"},
		"headers":{"X-Trace-ID":"debug-001"},
		"body_text":"{\"command\":\"turn_on\"}",
		"confirm_dangerous_action":true
	}`), &request); err != nil {
		t.Fatalf("解析 API 调试请求失败: %v", err)
	}

	serviceRequest := request.toServiceRequest()
	if !serviceRequest.ConfirmDangerousAction {
		t.Fatal("危险写操作确认未透传到服务层")
	}
	if serviceRequest.EntryID != "devices-control" || serviceRequest.PathParams["id"] != "9" {
		t.Fatalf("API 调试请求基础字段映射错误: %#v", serviceRequest)
	}
	if serviceRequest.BodyText != `{"command":"turn_on"}` {
		t.Fatalf("API 调试请求体映射错误: %q", serviceRequest.BodyText)
	}
}
