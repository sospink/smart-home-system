package model

import "time"

// GoviewProject 描述 GoView 大屏项目基础信息。
type GoviewProject struct {
	ID           string    `gorm:"primaryKey;size:64" json:"id"`
	ProjectName  string    `gorm:"size:255;not null" json:"projectName"`
	TenantCode   string    `gorm:"size:64;index;not null;default:sample-room-a" json:"tenant_code"`
	State        int16     `gorm:"not null;default:-1" json:"state"`
	IndexImage   string    `gorm:"size:500" json:"indexImage"`
	Remarks      string    `gorm:"size:500" json:"remarks"`
	CreateUserID uint      `gorm:"index;not null" json:"createUserId"`
	IsDelete     int16     `gorm:"not null;default:0;index" json:"isDelete"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updateTime"`
}

// TableName 负责返回 GoView 项目表名。
func (GoviewProject) TableName() string {
	return "t_goview_project"
}

// GoviewProjectData 描述 GoView 画布 JSON 数据。
type GoviewProjectData struct {
	ID           string    `gorm:"primaryKey;size:64" json:"id"`
	ProjectID    string    `gorm:"size:64;index;not null" json:"projectId"`
	Content      string    `gorm:"type:longtext" json:"content"`
	CreateUserID uint      `gorm:"index;not null" json:"createUserId"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updateTime"`
}

// TableName 负责返回 GoView 画布数据表名。
func (GoviewProjectData) TableName() string {
	return "t_goview_project_data"
}

// GoviewFile 描述 GoView 上传文件记录。
type GoviewFile struct {
	ID           string    `gorm:"primaryKey;size:64" json:"id"`
	FileName     string    `gorm:"size:255;not null" json:"fileName"`
	FileSize     int64     `json:"fileSize"`
	FileSuffix   string    `gorm:"size:32" json:"fileSuffix"`
	VirtualKey   string    `gorm:"size:255;not null" json:"virtualKey"`
	RelativePath string    `gorm:"size:500;not null" json:"relativePath"`
	AbsolutePath string    `gorm:"size:500;not null" json:"absolutePath"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"createTime"`
}

// TableName 负责返回 GoView 文件表名。
func (GoviewFile) TableName() string {
	return "t_sys_file"
}
