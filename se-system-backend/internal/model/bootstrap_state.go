package model

import "time"

// BootstrapState 记录一次性初始化任务的完成状态，避免服务重启后重新创建用户已删除的样例数据。
type BootstrapState struct {
	StateKey   string    `gorm:"column:state_key;size:64;primaryKey" json:"state_key"`
	StateValue string    `gorm:"column:state_value;size:64;not null" json:"state_value"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
