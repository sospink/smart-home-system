package model

import "time"

// BaaSRecord 描述云端数据库集合中的一条结构化记录。
type BaaSRecord struct {
	ID           uint      `gorm:"primaryKey"`
	TenantCode   string    `gorm:"size:64;index;not null;default:sample-room-a"`
	CollectionID uint      `gorm:"index;not null"`
	RecordKey    string    `gorm:"size:128;index;not null"`
	Title        string    `gorm:"size:128;not null"`
	PayloadJSON  string    `gorm:"type:longtext;not null"`
	PayloadSize  int64     `gorm:"not null;default:0"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}
