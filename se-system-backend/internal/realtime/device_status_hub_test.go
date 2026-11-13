package realtime

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/glebarez/sqlite"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestDeviceStatusHubBuildMessageIncludesAlarmInfo(t *testing.T) {
	db := setupDeviceStatusHubTestDB(t)
	now := time.Now().Add(-2 * time.Minute)
	devices := []model.Device{
		{
			Name:       "客厅主灯",
			ProductKey: "light-living-room-001",
			Category:   "light",
			TenantCode: "sample-room-a",
			GroupName:  "客厅",
			Status:     "online",
			AlarmInfo:  "无告警",
			SourceType: "zigbee_bridge",
		},
		{
			Name:       "玄关门锁",
			ProductKey: "lock-entry-001",
			Category:   "door_lock",
			TenantCode: "sample-room-a",
			GroupName:  "玄关",
			Status:     "online",
			AlarmInfo:  "低电量预警：门锁电量 18%",
			SourceType: "home-assistant",
			SourceKind: model.DeviceSourceKindReal,
			LastSyncAt: &now,
		},
		{
			Name:       "其它工作空间空调",
			ProductKey: "ac-other-001",
			Category:   "air_conditioner",
			TenantCode: "sample-room-b",
			GroupName:  "卧室",
			Status:     "offline",
			AlarmInfo:  "离线告警：设备超过 10 分钟未上报",
			LastSyncAt: &now,
		},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	hub := NewDeviceStatusHub(db, zap.NewNop(), time.Second)
	message, err := hub.buildMessage(context.Background(), "sample-room-a")
	if err != nil {
		t.Fatalf("buildMessage(sample-room-a) error = %v, want nil", err)
	}
	if len(message.Data) != 2 {
		t.Fatalf("buildMessage(sample-room-a).Data length = %d, want 2", len(message.Data))
	}
	if message.Summary.AlarmCount != 0 {
		t.Errorf("buildMessage(sample-room-a).Summary.AlarmCount = %d, want 0 for persisted snapshots", message.Summary.AlarmCount)
	}
	if message.Summary.AlarmRecordCount != 1 {
		t.Errorf("buildMessage(sample-room-a).Summary.AlarmRecordCount = %d, want 1", message.Summary.AlarmRecordCount)
	}
	if message.Summary.LiveCount != 0 || message.Summary.SnapshotCount != 2 {
		t.Errorf("buildMessage(sample-room-a).Summary live/snapshot = %d/%d, want 0/2", message.Summary.LiveCount, message.Summary.SnapshotCount)
	}
	if message.Summary.RealEntityCount != 1 || message.Summary.SampleCount != 1 {
		t.Errorf("buildMessage(sample-room-a).Summary real/sample = %d/%d, want 1/1", message.Summary.RealEntityCount, message.Summary.SampleCount)
	}

	var gotAlarmInfo string
	var gotUnreportedSnapshot *DeviceStatusSnapshot
	for _, snapshot := range message.Data {
		if snapshot.ProductKey == "lock-entry-001" {
			gotAlarmInfo = snapshot.AlarmInfo
			if snapshot.IsSample || snapshot.SourceType != "home-assistant" {
				t.Errorf("buildMessage(sample-room-a) real entity source = %q sample=%v, want home-assistant/false", snapshot.SourceType, snapshot.IsSample)
			}
		}
		if snapshot.ProductKey == "light-living-room-001" {
			current := snapshot
			gotUnreportedSnapshot = &current
			if !snapshot.IsSample || snapshot.SourceType != "zigbee_bridge" {
				t.Errorf("buildMessage(sample-room-a) sample source = %q sample=%v, want zigbee_bridge/true", snapshot.SourceType, snapshot.IsSample)
			}
		}
		if snapshot.ProductKey == "ac-other-001" {
			t.Errorf("buildMessage(sample-room-a) included other tenant device %q", snapshot.ProductKey)
		}
	}
	if gotAlarmInfo != "低电量预警：门锁电量 18%" {
		t.Errorf("buildMessage(sample-room-a).AlarmInfo = %q, want %q", gotAlarmInfo, "低电量预警：门锁电量 18%")
	}
	if gotUnreportedSnapshot == nil {
		t.Fatal("buildMessage(sample-room-a) 未返回客厅主灯快照")
	}
	if gotUnreportedSnapshot.SignalLevel != nil {
		t.Errorf("buildMessage(sample-room-a).SignalLevel = %v, want nil", *gotUnreportedSnapshot.SignalLevel)
	}
	if gotUnreportedSnapshot.ReportedAt != "" {
		t.Errorf("buildMessage(sample-room-a).ReportedAt = %q, want empty", gotUnreportedSnapshot.ReportedAt)
	}
}

