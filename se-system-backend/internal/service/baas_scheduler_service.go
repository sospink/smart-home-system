package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// BaaSSchedulerService 负责分钟级定时任务管理与执行调度。
type BaaSSchedulerService struct {
	db      *gorm.DB
	redis   *redis.Client
	devices *DeviceService
	data    *DataService
	scenes  *SceneService

	mu      sync.Mutex
	running bool
}

// NewBaaSSchedulerService 负责创建定时任务服务。
func NewBaaSSchedulerService(
	db *gorm.DB,
	redisClient *redis.Client,
	dependencies ...any,
) *BaaSSchedulerService {
	service := &BaaSSchedulerService{db: db, redis: redisClient}
	for _, dependency := range dependencies {
		switch value := dependency.(type) {
		case *DeviceService:
			service.devices = value
		case *DataService:
			service.data = value
		case *SceneService:
			service.scenes = value
		}
	}
	return service
}

// BaaSScheduledTaskListQuery 描述定时任务列表查询参数。
type BaaSScheduledTaskListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	TaskType string
	Status   string
}

// BaaSScheduledTaskItem 描述定时任务列表项。
type BaaSScheduledTaskItem struct {
	ID              uint    `json:"id"`
	TenantCode      string  `json:"tenant_code"`
	Name            string  `json:"name"`
	TaskCode        string  `json:"task_code"`
	TaskType        string  `json:"task_type"`
	Status          string  `json:"status"`
	IntervalMinutes int     `json:"interval_minutes"`
	TargetValue     string  `json:"target_value"`
	ActionValue     string  `json:"action_value"`
	ActionSummary   string  `json:"action_summary"`
	LastStatus      string  `json:"last_status"`
	LastResult      string  `json:"last_result"`
	RunCount        int     `json:"run_count"`
	CreatedBy       string  `json:"created_by"`
	LastRunAt       *string `json:"last_run_at"`
	NextRunAt       *string `json:"next_run_at"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

// BaaSScheduledTaskListResult 描述定时任务分页结果。
type BaaSScheduledTaskListResult struct {
	Items    []BaaSScheduledTaskItem `json:"items"`
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Summary  BaaSSchedulerSummary    `json:"summary"`
}

// BaaSScheduledTaskInput 描述创建与编辑定时任务的输入。
type BaaSScheduledTaskInput struct {
	Name            string `json:"name"`
	TaskCode        string `json:"task_code"`
	TaskType        string `json:"task_type"`
	Status          string `json:"status"`
	IntervalMinutes int    `json:"interval_minutes"`
	TargetValue     string `json:"target_value"`
	ActionValue     string `json:"action_value"`
	ActionSummary   string `json:"action_summary"`
	CreatedBy       string `json:"created_by"`
}

// BaaSSchedulerSummary 描述定时任务页顶部统计信息。
type BaaSSchedulerSummary struct {
	TotalCount  int64 `json:"total_count"`
	ActiveCount int64 `json:"active_count"`
	PausedCount int64 `json:"paused_count"`
	MinuteFloor int   `json:"minute_floor"`
}

// Start 负责启动后台分钟级调度循环。
func (s *BaaSSchedulerService) Start(ctx context.Context) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = s.runDueTasks(context.Background(), time.Now())
			}
		}
	}()
}

// ListTasks 负责返回定时任务分页结果。
func (s *BaaSSchedulerService) ListTasks(
	ctx context.Context,
	query BaaSScheduledTaskListQuery,
) (*BaaSScheduledTaskListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{}).Where("tenant_code = ?", tenantCode)
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"name LIKE ? OR task_code LIKE ? OR target_value LIKE ? OR action_summary LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	taskType := normalizeSchedulerTaskType(query.TaskType)
	if taskType != "" {
		dbQuery = dbQuery.Where("task_type = ?", taskType)
	}

	status := normalizeSchedulerStatus(query.Status)
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计定时任务总数失败: %w", err)
	}

	var tasks []model.BaaSScheduledTask
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("查询定时任务列表失败: %w", err)
	}

	items := make([]BaaSScheduledTaskItem, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, toBaaSScheduledTaskItem(task))
	}

	summary, err := s.GetSummary(ctx)
	if err != nil {
		return nil, err
	}

	return &BaaSScheduledTaskListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Summary:  *summary,
	}, nil
}

// CreateTask 负责创建定时任务。
func (s *BaaSSchedulerService) CreateTask(
	ctx context.Context,
	input BaaSScheduledTaskInput,
) (*BaaSScheduledTaskItem, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	task, err := s.buildBaaSScheduledTaskModel(ctx, tenantCode, input, 0)
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Create(task).Error; err != nil {
		return nil, fmt.Errorf("创建定时任务失败: %w", err)
	}

	item := toBaaSScheduledTaskItem(*task)
	return &item, nil
}

// UpdateTask 负责保存定时任务配置。
func (s *BaaSSchedulerService) UpdateTask(
	ctx context.Context,
	taskID uint,
	input BaaSScheduledTaskInput,
) (*BaaSScheduledTaskItem, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var task model.BaaSScheduledTask
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", taskID).
		First(&task).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标定时任务")
		}
		return nil, fmt.Errorf("查询定时任务失败: %w", err)
	}

	nextTask, err := s.buildBaaSScheduledTaskModel(ctx, tenantCode, input, taskID)
	if err != nil {
		return nil, err
	}

	task.TenantCode = tenantCode
	task.Name = nextTask.Name
	task.TaskCode = nextTask.TaskCode
	task.TaskType = nextTask.TaskType
	task.Status = nextTask.Status
	task.IntervalMinutes = nextTask.IntervalMinutes
	task.TargetValue = nextTask.TargetValue
	task.ActionValue = nextTask.ActionValue
	task.ActionSummary = nextTask.ActionSummary
	task.CreatedBy = nextTask.CreatedBy
	if task.Status == "active" {
		nextRunAt := time.Now().Add(time.Duration(task.IntervalMinutes) * time.Minute).Truncate(time.Minute)
		task.NextRunAt = &nextRunAt
	} else {
		task.NextRunAt = nil
	}

	if err := s.db.WithContext(ctx).Save(&task).Error; err != nil {
		return nil, fmt.Errorf("保存定时任务失败: %w", err)
	}

	item := toBaaSScheduledTaskItem(task)
	return &item, nil
}

// DeleteTask 负责删除定时任务。
func (s *BaaSSchedulerService) DeleteTask(ctx context.Context, taskID uint) error {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return err
	}

	result := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Delete(&model.BaaSScheduledTask{}, taskID)
	if result.Error != nil {
		return fmt.Errorf("删除定时任务失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return newAccessError("当前工作空间下未找到目标定时任务")
	}
	return nil
}

// RunTaskNow 负责立即执行一次定时任务。
func (s *BaaSSchedulerService) RunTaskNow(
	ctx context.Context,
	taskID uint,
) (*BaaSScheduledTaskItem, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	task, err := s.executeTask(ctx, tenantCode, taskID, time.Now(), "手动")
	if err != nil {
		return nil, err
	}
	item := toBaaSScheduledTaskItem(*task)
	return &item, nil
}

// GetSummary 负责返回定时任务页顶部统计信息。
func (s *BaaSSchedulerService) GetSummary(ctx context.Context) (*BaaSSchedulerSummary, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var total int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{}).
		Where("tenant_code = ?", tenantCode).
		Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计定时任务总数失败: %w", err)
	}

	var active int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{}).
		Where("tenant_code = ?", tenantCode).
		Where("status = ?", "active").
		Count(&active).Error; err != nil {
		return nil, fmt.Errorf("统计启用定时任务数量失败: %w", err)
	}

	var paused int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{}).
		Where("tenant_code = ?", tenantCode).
		Where("status = ?", "paused").
		Count(&paused).Error; err != nil {
		return nil, fmt.Errorf("统计暂停定时任务数量失败: %w", err)
	}

	return &BaaSSchedulerSummary{
		TotalCount:  total,
		ActiveCount: active,
		PausedCount: paused,
		MinuteFloor: 1,
	}, nil
}

func (s *BaaSSchedulerService) runDueTasks(ctx context.Context, now time.Time) error {
	var dueTasks []model.BaaSScheduledTask
	if err := s.db.WithContext(ctx).
		Where("status = ?", "active").
		Where("next_run_at IS NOT NULL").
		Where("next_run_at <= ?", now).
		Order("next_run_at asc").
		Find(&dueTasks).Error; err != nil {
		return fmt.Errorf("查询待执行定时任务失败: %w", err)
	}

	for _, task := range dueTasks {
		// 单个任务失败时已经落库失败结果，继续执行其它到期任务，避免一个坏任务阻塞全局调度。
		_, _ = s.executeTask(ctx, task.TenantCode, task.ID, now, "自动调度")
	}

	return nil
}

func (s *BaaSSchedulerService) executeTask(
	ctx context.Context,
	tenantCode string,
	taskID uint,
	executedAt time.Time,
	triggerLabel string,
) (*model.BaaSScheduledTask, error) {
	var task model.BaaSScheduledTask
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", taskID).
		First(&task).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标定时任务")
		}
		return nil, fmt.Errorf("查询定时任务失败: %w", err)
	}

	nextRunAt := executedAt.Add(time.Duration(task.IntervalMinutes) * time.Minute).Truncate(time.Minute)
	task.RunCount++
	task.LastRunAt = &executedAt
	if task.Status == "active" {
		task.NextRunAt = &nextRunAt
	} else {
		task.NextRunAt = nil
	}

	internalCtx := withInternalTenant(ctx, tenantCode)
	resultMessage, executeErr := s.executeTaskAction(internalCtx, task)
	if executeErr != nil {
		task.LastStatus = "failed"
		task.LastResult = fmt.Sprintf("%s失败：%s", triggerLabel, executeErr.Error())
	} else {
		task.LastStatus = "success"
		task.LastResult = fmt.Sprintf("%s成功：%s", triggerLabel, resultMessage)
	}

	if err := s.db.WithContext(ctx).Save(&task).Error; err != nil {
		return nil, fmt.Errorf("更新定时任务执行状态失败: %w", err)
	}
	if executeErr != nil {
		return &task, executeErr
	}
	return &task, nil
}

// executeTaskAction 负责按任务类型调用真实业务服务，不再用固定成功文本代替执行动作。
func (s *BaaSSchedulerService) executeTaskAction(
	ctx context.Context,
	task model.BaaSScheduledTask,
) (string, error) {
	switch task.TaskType {
	case "device-control":
		if s.devices == nil {
			return "", fmt.Errorf("设备控制执行器未初始化")
		}
		var device model.Device
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ?", task.TenantCode).
			Where("product_key = ? OR external_device_id = ?", task.TargetValue, task.TargetValue).
			First(&device).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return "", fmt.Errorf("未找到目标设备 %s", task.TargetValue)
			}
			return "", fmt.Errorf("查询目标设备失败: %w", err)
		}
		result, err := s.devices.ControlDevice(ctx, device.ID, DeviceControlInput{Command: task.ActionValue})
		if err != nil {
			return "", err
		}
		return result.ResultMessage, nil
	case "data-collect":
		if s.data == nil {
			return "", fmt.Errorf("数据采集执行器未初始化")
		}
		result, err := s.data.RunCollectionRuleByCode(ctx, task.TargetValue)
		if err != nil {
			return "", err
		}
		return result.Message, nil
	case "scene-trigger":
		if s.scenes == nil {
			return "", fmt.Errorf("场景执行器未初始化")
		}
		var scene model.SmartScene
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ? AND scene_code = ?", task.TenantCode, task.TargetValue).
			First(&scene).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return "", fmt.Errorf("未找到目标场景 %s", task.TargetValue)
			}
			return "", fmt.Errorf("查询目标场景失败: %w", err)
		}
		result, err := s.scenes.ExecuteScene(ctx, scene.ID, SceneExecuteInput{
			TriggerSource: "scheduler",
			ExecutedBy:    task.CreatedBy,
		})
		if err != nil {
			return "", err
		}
		return result.Message, nil
	default:
		return "", fmt.Errorf("不支持的定时任务类型")
	}
}

func (s *BaaSSchedulerService) buildBaaSScheduledTaskModel(
	ctx context.Context,
	tenantCode string,
	input BaaSScheduledTaskInput,
	currentTaskID uint,
) (*model.BaaSScheduledTask, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("任务名称不能为空")
	}

	taskCode := strings.TrimSpace(input.TaskCode)
	if taskCode == "" {
		taskCode = strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	}
	taskCode = strings.ReplaceAll(taskCode, "_", "-")

	taskType := normalizeSchedulerTaskType(input.TaskType)
	if taskType == "" {
		taskType = "device-control"
	}

	status := normalizeSchedulerStatus(input.Status)
	if status == "" {
		// 缺省配置保持暂停，避免漏传状态后自动控制真实设备。
		status = "paused"
	}

	intervalMinutes := input.IntervalMinutes
	if intervalMinutes <= 0 {
		intervalMinutes = 5
	}

	targetValue := strings.TrimSpace(input.TargetValue)
	if targetValue == "" {
		return nil, fmt.Errorf("目标对象不能为空")
	}
	actionValue := strings.TrimSpace(input.ActionValue)
	if taskType == "device-control" && actionValue == "" {
		return nil, fmt.Errorf("设备定时控制必须选择控制动作")
	}
	if taskType == "device-control" {
		var device model.Device
		if err := s.db.WithContext(ctx).
			Where("tenant_code = ?", tenantCode).
			Where("product_key = ? OR external_device_id = ?", targetValue, targetValue).
			First(&device).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, fmt.Errorf("当前工作空间下未找到目标设备")
			}
			return nil, fmt.Errorf("查询定时控制目标失败: %w", err)
		}
		if s.devices == nil {
			return nil, fmt.Errorf("设备控制执行器未初始化")
		}
		if err := s.devices.ensureDeviceControlAvailable(ctx, device); err != nil {
			return nil, fmt.Errorf("目标设备不可执行定时控制: %w", err)
		}
		if err := s.devices.ensureDeviceAccess(ctx, tenantCode, device.ID, deviceAccessLevelControl); err != nil {
			return nil, fmt.Errorf("当前账号无权配置目标设备的定时控制: %w", err)
		}
	}
	actionSummary := strings.TrimSpace(input.ActionSummary)
	if actionSummary == "" {
		actionSummary = "执行预定义的分钟级自动化任务"
	}

	var nextRunAt *time.Time
	if status == "active" {
		computed := time.Now().Add(time.Duration(intervalMinutes) * time.Minute).Truncate(time.Minute)
		nextRunAt = &computed
	}

	var duplicateCount int64
	query := s.db.WithContext(ctx).
		Model(&model.BaaSScheduledTask{}).
		Where("tenant_code = ?", tenantCode).
		Where("task_code = ?", taskCode)
	if currentTaskID > 0 {
		query = query.Where("id <> ?", currentTaskID)
	}
	if err := query.Count(&duplicateCount).Error; err != nil {
		return nil, fmt.Errorf("检查定时任务编码唯一性失败: %w", err)
	}
	if duplicateCount > 0 {
		return nil, fmt.Errorf("当前工作空间下定时任务编码已存在，请更换后重试")
	}

	return &model.BaaSScheduledTask{
		TenantCode:      tenantCode,
		Name:            name,
		TaskCode:        taskCode,
		TaskType:        taskType,
		Status:          status,
		IntervalMinutes: intervalMinutes,
		TargetValue:     targetValue,
		ActionValue:     actionValue,
		ActionSummary:   actionSummary,
		CreatedBy:       strings.TrimSpace(input.CreatedBy),
		NextRunAt:       nextRunAt,
	}, nil
}

func normalizeSchedulerTaskType(value string) string {
	switch strings.TrimSpace(value) {
	case "device-control", "data-collect", "scene-trigger":
		return strings.TrimSpace(value)
	default:
		return ""
	}
}

func normalizeSchedulerStatus(value string) string {
	switch strings.TrimSpace(value) {
	case "active", "paused":
		return strings.TrimSpace(value)
	default:
		return ""
	}
}

func toBaaSScheduledTaskItem(task model.BaaSScheduledTask) BaaSScheduledTaskItem {
	var lastRunAt *string
	if task.LastRunAt != nil {
		formatted := task.LastRunAt.Format(time.RFC3339)
		lastRunAt = &formatted
	}

	var nextRunAt *string
	if task.NextRunAt != nil {
		formatted := task.NextRunAt.Format(time.RFC3339)
		nextRunAt = &formatted
	}

	return BaaSScheduledTaskItem{
		ID:              task.ID,
		TenantCode:      task.TenantCode,
		Name:            task.Name,
		TaskCode:        task.TaskCode,
		TaskType:        task.TaskType,
		Status:          task.Status,
		IntervalMinutes: task.IntervalMinutes,
		TargetValue:     task.TargetValue,
		ActionValue:     task.ActionValue,
		ActionSummary:   task.ActionSummary,
		LastStatus:      task.LastStatus,
		LastResult:      task.LastResult,
		RunCount:        task.RunCount,
		CreatedBy:       task.CreatedBy,
		LastRunAt:       lastRunAt,
		NextRunAt:       nextRunAt,
		CreatedAt:       task.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       task.UpdatedAt.Format(time.RFC3339),
	}
}
