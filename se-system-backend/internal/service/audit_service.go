package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

// AuditService 负责写入与查询关键操作审计日志。
type AuditService struct {
	db *gorm.DB
}

// NewAuditService 负责创建审计日志服务。
func NewAuditService(db *gorm.DB) *AuditService {
	return &AuditService{db: db}
}

// AuditLogInput 描述写入审计日志时需要的字段。
type AuditLogInput struct {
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

// CreateLog 负责写入单条审计日志。
func (s *AuditService) CreateLog(ctx context.Context, input AuditLogInput) error {
	logItem := &model.AuditLog{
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

	var logs []model.AuditLog
	if err := s.db.WithContext(ctx).
		Order("id desc").
		Limit(limit).
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("查询审计日志失败: %w", err)
	}

	result := make([]AuditLogItem, 0, len(logs))
	for _, logItem := range logs {
		result = append(result, AuditLogItem{
			ID:         logItem.ID,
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
		})
	}

	return result, nil
}