func TestDeviceStatusHubBuildClientMessageResponse(t *testing.T) {
	db := setupDeviceStatusHubTestDB(t)
	now := time.Now().Add(-time.Minute)
	devices := []model.Device{
		{
			Name:       "客厅主灯",
			ProductKey: "light-living-room-001",
			Category:   "light",
			TenantCode: "sample-room-a",
			GroupName:  "客厅",
			Status:     "online",
			AlarmInfo:  "无告警",
			LastSyncAt: &now,
		},
		{
			Name:       "其它工作空间空调",
			ProductKey: "ac-other-001",
			Category:   "air_conditioner",
			TenantCode: "sample-room-b",
			GroupName:  "卧室",
			Status:     "online",
			LastSyncAt: &now,
		},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	hub := NewDeviceStatusHub(db, zap.NewNop(), time.Second)
	tests := []struct {
		name     string
		payload  string
		wantType string
	}{
		{
			name:     "client ping returns server pong",
			payload:  `{"type":"client_ping","request_id":"ping-001"}`,
			wantType: serverMessageTypePong,
		},
		{
			name:     "subscribe returns ack",
			payload:  `{"type":"subscribe_device_status","request_id":"sub-001"}`,
			wantType: serverMessageTypeAck,
		},
		{
			name:     "snapshot request returns scoped snapshot",
			payload:  `{"type":"request_snapshot","request_id":"snap-001"}`,
			wantType: "device_status_snapshot",
		},
		{
			name:     "unknown type returns client error",
			payload:  `{"type":"unknown_message","request_id":"bad-001"}`,
			wantType: serverMessageTypeClientError,
		},
		{
			name:     "invalid json returns client error",
			payload:  `{invalid-json`,
			wantType: serverMessageTypeClientError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := hub.buildClientMessageResponse(context.Background(), "sample-room-a", 0, []byte(tt.payload))
			if err != nil {
				t.Fatalf("buildClientMessageResponse() error = %v, want nil", err)
			}
			responseJSON, err := json.Marshal(response)
			if err != nil {
				t.Fatalf("Marshal(response) error = %v, want nil", err)
			}

			var body struct {
				Type string                 `json:"type"`
				Data []DeviceStatusSnapshot `json:"data"`
			}
			if err := json.Unmarshal(responseJSON, &body); err != nil {
				t.Fatalf("Unmarshal(response) error = %v, want nil", err)
			}
			if body.Type != tt.wantType {
				t.Errorf("buildClientMessageResponse().type = %q, want %q", body.Type, tt.wantType)
			}
			if tt.wantType == "device_status_snapshot" {
				if len(body.Data) != 1 {
					t.Fatalf("snapshot data length = %d, want 1", len(body.Data))
				}
				if body.Data[0].ProductKey != "light-living-room-001" {
					t.Errorf("snapshot product key = %q, want light-living-room-001", body.Data[0].ProductKey)
				}
			}
		})
	}
}

