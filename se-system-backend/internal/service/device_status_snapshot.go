package service

import "time"

const deviceStatusSnapshotFreshWindow = 5 * time.Minute

// evaluateDeviceStatusSnapshot 负责按统一窗口判定设备状态快照是否仍可表达当前状态。
func evaluateDeviceStatusSnapshot(now time.Time, latestStatusAt time.Time) (bool, int64) {
	if latestStatusAt.IsZero() {
		return false, 0
	}

	// 允许服务与数据库之间存在轻微时钟漂移，未来时间按刚刚同步处理。
	age := now.Sub(latestStatusAt)
	if age < 0 {
		age = 0
	}

	return age <= deviceStatusSnapshotFreshWindow, int64(age / time.Second)
}

// evaluateDeviceStatusSnapshots 负责按最旧成员判定聚合快照，防止单台新状态掩盖其它旧状态。
func evaluateDeviceStatusSnapshots(now time.Time, statusTimes []*time.Time) (time.Time, bool, int64) {
	var latestStatusAt time.Time
	var oldestStatusAt time.Time
	complete := len(statusTimes) > 0
	for _, statusAt := range statusTimes {
		if statusAt == nil || statusAt.IsZero() {
			complete = false
			continue
		}
		if statusAt.After(latestStatusAt) {
			latestStatusAt = *statusAt
		}
		if oldestStatusAt.IsZero() || statusAt.Before(oldestStatusAt) {
			oldestStatusAt = *statusAt
		}
	}

	fresh, ageSeconds := evaluateDeviceStatusSnapshot(now, oldestStatusAt)
	return latestStatusAt, complete && fresh, ageSeconds
}
