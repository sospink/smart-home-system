package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DeviceModelService 负责设备模型定义的查询与 CRUD 操作。
type DeviceModelService struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewDeviceModelService 负责创建设备模型服务。
func NewDeviceModelService(db *gorm.DB, redisClient *redis.Client) *DeviceModelService {
	return &DeviceModelService{
		db:    db,
		redis: redisClient,
	}
}

// DeviceModelInput 描述设备模型的输入参数。
type DeviceModelInput struct {
	Name          string   `json:"name"`
	ModelCode     string   `json:"model_code"`
	Category      string   `json:"category"`
	PropertyCodes []string `json:"property_codes"`
	FunctionCodes []string `json:"function_codes"`
	EventCodes    []string `json:"event_codes"`
	Description   string   `json:"description"`
}

// DeviceModelListQuery 描述设备模型列表的筛选与分页参数。
type DeviceModelListQuery struct {
	Page     int
	PageSize int
	Keyword  string
	Category string
}

// DeviceModelItem 描述设备模型页展示项。
type DeviceModelItem struct {
	ID               uint     `json:"id"`
	TenantCode       string   `json:"tenant_code"`
	Name             string   `json:"name"`
	ModelCode        string   `json:"model_code"`
	Category         string   `json:"category"`
	PropertyCodes    []string `json:"property_codes"`
	FunctionCodes    []string `json:"function_codes"`
	EventCodes       []string `json:"event_codes"`
	Description      string   `json:"description"`
	BoundDeviceCount int      `json:"bound_device_count"`
	CreatedAt        string   `json:"created_at"`
	UpdatedAt        string   `json:"updated_at"`
}

