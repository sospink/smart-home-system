package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestProxyH5ReadOnlyDataRejectsNonGET(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := &apiHandler{}
	router.Any("/api/v1/h5/proxy", handler.proxyH5ReadOnlyData)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/h5/proxy?url=/api/v1/devices", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("proxyH5ReadOnlyData(POST) status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}

	var body struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v, want nil", recorder.Body.String(), err)
	}
	if body.Message != "公开 H5 仅允许 GET 只读请求" {
		t.Errorf("proxyH5ReadOnlyData(POST).message = %q, want %q", body.Message, "公开 H5 仅允许 GET 只读请求")
	}
}

func TestProxyH5ReadOnlyDataRejectsUnknownPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := &apiHandler{}
	router.Any("/api/v1/h5/proxy", handler.proxyH5ReadOnlyData)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/h5/proxy?url=/api/v1/devices/1/control", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("proxyH5ReadOnlyData(GET unknown) status = %d, want %d", recorder.Code, http.StatusForbidden)
	}

	var body struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v, want nil", recorder.Body.String(), err)
	}
	if body.Message != "公开 H5 仅允许访问只读白名单接口" {
		t.Errorf("proxyH5ReadOnlyData(GET unknown).message = %q, want %q", body.Message, "公开 H5 仅允许访问只读白名单接口")
	}
}

func TestProxyH5ReadOnlyDataRequiresReleaseCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := &apiHandler{}
	router.Any("/api/v1/h5/proxy", handler.proxyH5ReadOnlyData)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/h5/proxy?url=/api/v1/devices", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("proxyH5ReadOnlyData(missing releaseCode) status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
	var body struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v, want nil", recorder.Body.String(), err)
	}
	if body.Message != "公开 H5 缺少有效发布身份" {
		t.Errorf("proxyH5ReadOnlyData(missing releaseCode).message = %q, want %q", body.Message, "公开 H5 缺少有效发布身份")
	}
}
