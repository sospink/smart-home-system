package model

import "time"

// BaaSCollection 描述云端数据库中的数据集合定义。
type BaaSCollection struct {
	ID             uint      `gorm:"primaryKey"`
	Name           string    `gorm:"size:64;not null"`
	CollectionCode string    `gorm:"size:64;uniqueIndex;not null"`
	Description    string    `gorm:"size:255"`
	SchemaJSON     string    `gorm:"type:longtext"`
	RecordCount    int       `gorm:"not null;default:0"`
	StorageQuotaGB int       `gorm:"not null;default:10"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}
