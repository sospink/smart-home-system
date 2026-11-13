package service

import (
	"testing"
	"time"
)

func TestEvaluateDeviceStatusSnapshotUsesUnifiedFreshWindow(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name       string
		latest     time.Time
		wantFresh  bool
		wantAgeSec int64
	}{
		{name: "无同步时间", wantFresh: false, wantAgeSec: 0},
		{name: "窗口边界", latest: now.Add(-deviceStatusSnapshotFreshWindow), wantFresh: true, wantAgeSec: 300},
		{name: "超过窗口", latest: now.Add(-deviceStatusSnapshotFreshWindow - time.Second), wantFresh: false, wantAgeSec: 301},
		{name: "未来时钟漂移", latest: now.Add(time.Second), wantFresh: true, wantAgeSec: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fresh, ageSeconds := evaluateDeviceStatusSnapshot(now, tt.latest)
			if fresh != tt.wantFresh || ageSeconds != tt.wantAgeSec {
				t.Fatalf("evaluateDeviceStatusSnapshot() = %v/%d, want %v/%d", fresh, ageSeconds, tt.wantFresh, tt.wantAgeSec)
			}
		})
	}
}

func TestEvaluateDeviceStatusSnapshotsRequiresEveryMemberFresh(t *testing.T) {
	now := time.Now()
	freshAt := now.Add(-time.Minute)
	staleAt := now.Add(-deviceStatusSnapshotFreshWindow - time.Minute)

	latest, fresh, ageSeconds := evaluateDeviceStatusSnapshots(now, []*time.Time{&freshAt, &staleAt})
	if !latest.Equal(freshAt) || fresh || ageSeconds < 360 {
		t.Fatalf("evaluateDeviceStatusSnapshots(mixed) = latest:%v fresh:%v age:%d, want latest fresh member but stale aggregate", latest, fresh, ageSeconds)
	}

	_, fresh, _ = evaluateDeviceStatusSnapshots(now, []*time.Time{&freshAt, nil})
	if fresh {
		t.Fatal("evaluateDeviceStatusSnapshots(missing member) fresh = true, want false")
	}
}
