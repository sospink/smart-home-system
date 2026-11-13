package model

import "time"

// AmisSSOTicket 描述主平台签发给 Amis 子系统的一次性访问票据。
type AmisSSOTicket struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	Ticket     string     `gorm:"size:64;uniqueIndex;not null" json:"ticket"`
	UserID     uint       `gorm:"index;not null" json:"user_id"`
	ExpiresAt  time.Time  `gorm:"index;not null" json:"expires_at"`
	ConsumedAt *time.Time `gorm:"index" json:"consumed_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