// DeviceModelListResult 描述设备模型分页结果。
type DeviceModelListResult struct {
	Items    []DeviceModelItem `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// ListDeviceModels 负责返回设备模型分页结果。
func (s *DeviceModelService) ListDeviceModels(
	ctx context.Context,
	query DeviceModelListQuery,
) (*DeviceModelListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).
		Model(&model.DeviceModelDefinition{}).
		Where("tenant_code = ?", tenantCode)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where("name LIKE ? OR model_code LIKE ? OR description LIKE ?", likeKeyword, likeKeyword, likeKeyword)
	}

	category := strings.TrimSpace(query.Category)
	if category != "" {
		dbQuery = dbQuery.Where("category = ?", category)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计设备模型总数失败: %w", err)
	}

	var definitions []model.DeviceModelDefinition
	if err := dbQuery.
		Order("id asc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&definitions).Error; err != nil {
		return nil, fmt.Errorf("查询设备模型列表失败: %w", err)
	}

	items := make([]DeviceModelItem, 0, len(definitions))
	for _, definition := range definitions {
		item, err := s.toDeviceModelItem(ctx, definition)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return &DeviceModelListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateDeviceModel 负责创建设备模型定义。
func (s *DeviceModelService) CreateDeviceModel(
	ctx context.Context,
	input DeviceModelInput,
) (*DeviceModelItem, error) {
	tenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	definition, err := buildDeviceModelDefinition(input, tenantCode)
	if err != nil {
		return nil, err
	}

	var duplicateCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.DeviceModelDefinition{}).
		Where("tenant_code = ? AND model_code = ?", tenantCode, definition.ModelCode).
		Count(&duplicateCount).Error; err != nil {
		return nil, fmt.Errorf("校验设备模型编码失败: %w", err)
	}
	if duplicateCount > 0 {
		return nil, fmt.Errorf("当前工作空间已存在相同模型编码")
	}

	if err := s.db.WithContext(ctx).Create(definition).Error; err != nil {
		return nil, fmt.Errorf("创建设备模型失败: %w", err)
	}

	item, err := s.toDeviceModelItem(ctx, *definition)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// UpdateDeviceModel 负责更新设备模型定义。
func (s *DeviceModelService) UpdateDeviceModel(
	ctx context.Context,
	modelID uint,
	input DeviceModelInput,
) (*DeviceModelItem, error) {
	tenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return nil, err
	}

	var current model.DeviceModelDefinition
	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", modelID, tenantCode).
		First(&current).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("设备模型不存在")
		}

		return nil, fmt.Errorf("查询设备模型失败: %w", err)
	}

	nextDefinition, err := buildDeviceModelDefinition(input, tenantCode)
	if err != nil {
		return nil, err
	}

	var duplicateCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.DeviceModelDefinition{}).
		Where("tenant_code = ? AND model_code = ? AND id <> ?", tenantCode, nextDefinition.ModelCode, modelID).
		Count(&duplicateCount).Error; err != nil {
		return nil, fmt.Errorf("校验设备模型编码失败: %w", err)
	}
	if duplicateCount > 0 {
		return nil, fmt.Errorf("当前工作空间已存在相同模型编码")
	}

	current.Name = nextDefinition.Name
	current.TenantCode = nextDefinition.TenantCode
	current.ModelCode = nextDefinition.ModelCode
	current.Category = nextDefinition.Category
	current.PropertyCodes = nextDefinition.PropertyCodes
	current.FunctionCodes = nextDefinition.FunctionCodes
	current.EventCodes = nextDefinition.EventCodes
	current.Description = nextDefinition.Description

	if err := s.db.WithContext(ctx).Save(&current).Error; err != nil {
		return nil, fmt.Errorf("更新设备模型失败: %w", err)
	}

	item, err := s.toDeviceModelItem(ctx, current)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

// DeleteDeviceModel 负责删除设备模型定义。
func (s *DeviceModelService) DeleteDeviceModel(ctx context.Context, modelID uint) error {
	tenantCode, err := s.resolveTenantCode(ctx)
	if err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).
		Where("id = ? AND tenant_code = ?", modelID, tenantCode).
		Delete(&model.DeviceModelDefinition{}).Error; err != nil {
		return fmt.Errorf("删除设备模型失败: %w", err)
	}

	return nil
}

// buildDeviceModelDefinition 负责构建设备模型数据结构，避免路由层重复做序列化处理。
func buildDeviceModelDefinition(input DeviceModelInput, tenantCode string) (*model.DeviceModelDefinition, error) {
	propertyCodes, err := marshalStringList(normalizeStringList(input.PropertyCodes))
	if err != nil {
		return nil, fmt.Errorf("序列化设备属性失败: %w", err)
	}

	functionCodes, err := marshalStringList(normalizeStringList(input.FunctionCodes))
	if err != nil {
		return nil, fmt.Errorf("序列化设备功能点失败: %w", err)
	}

	eventCodes, err := marshalStringList(normalizeStringList(input.EventCodes))
	if err != nil {
		return nil, fmt.Errorf("序列化设备事件失败: %w", err)
	}

	return &model.DeviceModelDefinition{
		TenantCode:    tenantCode,
		Name:          strings.TrimSpace(input.Name),
		ModelCode:     strings.TrimSpace(input.ModelCode),
		Category:      strings.TrimSpace(input.Category),
		PropertyCodes: propertyCodes,
		FunctionCodes: functionCodes,
		EventCodes:    eventCodes,
		Description:   strings.TrimSpace(input.Description),
	}, nil
}

// toDeviceModelItem 负责把数据库模型转换成前端页面可直接消费的结构。
func (s *DeviceModelService) toDeviceModelItem(
	ctx context.Context,
	definition model.DeviceModelDefinition,
) (DeviceModelItem, error) {
	propertyCodes, err := unmarshalStringList(definition.PropertyCodes)
	if err != nil {
		return DeviceModelItem{}, fmt.Errorf("解析设备属性失败: %w", err)
	}

	functionCodes, err := unmarshalStringList(definition.FunctionCodes)
	if err != nil {
		return DeviceModelItem{}, fmt.Errorf("解析设备功能点失败: %w", err)
	}

	eventCodes, err := unmarshalStringList(definition.EventCodes)
	if err != nil {
		return DeviceModelItem{}, fmt.Errorf("解析设备事件失败: %w", err)
	}

	boundDeviceCount, err := s.countBoundDevices(ctx, definition)
	if err != nil {
		return DeviceModelItem{}, err
	}

	return DeviceModelItem{
		ID:               definition.ID,
		TenantCode:       definition.TenantCode,
		Name:             definition.Name,
		ModelCode:        definition.ModelCode,
		Category:         definition.Category,
		PropertyCodes:    propertyCodes,
		FunctionCodes:    functionCodes,
		EventCodes:       eventCodes,
		Description:      definition.Description,
		BoundDeviceCount: boundDeviceCount,
		CreatedAt:        definition.CreatedAt.Format(timeLayoutRFC3339),
		UpdatedAt:        definition.UpdatedAt.Format(timeLayoutRFC3339),
	}, nil
}

// countBoundDevices 负责按当前工作空间统计设备模型的绑定设备数，避免继续依赖静态演示值。
func (s *DeviceModelService) countBoundDevices(
	ctx context.Context,
	definition model.DeviceModelDefinition,
) (int, error) {
	var total int64
	if err := s.db.WithContext(ctx).
		Model(&model.Device{}).
		Where("tenant_code = ? AND model_code = ?", definition.TenantCode, definition.ModelCode).
		Count(&total).Error; err != nil {
		return 0, fmt.Errorf("统计设备模型绑定设备数失败: %w", err)
	}

	return int(total), nil
}

// resolveTenantCode 负责解析设备模型请求应使用的工作空间。
func (s *DeviceModelService) resolveTenantCode(ctx context.Context) (string, error) {
	return resolveScopedTenantCode(ctx, s.db, s.redis, "")
}

const timeLayoutRFC3339 = "2006-01-02T15:04:05Z07:00"

// normalizeStringList 负责去重、去空白并保持原始顺序。
func normalizeStringList(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		normalized := strings.TrimSpace(item)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}

	return result
}

// marshalStringList 负责把字符串数组序列化为 JSON 字符串。
func marshalStringList(items []string) (string, error) {
	content, err := json.Marshal(items)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// unmarshalStringList 负责从 JSON 字符串中恢复字符串数组。
func unmarshalStringList(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return []string{}, nil
	}

	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, err
	}

	return items, nil
}