func TestDeviceStatusHubBuildMessageOverridesSnapshotWithRealtimeState(t *testing.T) {
	db := setupDeviceStatusHubTestDB(t)
	lastSyncAt := time.Now().Add(-time.Hour)
	device := model.Device{
		Name:       "实训筒灯",
		ProductKey: "light-training-001",
		Category:   "light",
		TenantCode: "sample-room-a",
		Status:     "online",
		SourceType: "home-assistant",
		SourceKind: model.DeviceSourceKindReal,
		LastSyncAt: &lastSyncAt,
	}
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	reportedAt := time.Now().Add(-time.Second).Truncate(time.Second)
	refreshedAt := time.Now().Truncate(time.Second)
	hub := NewDeviceStatusHub(db, zap.NewNop(), time.Second, func(_ context.Context, tenantCode string) (*DeviceStatusRefreshResult, error) {
		if tenantCode != "sample-room-a" {
			t.Fatalf("refresher tenant = %q, want sample-room-a", tenantCode)
		}
		return &DeviceStatusRefreshResult{
			SourceStatus:  "live",
			SourceMessage: "已实时回读 1 条 Home Assistant 实体",
			RefreshedAt:   refreshedAt,
			States: map[uint]DeviceStatusRefreshState{
				device.ID: {Status: "offline", StatusSource: "home-assistant-live", ReportedAt: reportedAt},
			},
		}, nil
	})

	message, err := hub.buildMessage(context.Background(), "sample-room-a")
	if err != nil {
		t.Fatalf("buildMessage() error = %v, want nil", err)
	}
	if message.SourceStatus != "live" || message.RefreshedAt == "" {
		t.Fatalf("buildMessage() source = %q refreshed_at = %q, want live source", message.SourceStatus, message.RefreshedAt)
	}
	if len(message.Data) != 1 {
		t.Fatalf("buildMessage().Data length = %d, want 1", len(message.Data))
	}
	if message.Data[0].Status != "offline" {
		t.Errorf("buildMessage().Data[0].Status = %q, want realtime offline", message.Data[0].Status)
	}
	if message.Data[0].StatusSource != "home-assistant-live" {
		t.Errorf("buildMessage().Data[0].StatusSource = %q, want home-assistant-live", message.Data[0].StatusSource)
	}
	if message.Summary.OnlineCount != 0 || message.Summary.OfflineCount != 1 || message.Summary.LiveCount != 1 || message.Summary.SnapshotCount != 0 {
		t.Errorf("buildMessage().Summary online/offline/live/snapshot = %d/%d/%d/%d, want 0/1/1/0", message.Summary.OnlineCount, message.Summary.OfflineCount, message.Summary.LiveCount, message.Summary.SnapshotCount)
	}
	if message.Data[0].IsSample || message.Summary.RealEntityCount != 1 || message.Summary.SampleCount != 0 {
		t.Errorf("buildMessage() source boundary sample/real/sampleCount = %v/%d/%d, want false/1/0", message.Data[0].IsSample, message.Summary.RealEntityCount, message.Summary.SampleCount)
	}
	if message.SourceMessage != "已实时回读 1 条 Home Assistant 实体；当前快照含 1 条真实接入实体、0 条平台样例记录" {
		t.Errorf("buildMessage().SourceMessage = %q, want source boundary summary", message.SourceMessage)
	}
	if message.Data[0].ReportedAt != reportedAt.Local().Format(time.RFC3339) {
		t.Errorf("buildMessage().Data[0].ReportedAt = %q, want %q", message.Data[0].ReportedAt, reportedAt.Local().Format(time.RFC3339))
	}
}

func TestDeviceStatusHubBuildMessageFallsBackToSnapshotWhenRefreshFails(t *testing.T) {
	db := setupDeviceStatusHubTestDB(t)
	lastSyncAt := time.Now().Add(-time.Hour).Truncate(time.Second)
	device := model.Device{
		Name:       "实训筒灯",
		ProductKey: "light-training-001",
		Category:   "light",
		TenantCode: "sample-room-a",
		Status:     "online",
		LastSyncAt: &lastSyncAt,
	}
	if err := db.Create(&device).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	hub := NewDeviceStatusHub(db, zap.NewNop(), time.Second, func(context.Context, string) (*DeviceStatusRefreshResult, error) {
		return nil, context.DeadlineExceeded
	})
	message, err := hub.buildMessage(context.Background(), "sample-room-a")
	if err != nil {
		t.Fatalf("buildMessage() error = %v, want snapshot fallback", err)
	}
	if message.SourceStatus != "snapshot" {
		t.Errorf("buildMessage().SourceStatus = %q, want snapshot", message.SourceStatus)
	}
	if message.SourceMessage != "实时状态读取失败，当前展示最近一次持久化快照；当前快照含 0 条真实接入实体、1 条平台样例记录" {
		t.Errorf("buildMessage().SourceMessage = %q, want clear fallback message", message.SourceMessage)
	}
	if len(message.Data) != 1 || message.Data[0].Status != "online" {
		t.Fatalf("buildMessage().Data = %#v, want persisted online snapshot", message.Data)
	}
	if message.Data[0].StatusSource != "database-snapshot" {
		t.Errorf("buildMessage().Data[0].StatusSource = %q, want database-snapshot", message.Data[0].StatusSource)
	}
	if message.Summary.OnlineCount != 0 || message.Summary.OfflineCount != 0 || message.Summary.LiveCount != 0 || message.Summary.SnapshotCount != 1 {
		t.Errorf("buildMessage().Summary online/offline/live/snapshot = %d/%d/%d/%d, want 0/0/0/1", message.Summary.OnlineCount, message.Summary.OfflineCount, message.Summary.LiveCount, message.Summary.SnapshotCount)
	}
}

