package model

import "time"

// DataCollectionRule 描述设备数据采集规则定义。
type DataCollectionRule struct {
	ID              uint   `gorm:"primaryKey"`
	Name            string `gorm:"size:128;not null"`
	RuleCode        string `gorm:"size:128;uniqueIndex;not null"`
	SourceType      string `gorm:"size:64;not null"`
	MetricTypes     string `gorm:"type:text"`
	TenantCode      string `gorm:"size:64"`
	DeviceIDs       string `gorm:"type:text"`
	IntervalSeconds int    `gorm:"not null;default:60"`
	Status          string `gorm:"size:32;not null;default:disabled"`
	LatestRunAt     *time.Time
	LatestResult    string `gorm:"type:text"`
	CreatedBy       string `gorm:"size:64"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
