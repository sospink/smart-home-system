package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

// BaaSSchedulerService 负责分钟级定时任务管理与执行调度。
type BaaSSchedulerService struct {
	db *gorm.DB

	mu      sync.Mutex
	running bool
}

// NewBaaSSchedulerService 负责创建定时任务服务。
func NewBaaSSchedulerService(db *gorm.DB) *BaaSSchedulerService {
	return &BaaSSchedulerService{db: db}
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
	Name            string  `json:"name"`
	TaskCode        string  `json:"task_code"`
	TaskType        string  `json:"task_type"`
	Status          string  `json:"status"`
	IntervalMinutes int     `json:"interval_minutes"`
	TargetValue     string  `json:"target_value"`
	ActionSummary   string  `json:"action_summary"`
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

	dbQuery := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{})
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
	task, err := buildBaaSScheduledTaskModel(input)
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
	var task model.BaaSScheduledTask
	if err := s.db.WithContext(ctx).First(&task, taskID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("定时任务不存在")
		}
		return nil, fmt.Errorf("查询定时任务失败: %w", err)
	}

	nextTask, err := buildBaaSScheduledTaskModel(input)
	if err != nil {
		return nil, err
	}

	task.Name = nextTask.Name
	task.TaskCode = nextTask.TaskCode
	task.TaskType = nextTask.TaskType
	task.Status = nextTask.Status
	task.IntervalMinutes = nextTask.IntervalMinutes
	task.TargetValue = nextTask.TargetValue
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
	if err := s.db.WithContext(ctx).Delete(&model.BaaSScheduledTask{}, taskID).Error; err != nil {
		return fmt.Errorf("删除定时任务失败: %w", err)
	}
	return nil
}

// RunTaskNow 负责立即执行一次定时任务。
func (s *BaaSSchedulerService) RunTaskNow(
	ctx context.Context,
	taskID uint,
) (*BaaSScheduledTaskItem, error) {
	task, err := s.executeTask(ctx, taskID, time.Now(), "手动执行成功")
	if err != nil {
		return nil, err
	}
	item := toBaaSScheduledTaskItem(*task)
	return &item, nil
}

// GetSummary 负责返回定时任务页顶部统计信息。
func (s *BaaSSchedulerService) GetSummary(ctx context.Context) (*BaaSSchedulerSummary, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计定时任务总数失败: %w", err)
	}

	var active int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{}).
		Where("status = ?", "active").
		Count(&active).Error; err != nil {
		return nil, fmt.Errorf("统计启用定时任务数量失败: %w", err)
	}

	var paused int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSScheduledTask{}).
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
		if _, err := s.executeTask(ctx, task.ID, now, "自动调度执行成功"); err != nil {
			return err
		}
	}

	return nil
}

func (s *BaaSSchedulerService) executeTask(
	ctx context.Context,
	taskID uint,
	executedAt time.Time,
	result string,
) (*model.BaaSScheduledTask, error) {
	var task model.BaaSScheduledTask
	if err := s.db.WithContext(ctx).First(&task, taskID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("定时任务不存在")
		}
		return nil, fmt.Errorf("查询定时任务失败: %w", err)
	}

	nextRunAt := executedAt.Add(time.Duration(task.IntervalMinutes) * time.Minute).Truncate(time.Minute)
	task.RunCount++
	task.LastResult = result
	task.LastRunAt = &executedAt
	if task.Status == "active" {
		task.NextRunAt = &nextRunAt
	} else {
		task.NextRunAt = nil
	}

	if err := s.db.WithContext(ctx).Save(&task).Error; err != nil {
		return nil, fmt.Errorf("更新定时任务执行状态失败: %w", err)
	}
	return &task, nil
}

func buildBaaSScheduledTaskModel(input BaaSScheduledTaskInput) (*model.BaaSScheduledTask, error) {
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
		status = "active"
	}

	intervalMinutes := input.IntervalMinutes
	if intervalMinutes <= 0 {
		intervalMinutes = 5
	}

	targetValue := strings.TrimSpace(input.TargetValue)
	actionSummary := strings.TrimSpace(input.ActionSummary)
	if actionSummary == "" {
		actionSummary = "执行预定义的分钟级自动化任务"
	}

	var nextRunAt *time.Time
	if status == "active" {
		computed := time.Now().Add(time.Duration(intervalMinutes) * time.Minute).Truncate(time.Minute)
		nextRunAt = &computed
	}

	return &model.BaaSScheduledTask{
		Name:            name,
		TaskCode:        taskCode,
		TaskType:        taskType,
		Status:          status,
		IntervalMinutes: intervalMinutes,
		TargetValue:     targetValue,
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
		Name:            task.Name,
		TaskCode:        task.TaskCode,
		TaskType:        task.TaskType,
		Status:          task.Status,
		IntervalMinutes: task.IntervalMinutes,
		TargetValue:     task.TargetValue,
		ActionSummary:   task.ActionSummary,
		LastResult:      task.LastResult,
		RunCount:        task.RunCount,
		CreatedBy:       task.CreatedBy,
		LastRunAt:       lastRunAt,
		NextRunAt:       nextRunAt,
		CreatedAt:       task.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       task.UpdatedAt.Format(time.RFC3339),
	}
}
