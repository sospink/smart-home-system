package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// SceneService 负责智慧家居场景管理的查询、维护与执行闭环。
type SceneService struct {
	db      *gorm.DB
	redis   *redis.Client
	devices *DeviceService
}

// NewSceneService 负责创建智慧家居场景服务。
func NewSceneService(db *gorm.DB, redisClient *redis.Client, dependencies ...*DeviceService) *SceneService {
	service := &SceneService{
		db:    db,
		redis: redisClient,
	}
	if len(dependencies) > 0 {
		service.devices = dependencies[0]
	}

	return service
}

// SceneInput 描述创建与更新场景时的输入参数。
type SceneInput struct {
	Name           string                   `json:"name"`
	SceneCode      string                   `json:"scene_code"`
	Status         string                   `json:"status"`
	TriggerType    string                   `json:"trigger_type"`
	TriggerSummary string                   `json:"trigger_summary"`
	ActionSummary  string                   `json:"action_summary"`
	DeviceScope    string                   `json:"device_scope"`
	Actions        []model.SmartSceneAction `json:"actions"`
	CreatedBy      string                   `json:"created_by"`
}

// SceneListQuery 描述场景列表的分页与筛选参数。
type SceneListQuery struct {
	Page        int
	PageSize    int
	Keyword     string
	Status      string
	TriggerType string
	TenantCode  string
}

