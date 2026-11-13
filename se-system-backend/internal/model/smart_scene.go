package model

import "time"

// SmartSceneAction 描述场景中的单个结构化设备控制动作。
type SmartSceneAction struct {
	DeviceKey string `json:"device_key"`
	Command   string `json:"command"`
}

// SmartSceneActionResult 描述场景执行时单个设备动作的真实结果。
type SmartSceneActionResult struct {
	DeviceKey string `json:"device_key"`
	Command   string `json:"command"`
	Status    string `json:"status"`
	Message   string `json:"message"`
}

// SmartScene 描述智慧家居场景定义，用于第17条 RESTful API 的场景管理闭环。
type SmartScene struct {
	ID             uint               `gorm:"primaryKey" json:"id"`
	TenantCode     string             `gorm:"size:64;index:idx_smart_scene_tenant_code,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	Name           string             `gorm:"size:128;not null" json:"name"`
	SceneCode      string             `gorm:"size:64;index:idx_smart_scene_tenant_code,priority:2;not null" json:"scene_code"`
	Status         string             `gorm:"size:32;not null;default:disabled" json:"status"`
	TriggerType    string             `gorm:"size:64;not null;default:manual" json:"trigger_type"`
	TriggerSummary string             `gorm:"size:255" json:"trigger_summary"`
	ActionSummary  string             `gorm:"size:512" json:"action_summary"`
	DeviceScope    string             `gorm:"size:255" json:"device_scope"`
	Actions        []SmartSceneAction `gorm:"serializer:json;type:text" json:"actions"`
	LastResult     string             `gorm:"size:255" json:"last_result"`
	LastExecutedAt *time.Time         `json:"last_executed_at"`
	ExecuteCount   int                `gorm:"not null;default:0" json:"execute_count"`
	CreatedBy      string             `gorm:"size:64" json:"created_by"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// SmartSceneExecution 描述场景执行记录，便于专家追溯场景管理 REST API 的真实执行结果。
type SmartSceneExecution struct {
	ID            uint                     `gorm:"primaryKey;index:idx_scene_execution_tenant_scene_created,priority:4" json:"id"`
	TenantCode    string                   `gorm:"size:64;index;index:idx_scene_execution_tenant_scene_created,priority:1;not null;default:sample-room-a" json:"tenant_code"`
	SceneID       uint                     `gorm:"index;index:idx_scene_execution_tenant_scene_created,priority:2;not null" json:"scene_id"`
	SceneCode     string                   `gorm:"size:64;index;not null" json:"scene_code"`
	TriggerSource string                   `gorm:"size:64;not null;default:api-debugger" json:"trigger_source"`
	ResultStatus  string                   `gorm:"size:32;not null;default:pending" json:"result_status"`
	ResultMessage string                   `gorm:"size:255" json:"result_message"`
	ActionResults []SmartSceneActionResult `gorm:"serializer:json;type:text" json:"action_results"`
	ExecutedBy    string                   `gorm:"size:64" json:"executed_by"`
	DurationMS    int                      `gorm:"not null;default:0" json:"duration_ms"`
	CreatedAt     time.Time                `gorm:"index:idx_scene_execution_tenant_scene_created,priority:3" json:"created_at"`
}
