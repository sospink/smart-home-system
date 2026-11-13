package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// AuditService 负责写入与查询关键操作审计日志。
type AuditService struct {
	db          *gorm.DB
	redisClient *redis.Client
}

// NewAuditService 负责创建审计日志服务。
func NewAuditService(db *gorm.DB, redisClient *redis.Client) *AuditService {
	return &AuditService{db: db, redisClient: redisClient}
}

// AuditLogInput 描述写入审计日志时需要的字段。
type AuditLogInput struct {
	TenantCode string
	UserID     uint
	Username   string
	RoleCode   string
	Action     string
	Resource   string
	Method     string
	Path       string
	StatusCode int
	ClientIP   string
	UserAgent  string
	Detail     string
}

// AuditLogItem 描述审计日志列表项，供前端展示使用。
type AuditLogItem struct {
	ID         uint      `json:"id"`
	TenantCode string    `json:"tenant_code"`
	UserID     uint      `json:"user_id"`
	Username   string    `json:"username"`
	RoleCode   string    `json:"role_code"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	StatusCode int       `json:"status_code"`
	ClientIP   string    `json:"client_ip"`
	UserAgent  string    `json:"user_agent"`
	Detail     string    `json:"detail"`
	CreatedAt  time.Time `json:"created_at"`
}

// AuditLogQuery 描述审计日志服务端分页和组合筛选条件。
type AuditLogQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	Username   string
	Action     string
	Resource   string
	Result     string
	StartAt    string
	EndAt      string
	TenantCode string
}

// AuditLogQueryResult 描述审计日志分页、统计和筛选候选项。
type AuditLogQueryResult struct {
	Items         []AuditLogItem `json:"items"`
	Total         int64          `json:"total"`
	Page          int            `json:"page"`
	PageSize      int            `json:"page_size"`
	SuccessCount  int64          `json:"success_count"`
	FailedCount   int64          `json:"failed_count"`
	ActionOptions []string       `json:"action_options"`
}

// CreateLog 负责写入单条审计日志。
func (s *AuditService) CreateLog(ctx context.Context, input AuditLogInput) error {
	tenantCode, err := s.resolveAuditTenantCode(ctx, input.TenantCode)
	if err != nil {
		return fmt.Errorf("解析审计日志工作空间失败: %w", err)
	}

	logItem := &model.AuditLog{
		TenantCode: tenantCode,
		UserID:     input.UserID,
		Username:   strings.TrimSpace(input.Username),
		RoleCode:   strings.TrimSpace(input.RoleCode),
		Action:     strings.TrimSpace(input.Action),
		Resource:   strings.TrimSpace(input.Resource),
		Method:     strings.TrimSpace(input.Method),
		Path:       strings.TrimSpace(input.Path),
		StatusCode: input.StatusCode,
		ClientIP:   strings.TrimSpace(input.ClientIP),
		UserAgent:  strings.TrimSpace(input.UserAgent),
		Detail:     strings.TrimSpace(input.Detail),
	}

	// 审计日志默认允许匿名记录，便于覆盖登录失败等场景。
	if err := s.db.WithContext(ctx).Create(logItem).Error; err != nil {
		return fmt.Errorf("写入审计日志失败: %w", err)
	}

	return nil
}

// ListLogs 负责返回最近的审计日志列表。
func (s *AuditService) ListLogs(ctx context.Context, limit int) ([]AuditLogItem, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	result, err := s.QueryLogs(ctx, AuditLogQuery{Page: 1, PageSize: limit})
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

// QueryLogs 负责按当前工作空间执行审计日志分页、组合筛选和汇总统计。
func (s *AuditService) QueryLogs(ctx context.Context, query AuditLogQuery) (*AuditLogQueryResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveScopedTenantCode(ctx, s.db, s.redisClient, query.TenantCode)
	if err != nil {
		return nil, err
	}

	startAt, endAt, err := parseAuditTimeRange(query.StartAt, query.EndAt)
	if err != nil {
		return nil, err
	}

	resultFilter := strings.ToLower(strings.TrimSpace(query.Result))
	if resultFilter != "" && resultFilter != "success" && resultFilter != "failed" {
		return nil, fmt.Errorf("审计结果筛选仅支持 success 或 failed")
	}

	filteredQuery := s.db.WithContext(ctx).
		Model(&model.AuditLog{}).
		Where("tenant_code = ?", tenantCode)
	filteredQuery = applyAuditLogFilters(filteredQuery, query, resultFilter, startAt, endAt)

	type auditLogStats struct {
		Total        int64 `gorm:"column:total"`
		SuccessCount int64 `gorm:"column:success_count"`
		FailedCount  int64 `gorm:"column:failed_count"`
	}
	var stats auditLogStats
	if err := filteredQuery.Session(&gorm.Session{}).
		Select(`COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN status_code >= 200 AND status_code < 300 THEN 1 ELSE 0 END), 0) AS success_count,
			COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS failed_count`).
		Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("统计审计日志失败: %w", err)
	}

	var logs []model.AuditLog
	if err := filteredQuery.Session(&gorm.Session{}).
		Order("id desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("查询审计日志失败: %w", err)
	}

	items := make([]AuditLogItem, 0, len(logs))
	for _, logItem := range logs {
		items = append(items, toAuditLogItem(logItem))
	}

	var actionOptions []string
	if err := s.db.WithContext(ctx).
		Model(&model.AuditLog{}).
		Where("tenant_code = ? AND action <> ?", tenantCode, "").
		Distinct("action").
		Order("action asc").
		Pluck("action", &actionOptions).Error; err != nil {
		return nil, fmt.Errorf("查询审计操作类型失败: %w", err)
	}

	return &AuditLogQueryResult{
		Items:         items,
		Total:         stats.Total,
		Page:          page,
		PageSize:      pageSize,
		SuccessCount:  stats.SuccessCount,
		FailedCount:   stats.FailedCount,
		ActionOptions: actionOptions,
	}, nil
}

// resolveAuditTenantCode 负责为登录用户解析真实会话工作空间，并为匿名日志保留明确兜底。
func (s *AuditService) resolveAuditTenantCode(ctx context.Context, requestedTenantCode string) (string, error) {
	if claims, ok := auth.ClaimsFromContext(ctx); ok && claims.UserID > 0 {
		return resolveCurrentTenantCode(ctx, s.db, s.redisClient)
	}
	// 未登录链路只接受服务端调用方传入的可信租户值，HTTP 客户端头不会直接进入此字段。
	if tenantCode := normalizeTenantCode(requestedTenantCode); tenantCode != "" {
		return tenantCode, nil
	}
	return defaultTenantCode, nil
}

// applyAuditLogFilters 负责集中应用参数化筛选，避免列表和统计口径不一致。
func applyAuditLogFilters(
	dbQuery *gorm.DB,
	query AuditLogQuery,
	resultFilter string,
	startAt *time.Time,
	endAt *time.Time,
) *gorm.DB {
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"username LIKE ? OR action LIKE ? OR resource LIKE ? OR path LIKE ? OR detail LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}
	if username := strings.TrimSpace(query.Username); username != "" {
		dbQuery = dbQuery.Where("username LIKE ?", "%"+username+"%")
	}
	if action := strings.TrimSpace(query.Action); action != "" {
		dbQuery = dbQuery.Where("action = ?", action)
	}
	if resource := strings.TrimSpace(query.Resource); resource != "" {
		dbQuery = dbQuery.Where("resource LIKE ?", "%"+resource+"%")
	}
	switch resultFilter {
	case "success":
		dbQuery = dbQuery.Where("status_code >= ? AND status_code < ?", 200, 300)
	case "failed":
		dbQuery = dbQuery.Where("status_code >= ?", 400)
	}
	if startAt != nil {
		dbQuery = dbQuery.Where("created_at >= ?", *startAt)
	}
	if endAt != nil {
		dbQuery = dbQuery.Where("created_at <= ?", *endAt)
	}
	return dbQuery
}

// parseAuditTimeRange 负责解析 RFC3339 时间范围并校验起止顺序。
func parseAuditTimeRange(startValue string, endValue string) (*time.Time, *time.Time, error) {
	parseValue := func(fieldName string, value string) (*time.Time, error) {
		trimmedValue := strings.TrimSpace(value)
		if trimmedValue == "" {
			return nil, nil
		}
		parsed, err := time.Parse(time.RFC3339Nano, trimmedValue)
		if err != nil {
			return nil, fmt.Errorf("%s不是合法的 RFC3339 时间", fieldName)
		}
		return &parsed, nil
	}

	startAt, err := parseValue("开始时间", startValue)
	if err != nil {
		return nil, nil, err
	}
	endAt, err := parseValue("结束时间", endValue)
	if err != nil {
		return nil, nil, err
	}
	if startAt != nil && endAt != nil && startAt.After(*endAt) {
		return nil, nil, fmt.Errorf("开始时间不能晚于结束时间")
	}
	return startAt, endAt, nil
}

// toAuditLogItem 负责把审计持久化模型转换为稳定的接口结构。
func toAuditLogItem(logItem model.AuditLog) AuditLogItem {
	return AuditLogItem{
		ID:         logItem.ID,
		TenantCode: logItem.TenantCode,
		UserID:     logItem.UserID,
		Username:   logItem.Username,
		RoleCode:   logItem.RoleCode,
		Action:     logItem.Action,
		Resource:   logItem.Resource,
		Method:     logItem.Method,
		Path:       logItem.Path,
		StatusCode: logItem.StatusCode,
		ClientIP:   logItem.ClientIP,
		UserAgent:  logItem.UserAgent,
		Detail:     logItem.Detail,
		CreatedAt:  logItem.CreatedAt,
	}
}