func TestDeviceStatusHubBuildMessageForUserFiltersLatestScope(t *testing.T) {
	db := setupDeviceStatusHubTestDB(t)
	devices := []model.Device{
		{Name: "真实筒灯", ProductKey: "real-light", Category: "light", TenantCode: "sample-room-a", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal},
		{Name: "平台样例主灯", ProductKey: "sample-light", Category: "light", TenantCode: "sample-room-a", Status: "online", SourceType: "manual_console"},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	hub := NewDeviceStatusHub(db, zap.NewNop(), time.Second)
	hub.SetScopeResolver(func(_ context.Context, tenantCode string, userID uint) (*DeviceStatusScope, error) {
		if tenantCode != "sample-room-a" || userID != 21 {
			t.Fatalf("scope resolver inputs = tenant %q user %d, want sample-room-a/21", tenantCode, userID)
		}
		return &DeviceStatusScope{Restricted: true, DeviceIDs: []uint{devices[0].ID}}, nil
	})

	message, err := hub.buildMessageForUser(context.Background(), "sample-room-a", 21)
	if err != nil {
		t.Fatalf("buildMessageForUser() error = %v, want nil", err)
	}
	if len(message.Data) != 1 || message.Data[0].ID != devices[0].ID {
		t.Fatalf("buildMessageForUser().Data = %+v, want only real light %d", message.Data, devices[0].ID)
	}
	if message.Summary.RealEntityCount != 1 || message.Summary.SampleCount != 0 {
		t.Errorf("buildMessageForUser().Summary real/sample = %d/%d, want 1/0", message.Summary.RealEntityCount, message.Summary.SampleCount)
	}
}

func TestDeviceStatusHubSharedTenantRefreshCanBuildDifferentScopes(t *testing.T) {
	db := setupDeviceStatusHubTestDB(t)
	devices := []model.Device{
		{Name: "真实筒灯", ProductKey: "real-light", Category: "light", TenantCode: "sample-room-a", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal},
		{Name: "平台样例主灯", ProductKey: "sample-light", Category: "light", TenantCode: "sample-room-a", Status: "online", SourceType: "manual_console"},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	refreshCalls := 0
	hub := NewDeviceStatusHub(db, zap.NewNop(), time.Second, func(_ context.Context, tenantCode string) (*DeviceStatusRefreshResult, error) {
		refreshCalls++
		return &DeviceStatusRefreshResult{
			SourceStatus:  "live",
			SourceMessage: "已实时回读 1 条 Home Assistant 实体",
			RefreshedAt:   time.Now(),
			States: map[uint]DeviceStatusRefreshState{
				devices[0].ID: {Status: "offline", StatusSource: "home-assistant-live", ReportedAt: time.Now()},
			},
		}, nil
	})
	refresh := hub.refreshDeviceStates(context.Background(), "sample-room-a")
	first, err := hub.buildMessageWithScopeAndRefresh(context.Background(), "sample-room-a", []uint{devices[0].ID}, refresh)
	if err != nil {
		t.Fatalf("buildMessageWithScopeAndRefresh(real) error = %v, want nil", err)
	}
	second, err := hub.buildMessageWithScopeAndRefresh(context.Background(), "sample-room-a", []uint{devices[1].ID}, refresh)
	if err != nil {
		t.Fatalf("buildMessageWithScopeAndRefresh(sample) error = %v, want nil", err)
	}
	if refreshCalls != 1 {
		t.Fatalf("shared refresh calls = %d, want 1", refreshCalls)
	}
	if len(first.Data) != 1 || first.Data[0].ID != devices[0].ID || first.Data[0].Status != "offline" {
		t.Fatalf("real scoped message = %+v, want refreshed real light", first.Data)
	}
	if len(second.Data) != 1 || second.Data[0].ID != devices[1].ID {
		t.Fatalf("sample scoped message = %+v, want sample light", second.Data)
	}
	if first.SourceStatus != "live" || first.SourceMessage != "已实时回读 1 条当前账号可见 Home Assistant 实体；当前快照含 1 条真实接入实体、0 条平台样例记录" {
		t.Errorf("real scoped source = %q/%q, want visible HA live summary", first.SourceStatus, first.SourceMessage)
	}
	if second.SourceStatus != "snapshot" || second.RefreshedAt != "" {
		t.Errorf("sample scoped source = %q refreshed_at = %q, want scoped snapshot", second.SourceStatus, second.RefreshedAt)
	}
	if second.SourceMessage != "当前账号设备访问范围内暂无 Home Assistant 实体；当前快照含 0 条真实接入实体、1 条平台样例记录" {
		t.Errorf("sample scoped SourceMessage = %q, want no tenant HA count", second.SourceMessage)
	}
}

func TestDeviceStatusHubRestrictedSourceReportsOnlyVisiblePartialRefresh(t *testing.T) {
	db := setupDeviceStatusHubTestDB(t)
	devices := []model.Device{
		{Name: "可见真实筒灯", ProductKey: "visible-real-light", Category: "light", TenantCode: "sample-room-a", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal},
		{Name: "可见诊断实体", ProductKey: "visible-diagnostic", Category: "sensor", TenantCode: "sample-room-a", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal},
		{Name: "不可见真实设备", ProductKey: "hidden-real-light", Category: "light", TenantCode: "sample-room-a", Status: "online", SourceType: "home-assistant", SourceKind: model.DeviceSourceKindReal},
	}
	if err := db.Create(&devices).Error; err != nil {
		t.Fatalf("Create(Device) error = %v, want nil", err)
	}

	refreshedAt := time.Now().Truncate(time.Second)
	refresh := &DeviceStatusRefreshResult{
		SourceStatus:  "partial",
		SourceMessage: "已实时回读 2/3 条 Home Assistant 实体",
		RefreshedAt:   refreshedAt,
		States: map[uint]DeviceStatusRefreshState{
			devices[0].ID: {Status: "offline", StatusSource: "home-assistant-live", ReportedAt: refreshedAt},
			devices[2].ID: {Status: "online", StatusSource: "home-assistant-live", ReportedAt: refreshedAt},
		},
	}
	hub := NewDeviceStatusHub(db, zap.NewNop(), time.Second)
	message, err := hub.buildMessageWithScopeAndRefresh(
		context.Background(),
		"sample-room-a",
		[]uint{devices[0].ID, devices[1].ID},
		refresh,
	)
	if err != nil {
		t.Fatalf("buildMessageWithScopeAndRefresh() error = %v, want nil", err)
	}
	if message.SourceStatus != "partial" {
		t.Errorf("SourceStatus = %q, want partial", message.SourceStatus)
	}
	if message.SourceMessage != "已实时回读 1/2 条当前账号可见 Home Assistant 实体，其余展示最近一次持久化状态快照；当前快照含 2 条真实接入实体、0 条平台样例记录" {
		t.Errorf("SourceMessage = %q, want only visible HA counts", message.SourceMessage)
	}
	if message.RefreshedAt != refreshedAt.Local().Format(time.RFC3339) {
		t.Errorf("RefreshedAt = %q, want %q", message.RefreshedAt, refreshedAt.Local().Format(time.RFC3339))
	}
}

func setupDeviceStatusHubTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file:"+url.QueryEscape(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("setupDeviceStatusHubTestDB() 打开数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Device{}); err != nil {
		t.Fatalf("setupDeviceStatusHubTestDB() 执行迁移失败: %v", err)
	}

	return db
}