// SceneListResult 描述场景列表分页返回结构。
type SceneListResult struct {
	Items    []model.SmartScene `json:"items"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// SceneExecutionListResult 描述单个场景执行历史的分页返回结构。
type SceneExecutionListResult struct {
	Items    []model.SmartSceneExecution `json:"items"`
	Total    int64                       `json:"total"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"page_size"`
}

// SceneExecuteInput 描述执行场景时的输入参数。
type SceneExecuteInput struct {
	TriggerSource string `json:"trigger_source"`
	ExecutedBy    string `json:"executed_by"`
}

// SceneExecuteResult 描述场景执行后的业务返回。
type SceneExecuteResult struct {
	Scene         *model.SmartScene              `json:"scene"`
	Execution     *model.SmartSceneExecution     `json:"execution"`
	ActionResults []model.SmartSceneActionResult `json:"action_results"`
	Message       string                         `json:"message"`
}

// ListScenes 负责按当前工作空间返回场景分页列表。
func (s *SceneService) ListScenes(ctx context.Context, query SceneListQuery) (*SceneListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := s.resolveTenantCode(ctx, query.TenantCode)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).Model(&model.SmartScene{}).Where("tenant_code = ?", tenantCode)
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where("name LIKE ? OR scene_code LIKE ? OR action_summary LIKE ?", likeKeyword, likeKeyword, likeKeyword)
	}
	if status := normalizeSceneStatus(query.Status); status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}
	if triggerType := normalizeSceneTriggerType(query.TriggerType); triggerType != "" {
		dbQuery = dbQuery.Where("trigger_type = ?", triggerType)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计场景总数失败: %w", err)
	}

	var scenes []model.SmartScene
	if err := dbQuery.
		Order("id asc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&scenes).Error; err != nil {
		return nil, fmt.Errorf("查询场景列表失败: %w", err)
	}

	return &SceneListResult{
		Items:    scenes,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// ListSceneExecutions 负责按当前工作空间返回指定场景的真实执行历史。
func (s *SceneService) ListSceneExecutions(
	ctx context.Context,
	sceneID uint,
	page int,
	pageSize int,
) (*SceneExecutionListResult, error) {
	scene, err := s.getScopedScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	page = normalizeListPage(page)
	pageSize = normalizeListPageSize(pageSize)
	dbQuery := s.db.WithContext(ctx).Model(&model.SmartSceneExecution{}).
		Where("tenant_code = ? AND scene_id = ?", scene.TenantCode, scene.ID)

	// 执行历史先统计再分页，详情抽屉可稳定展示总数和最新回执。
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计场景执行记录失败: %w", err)
	}

	var executions []model.SmartSceneExecution
	if err := dbQuery.
		Order("created_at desc, id desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&executions).Error; err != nil {
		return nil, fmt.Errorf("查询场景执行记录失败: %w", err)
	}

	return &SceneExecutionListResult{
		Items:    executions,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateScene 负责在当前工作空间创建智慧家居场景。
func (s *SceneService) CreateScene(ctx context.Context, input SceneInput) (*model.SmartScene, error) {
	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return nil, err
	}

	scene := &model.SmartScene{
		TenantCode:     tenantCode,
		Name:           strings.TrimSpace(input.Name),
		SceneCode:      strings.TrimSpace(input.SceneCode),
		Status:         normalizeSceneStatusOrDefault(input.Status),
		TriggerType:    normalizeSceneTriggerTypeOrDefault(input.TriggerType),
		TriggerSummary: strings.TrimSpace(input.TriggerSummary),
		ActionSummary:  strings.TrimSpace(input.ActionSummary),
		DeviceScope:    strings.TrimSpace(input.DeviceScope),
		Actions:        normalizeSceneActions(input.Actions),
		LastResult:     "场景已创建，等待执行。",
		ExecuteCount:   0,
		CreatedBy:      strings.TrimSpace(input.CreatedBy),
	}
	if scene.Name == "" {
		return nil, fmt.Errorf("场景名称不能为空")
	}
	if scene.SceneCode == "" {
		return nil, fmt.Errorf("场景编码不能为空")
	}
	if scene.ActionSummary == "" {
		return nil, fmt.Errorf("场景动作摘要不能为空")
	}
	if err := validateSceneActions(input.Actions, scene.Actions); err != nil {
		return nil, err
	}
	if err := s.validateSceneDefinition(ctx, tenantCode, scene.Status, scene.Actions); err != nil {
		return nil, err
	}
	if err := s.ensureSceneCodeUnique(ctx, tenantCode, scene.SceneCode, 0); err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Create(scene).Error; err != nil {
		return nil, fmt.Errorf("创建场景失败: %w", err)
	}

	return scene, nil
}

// UpdateScene 负责更新当前工作空间下的智慧家居场景。
func (s *SceneService) UpdateScene(ctx context.Context, sceneID uint, input SceneInput) (*model.SmartScene, error) {
	scene, err := s.getScopedScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("场景名称不能为空")
	}
	actionSummary := strings.TrimSpace(input.ActionSummary)
	if actionSummary == "" {
		return nil, fmt.Errorf("场景动作摘要不能为空")
	}

	scene.Name = name
	if sceneCode := strings.TrimSpace(input.SceneCode); sceneCode != "" {
		scene.SceneCode = sceneCode
	}
	if err := s.ensureSceneCodeUnique(ctx, scene.TenantCode, scene.SceneCode, scene.ID); err != nil {
		return nil, err
	}
	nextStatus := normalizeSceneStatusOrDefault(input.Status)
	scene.TriggerType = normalizeSceneTriggerTypeOrDefault(input.TriggerType)
	scene.TriggerSummary = strings.TrimSpace(input.TriggerSummary)
	scene.ActionSummary = actionSummary
	scene.DeviceScope = strings.TrimSpace(input.DeviceScope)
	normalizedActions := normalizeSceneActions(input.Actions)
	if err := validateSceneActions(input.Actions, normalizedActions); err != nil {
		return nil, err
	}
	if err := s.validateSceneDefinition(ctx, scene.TenantCode, nextStatus, normalizedActions); err != nil {
		return nil, err
	}
	scene.Status = nextStatus
	scene.Actions = normalizedActions
	if createdBy := strings.TrimSpace(input.CreatedBy); createdBy != "" {
		scene.CreatedBy = createdBy
	}

	if err := s.db.WithContext(ctx).Save(scene).Error; err != nil {
		return nil, fmt.Errorf("更新场景失败: %w", err)
	}

	return scene, nil
}

// validateSceneDefinition 负责在保存前确认启用状态和设备动作可以形成真实执行闭环。
func (s *SceneService) validateSceneDefinition(
	ctx context.Context,
	tenantCode string,
	status string,
	actions []model.SmartSceneAction,
) error {
	if status == "enabled" && len(actions) == 0 {
		return fmt.Errorf("启用场景必须至少配置一个可执行设备动作")
	}

	// 每个目标都按当前工作空间查询，避免保存跨租户、已删除或只读实体引用。
	for index, action := range actions {
		var device model.Device
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ?", tenantCode).
			Where("product_key = ? OR external_device_id = ?", action.DeviceKey, action.DeviceKey).
			First(&device).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("第 %d 个场景动作未找到当前工作空间内的目标设备 %s", index+1, action.DeviceKey)
			}
			return fmt.Errorf("校验第 %d 个场景动作目标失败: %w", index+1, err)
		}
		if s.devices == nil {
			return fmt.Errorf("场景设备控制执行器未初始化")
		}
		if err := s.devices.ensureDeviceControlAvailable(ctx, device); err != nil {
			return fmt.Errorf("第 %d 个场景动作的目标设备 %s 不可执行: %w", index+1, device.Name, err)
		}
		if err := s.devices.ensureDeviceAccess(ctx, tenantCode, device.ID, deviceAccessLevelControl); err != nil {
			return fmt.Errorf("第 %d 个场景动作无权控制设备 %s: %w", index+1, device.Name, err)
		}
	}

	return nil
}

// DeleteScene 负责删除当前工作空间下的智慧家居场景。
func (s *SceneService) DeleteScene(ctx context.Context, sceneID uint) error {
	scene, err := s.getScopedScene(ctx, sceneID)
	if err != nil {
		return err
	}

	// 删除场景定义时保留执行记录，便于后续审计追溯曾经发生过的联动动作。
	if err := s.db.WithContext(ctx).Delete(&model.SmartScene{}, scene.ID).Error; err != nil {
		return fmt.Errorf("删除场景失败: %w", err)
	}

	return nil
}

// ExecuteScene 负责逐项执行场景中的结构化设备动作，并如实记录成功或失败结果。
func (s *SceneService) ExecuteScene(ctx context.Context, sceneID uint, input SceneExecuteInput) (*SceneExecuteResult, error) {
	scene, err := s.getScopedScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}
	if scene.Status != "enabled" {
		return nil, fmt.Errorf("场景未启用，不能执行")
	}

	startedAt := time.Now()
	triggerSource := normalizeSceneTriggerSource(input.TriggerSource)
	if len(scene.Actions) == 0 {
		executeErr := fmt.Errorf("场景尚未配置可执行设备动作")
		if _, persistErr := s.persistExecution(ctx, scene, input, triggerSource, "failed", executeErr.Error(), nil, startedAt); persistErr != nil {
			return nil, persistErr
		}
		return nil, executeErr
	}
	if s.devices == nil {
		executeErr := fmt.Errorf("场景设备控制执行器未初始化")
		if _, persistErr := s.persistExecution(ctx, scene, input, triggerSource, "failed", executeErr.Error(), nil, startedAt); persistErr != nil {
			return nil, persistErr
		}
		return nil, executeErr
	}

	// 先解析全部目标，避免执行到中途才发现后续设备已删除或属于其它工作空间。
	devices := make([]model.Device, 0, len(scene.Actions))
	for index, action := range scene.Actions {
		var device model.Device
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ?", scene.TenantCode).
			Where("product_key = ? OR external_device_id = ?", action.DeviceKey, action.DeviceKey).
			First(&device).Error; err != nil {
			executeErr := fmt.Errorf("第 %d 个动作未找到目标设备 %s", index+1, action.DeviceKey)
			if err != gorm.ErrRecordNotFound {
				executeErr = fmt.Errorf("第 %d 个动作查询目标设备失败: %w", index+1, err)
			}
			actionResults := []model.SmartSceneActionResult{{
				DeviceKey: action.DeviceKey,
				Command:   action.Command,
				Status:    "failed",
				Message:   executeErr.Error(),
			}}
			if _, persistErr := s.persistExecution(ctx, scene, input, triggerSource, "failed", executeErr.Error(), actionResults, startedAt); persistErr != nil {
				return nil, persistErr
			}
			return nil, executeErr
		}
		if err := s.devices.ensureDeviceControlAvailable(ctx, device); err != nil {
			executeErr := fmt.Errorf("第 %d 个动作的目标设备 %s 不可执行: %w", index+1, device.Name, err)
			actionResults := []model.SmartSceneActionResult{{
				DeviceKey: action.DeviceKey,
				Command:   action.Command,
				Status:    "failed",
				Message:   executeErr.Error(),
			}}
			if _, persistErr := s.persistExecution(ctx, scene, input, triggerSource, "failed", executeErr.Error(), actionResults, startedAt); persistErr != nil {
				return nil, persistErr
			}
			return nil, executeErr
		}
		if err := s.devices.ensureDeviceAccess(ctx, scene.TenantCode, device.ID, deviceAccessLevelControl); err != nil {
			executeErr := fmt.Errorf("第 %d 个动作无权控制设备 %s: %w", index+1, device.Name, err)
			actionResults := []model.SmartSceneActionResult{{
				DeviceKey: action.DeviceKey,
				Command:   action.Command,
				Status:    "failed",
				Message:   executeErr.Error(),
			}}
			if _, persistErr := s.persistExecution(ctx, scene, input, triggerSource, "failed", executeErr.Error(), actionResults, startedAt); persistErr != nil {
				return nil, persistErr
			}
			return nil, executeErr
		}
		devices = append(devices, device)
	}

	actionResults := make([]model.SmartSceneActionResult, 0, len(scene.Actions))
	for index, action := range scene.Actions {
		result, err := s.devices.ControlDevice(ctx, devices[index].ID, DeviceControlInput{Command: action.Command})
		if err != nil {
			executeErr := fmt.Errorf("第 %d 个动作执行失败: %w", index+1, err)
			actionResults = append(actionResults, model.SmartSceneActionResult{
				DeviceKey: action.DeviceKey,
				Command:   action.Command,
				Status:    "failed",
				Message:   executeErr.Error(),
			})
			if _, persistErr := s.persistExecution(ctx, scene, input, triggerSource, "failed", executeErr.Error(), actionResults, startedAt); persistErr != nil {
				return nil, persistErr
			}
			return nil, executeErr
		}
		actionResults = append(actionResults, model.SmartSceneActionResult{
			DeviceKey: action.DeviceKey,
			Command:   action.Command,
			Status:    "success",
			Message:   result.ResultMessage,
		})
	}

	message := fmt.Sprintf("场景“%s”执行成功，共完成 %d 个设备动作。", scene.Name, len(scene.Actions))
	execution, err := s.persistExecution(ctx, scene, input, triggerSource, "success", message, actionResults, startedAt)
	if err != nil {
		return nil, err
	}

	return &SceneExecuteResult{
		Scene:         scene,
		Execution:     execution,
		ActionResults: actionResults,
		Message:       message,
	}, nil
}

// ensureSceneCodeUnique 负责保证场景编码在当前工作空间内唯一，避免定时任务命中错误场景。
func (s *SceneService) ensureSceneCodeUnique(
	ctx context.Context,
	tenantCode string,
	sceneCode string,
	excludeID uint,
) error {
	dbQuery := s.db.WithContext(ctx).Model(&model.SmartScene{}).
		Where("tenant_code = ? AND scene_code = ?", tenantCode, strings.TrimSpace(sceneCode))
	if excludeID > 0 {
		dbQuery = dbQuery.Where("id <> ?", excludeID)
	}

	var count int64
	if err := dbQuery.Count(&count).Error; err != nil {
		return fmt.Errorf("校验场景编码失败: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("当前工作空间已存在场景编码 %s", strings.TrimSpace(sceneCode))
	}

	return nil
}

// persistExecution 负责统一写入场景执行结果，并同步最近结果与累计执行次数。
func (s *SceneService) persistExecution(
	ctx context.Context,
	scene *model.SmartScene,
	input SceneExecuteInput,
	triggerSource string,
	status string,
	message string,
	actionResults []model.SmartSceneActionResult,
	startedAt time.Time,
) (*model.SmartSceneExecution, error) {
	executedAt := time.Now()
	execution := &model.SmartSceneExecution{
		TenantCode:    scene.TenantCode,
		SceneID:       scene.ID,
		SceneCode:     scene.SceneCode,
		TriggerSource: triggerSource,
		ResultStatus:  status,
		ResultMessage: message,
		ActionResults: actionResults,
		ExecutedBy:    strings.TrimSpace(input.ExecutedBy),
		DurationMS:    int(time.Since(startedAt).Milliseconds()),
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(execution).Error; err != nil {
			return fmt.Errorf("写入场景执行记录失败: %w", err)
		}

		scene.LastResult = message
		scene.LastExecutedAt = &executedAt
		scene.ExecuteCount++
		if err := tx.Save(scene).Error; err != nil {
			return fmt.Errorf("更新场景执行结果失败: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return execution, nil
}

// getScopedScene 负责按当前工作空间读取场景，统一拦截跨租户访问。
func (s *SceneService) getScopedScene(ctx context.Context, sceneID uint) (*model.SmartScene, error) {
	var scene model.SmartScene
	if err := s.db.WithContext(ctx).Where("id = ?", sceneID).First(&scene).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("场景不存在")
		}

		return nil, fmt.Errorf("查询场景失败: %w", err)
	}

	tenantCode, err := s.resolveTenantCode(ctx, "")
	if err != nil {
		return nil, err
	}
	if normalizeTenantCode(scene.TenantCode) != tenantCode {
		return nil, newAccessError("当前工作空间下未找到目标场景")
	}

	return &scene, nil
}

// resolveTenantCode 负责解析当前场景请求应使用的工作空间。
func (s *SceneService) resolveTenantCode(ctx context.Context, requestedTenantCode string) (string, error) {
	return resolveScopedTenantCode(ctx, s.db, s.redis, requestedTenantCode)
}

// normalizeSceneStatus 负责标准化场景状态筛选值。
func normalizeSceneStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "enabled", "disabled":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return ""
	}
}

// normalizeSceneStatusOrDefault 负责标准化场景状态并提供默认值。
func normalizeSceneStatusOrDefault(status string) string {
	if normalized := normalizeSceneStatus(status); normalized != "" {
		return normalized
	}

	return "disabled"
}

// normalizeSceneTriggerType 负责标准化场景触发类型筛选值。
func normalizeSceneTriggerType(triggerType string) string {
	switch strings.ToLower(strings.TrimSpace(triggerType)) {
	case "manual", "schedule", "device-event":
		return strings.ToLower(strings.TrimSpace(triggerType))
	default:
		return ""
	}
}

// normalizeSceneTriggerTypeOrDefault 负责标准化场景触发类型并提供默认值。
func normalizeSceneTriggerTypeOrDefault(triggerType string) string {
	if normalized := normalizeSceneTriggerType(triggerType); normalized != "" {
		return normalized
	}

	return "manual"
}

// normalizeSceneTriggerSource 负责标准化场景执行来源。
func normalizeSceneTriggerSource(triggerSource string) string {
	normalized := strings.TrimSpace(triggerSource)
	if normalized == "" {
		return "api-debugger"
	}

	return normalized
}

// normalizeSceneActions 负责清洗场景动作，只保留支持的设备开关命令。
func normalizeSceneActions(actions []model.SmartSceneAction) []model.SmartSceneAction {
	normalized := make([]model.SmartSceneAction, 0, len(actions))
	for _, action := range actions {
		deviceKey := strings.TrimSpace(action.DeviceKey)
		command := strings.ToLower(strings.TrimSpace(action.Command))
		if deviceKey == "" || (command != "turn_on" && command != "turn_off") {
			continue
		}
		normalized = append(normalized, model.SmartSceneAction{DeviceKey: deviceKey, Command: command})
	}
	return normalized
}

// validateSceneActions 负责拒绝目标为空或控制命令不受支持的场景动作。
func validateSceneActions(input, normalized []model.SmartSceneAction) error {
	if len(input) != len(normalized) {
		return fmt.Errorf("场景动作仅支持填写目标设备，并使用 turn_on 或 turn_off 命令")
	}
	return nil
}
