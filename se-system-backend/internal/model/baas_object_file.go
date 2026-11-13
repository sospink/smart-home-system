package model

import "time"

// BaaSObjectFile 描述对象存储中的文件元数据。
type BaaSObjectFile struct {
	ID          uint      `gorm:"primaryKey"`
	TenantCode  string    `gorm:"size:64;index;not null;default:sample-room-a"`
	BucketName  string    `gorm:"size:64;index;not null"`
	FileName    string    `gorm:"size:255;not null"`
	StoredName  string    `gorm:"size:255;uniqueIndex;not null"`
	ContentType string    `gorm:"size:128"`
	Category    string    `gorm:"size:64"`
	SizeBytes   int64     `gorm:"not null;default:0"`
	StoragePath string    `gorm:"size:255;not null"`
	UploadedBy  string    `gorm:"size:64"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}
