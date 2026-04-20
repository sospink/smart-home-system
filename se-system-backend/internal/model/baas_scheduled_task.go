package model

import "time"

// BaaSScheduledTask 描述分钟级定时任务的配置与执行状态。
type BaaSScheduledTask struct {
	ID              uint   `gorm:"primaryKey"`
	Name            string `gorm:"size:64;not null"`
	TaskCode        string `gorm:"size:64;uniqueIndex;not null"`
	TaskType        string `gorm:"size:32;index;not null"`
	Status          string `gorm:"size:16;index;not null;default:active"`
	IntervalMinutes int    `gorm:"not null;default:5"`
	TargetValue     string `gorm:"size:128"`
	ActionSummary   string `gorm:"size:255"`
	LastResult      string `gorm:"size:255"`
	RunCount        int    `gorm:"not null;default:0"`
	CreatedBy       string `gorm:"size:64"`
	LastRunAt       *time.Time
	NextRunAt       *time.Time `gorm:"index"`
	CreatedAt       time.Time  `gorm:"not null"`
	UpdatedAt       time.Time  `gorm:"not null"`
}
