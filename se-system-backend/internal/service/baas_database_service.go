package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"gorm.io/gorm"
)

// BaaSDatabaseService 负责云端数据库管理页相关业务逻辑。
type BaaSDatabaseService struct {
	db                 *gorm.DB
	databaseCapacityGB int
}

// NewBaaSDatabaseService 负责创建云端数据库服务。
func NewBaaSDatabaseService(db *gorm.DB, databaseCapacityGB int) *BaaSDatabaseService {
	return &BaaSDatabaseService{
		db:                 db,
		databaseCapacityGB: databaseCapacityGB,
	}
}

// BaaSCollectionListQuery 描述云端数据库集合列表查询参数。
type BaaSCollectionListQuery struct {
	Page     int
	PageSize int
	Keyword  string
}

// BaaSCollectionItem 描述云端数据库集合列表项。
type BaaSCollectionItem struct {
	ID               uint   `json:"id"`
	Name             string `json:"name"`
	CollectionCode   string `json:"collection_code"`
	Description      string `json:"description"`
	SchemaJSON       string `json:"schema_json"`
	RecordCount      int    `json:"record_count"`
	StorageQuotaGB   int    `json:"storage_quota_gb"`
	UsedStorageBytes int64  `json:"used_storage_bytes"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// BaaSCollectionListResult 描述云端数据库集合分页结果。
type BaaSCollectionListResult struct {
	Items    []BaaSCollectionItem `json:"items"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
	Summary  BaaSDatabaseSummary  `json:"summary"`
}

// BaaSCollectionInput 描述创建或编辑集合时的输入。
type BaaSCollectionInput struct {
	Name           string `json:"name"`
	CollectionCode string `json:"collection_code"`
	Description    string `json:"description"`
	SchemaJSON     string `json:"schema_json"`
	StorageQuotaGB int    `json:"storage_quota_gb"`
}

// BaaSRecordListQuery 描述集合记录查询参数。
type BaaSRecordListQuery struct {
	CollectionID uint
	Page         int
	PageSize     int
	Keyword      string
}

// BaaSRecordItem 描述集合记录列表项。
type BaaSRecordItem struct {
	ID           uint   `json:"id"`
	CollectionID uint   `json:"collection_id"`
	RecordKey    string `json:"record_key"`
	Title        string `json:"title"`
	PayloadJSON  string `json:"payload_json"`
	PayloadSize  int64  `json:"payload_size"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// BaaSRecordListResult 描述集合记录分页结果。
type BaaSRecordListResult struct {
	Items    []BaaSRecordItem `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// BaaSRecordInput 描述创建或编辑记录时的输入。
type BaaSRecordInput struct {
	CollectionID uint            `json:"collection_id"`
	RecordKey    string          `json:"record_key"`
	Title        string          `json:"title"`
	Payload      json.RawMessage `json:"payload"`
}

// BaaSDatabaseSummary 描述数据库管理页顶部统计卡。
type BaaSDatabaseSummary struct {
	CollectionCount    int64 `json:"collection_count"`
	RecordCount        int64 `json:"record_count"`
	UsedStorageBytes   int64 `json:"used_storage_bytes"`
	DatabaseCapacityGB int   `json:"database_capacity_gb"`
}

// ListCollections 负责返回云端数据库集合分页列表。
func (s *BaaSDatabaseService) ListCollections(
	ctx context.Context,
	query BaaSCollectionListQuery,
) (*BaaSCollectionListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery := s.db.WithContext(ctx).Model(&model.BaaSCollection{})
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"name LIKE ? OR collection_code LIKE ? OR description LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计云端数据库集合失败: %w", err)
	}

	var collections []model.BaaSCollection
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&collections).Error; err != nil {
		return nil, fmt.Errorf("查询云端数据库集合失败: %w", err)
	}

	items := make([]BaaSCollectionItem, 0, len(collections))
	for _, collection := range collections {
		usedStorage, err := s.sumCollectionStorage(ctx, collection.ID)
		if err != nil {
			return nil, err
		}
		items = append(items, toBaaSCollectionItem(collection, usedStorage))
	}

	summary, err := s.GetSummary(ctx)
	if err != nil {
		return nil, err
	}

	return &BaaSCollectionListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Summary:  *summary,
	}, nil
}

// CreateCollection 负责创建新的云端数据库集合。
func (s *BaaSDatabaseService) CreateCollection(
	ctx context.Context,
	input BaaSCollectionInput,
) (*BaaSCollectionItem, error) {
	collection, err := buildBaaSCollectionModel(input, s.databaseCapacityGB)
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Create(collection).Error; err != nil {
		return nil, fmt.Errorf("创建云端数据库集合失败: %w", err)
	}

	item := toBaaSCollectionItem(*collection, 0)
	return &item, nil
}

// UpdateCollection 负责保存集合信息。
func (s *BaaSDatabaseService) UpdateCollection(
	ctx context.Context,
	collectionID uint,
	input BaaSCollectionInput,
) (*BaaSCollectionItem, error) {
	var collection model.BaaSCollection
	if err := s.db.WithContext(ctx).First(&collection, collectionID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("云端数据库集合不存在")
		}
		return nil, fmt.Errorf("查询云端数据库集合失败: %w", err)
	}

	nextCollection, err := buildBaaSCollectionModel(input, s.databaseCapacityGB)
	if err != nil {
		return nil, err
	}

	collection.Name = nextCollection.Name
	collection.CollectionCode = nextCollection.CollectionCode
	collection.Description = nextCollection.Description
	collection.SchemaJSON = nextCollection.SchemaJSON
	collection.StorageQuotaGB = nextCollection.StorageQuotaGB

	if err := s.db.WithContext(ctx).Save(&collection).Error; err != nil {
		return nil, fmt.Errorf("保存云端数据库集合失败: %w", err)
	}

	usedStorage, err := s.sumCollectionStorage(ctx, collection.ID)
	if err != nil {
		return nil, err
	}

	item := toBaaSCollectionItem(collection, usedStorage)
	return &item, nil
}

// DeleteCollection 负责删除集合及其下属记录。
func (s *BaaSDatabaseService) DeleteCollection(ctx context.Context, collectionID uint) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("collection_id = ?", collectionID).Delete(&model.BaaSRecord{}).Error; err != nil {
			return fmt.Errorf("删除云端数据库记录失败: %w", err)
		}
		if err := tx.Delete(&model.BaaSCollection{}, collectionID).Error; err != nil {
			return fmt.Errorf("删除云端数据库集合失败: %w", err)
		}
		return nil
	})
}

// ListRecords 负责返回集合记录分页结果。
func (s *BaaSDatabaseService) ListRecords(
	ctx context.Context,
	query BaaSRecordListQuery,
) (*BaaSRecordListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery := s.db.WithContext(ctx).
		Model(&model.BaaSRecord{}).
		Where("collection_id = ?", query.CollectionID)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"record_key LIKE ? OR title LIKE ? OR payload_json LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计集合记录失败: %w", err)
	}

	var records []model.BaaSRecord
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&records).Error; err != nil {
		return nil, fmt.Errorf("查询集合记录失败: %w", err)
	}

	items := make([]BaaSRecordItem, 0, len(records))
	for _, record := range records {
		items = append(items, toBaaSRecordItem(record))
	}

	return &BaaSRecordListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// CreateRecord 负责创建一条集合记录。
func (s *BaaSDatabaseService) CreateRecord(
	ctx context.Context,
	input BaaSRecordInput,
) (*BaaSRecordItem, error) {
	record, err := buildBaaSRecordModel(input)
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(record).Error; err != nil {
			return fmt.Errorf("创建集合记录失败: %w", err)
		}
		if err := tx.Model(&model.BaaSCollection{}).
			Where("id = ?", input.CollectionID).
			UpdateColumn("record_count", gorm.Expr("record_count + ?", 1)).Error; err != nil {
			return fmt.Errorf("更新集合记录数量失败: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	item := toBaaSRecordItem(*record)
	return &item, nil
}

// UpdateRecord 负责保存集合记录。
func (s *BaaSDatabaseService) UpdateRecord(
	ctx context.Context,
	recordID uint,
	input BaaSRecordInput,
) (*BaaSRecordItem, error) {
	var record model.BaaSRecord
	if err := s.db.WithContext(ctx).First(&record, recordID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("集合记录不存在")
		}
		return nil, fmt.Errorf("查询集合记录失败: %w", err)
	}

	nextRecord, err := buildBaaSRecordModel(input)
	if err != nil {
		return nil, err
	}

	record.RecordKey = nextRecord.RecordKey
	record.Title = nextRecord.Title
	record.PayloadJSON = nextRecord.PayloadJSON
	record.PayloadSize = nextRecord.PayloadSize

	if err := s.db.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, fmt.Errorf("保存集合记录失败: %w", err)
	}

	item := toBaaSRecordItem(record)
	return &item, nil
}

// DeleteRecord 负责删除集合记录。
func (s *BaaSDatabaseService) DeleteRecord(
	ctx context.Context,
	recordID uint,
	collectionID uint,
) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.BaaSRecord{}, recordID).Error; err != nil {
			return fmt.Errorf("删除集合记录失败: %w", err)
		}
		if err := tx.Model(&model.BaaSCollection{}).
			Where("id = ?", collectionID).
			Where("record_count > 0").
			UpdateColumn("record_count", gorm.Expr("record_count - ?", 1)).Error; err != nil {
			return fmt.Errorf("更新集合记录数量失败: %w", err)
		}
		return nil
	})
}

// GetSummary 负责生成云端数据库管理页顶部统计信息。
func (s *BaaSDatabaseService) GetSummary(ctx context.Context) (*BaaSDatabaseSummary, error) {
	var collectionCount int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSCollection{}).Count(&collectionCount).Error; err != nil {
		return nil, fmt.Errorf("统计云端数据库集合总数失败: %w", err)
	}

	var recordCount int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSRecord{}).Count(&recordCount).Error; err != nil {
		return nil, fmt.Errorf("统计云端数据库记录总数失败: %w", err)
	}

	var usedStorageBytes int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSRecord{}).
		Select("COALESCE(SUM(payload_size), 0)").
		Scan(&usedStorageBytes).Error; err != nil {
		return nil, fmt.Errorf("统计云端数据库已用容量失败: %w", err)
	}

	return &BaaSDatabaseSummary{
		CollectionCount:    collectionCount,
		RecordCount:        recordCount,
		UsedStorageBytes:   usedStorageBytes,
		DatabaseCapacityGB: s.databaseCapacityGB,
	}, nil
}

func (s *BaaSDatabaseService) sumCollectionStorage(ctx context.Context, collectionID uint) (int64, error) {
	var usedStorageBytes int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSRecord{}).
		Where("collection_id = ?", collectionID).
		Select("COALESCE(SUM(payload_size), 0)").
		Scan(&usedStorageBytes).Error; err != nil {
		return 0, fmt.Errorf("统计集合存储容量失败: %w", err)
	}
	return usedStorageBytes, nil
}

func buildBaaSCollectionModel(
	input BaaSCollectionInput,
	defaultStorageQuotaGB int,
) (*model.BaaSCollection, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("集合名称不能为空")
	}

	collectionCode := strings.TrimSpace(input.CollectionCode)
	if collectionCode == "" {
		collectionCode = strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	}
	collectionCode = strings.ReplaceAll(collectionCode, "_", "-")

	storageQuotaGB := input.StorageQuotaGB
	if storageQuotaGB <= 0 {
		storageQuotaGB = defaultStorageQuotaGB
	}

	schemaJSON := strings.TrimSpace(input.SchemaJSON)
	if schemaJSON == "" {
		schemaJSON = "[]"
	}
	if !json.Valid([]byte(schemaJSON)) {
		return nil, fmt.Errorf("集合结构定义必须是合法 JSON")
	}

	return &model.BaaSCollection{
		Name:           name,
		CollectionCode: collectionCode,
		Description:    strings.TrimSpace(input.Description),
		SchemaJSON:     schemaJSON,
		StorageQuotaGB: storageQuotaGB,
	}, nil
}

func buildBaaSRecordModel(input BaaSRecordInput) (*model.BaaSRecord, error) {
	if input.CollectionID == 0 {
		return nil, fmt.Errorf("集合 ID 不能为空")
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, fmt.Errorf("记录标题不能为空")
	}

	recordKey := strings.TrimSpace(input.RecordKey)
	if recordKey == "" {
		recordKey = strings.ToLower(strings.ReplaceAll(title, " ", "-"))
	}
	recordKey = strings.ReplaceAll(recordKey, "_", "-")

	if len(input.Payload) == 0 {
		return nil, fmt.Errorf("记录内容不能为空")
	}
	if !json.Valid(input.Payload) {
		return nil, fmt.Errorf("记录内容必须是合法 JSON")
	}

	payloadJSON := string(input.Payload)
	return &model.BaaSRecord{
		CollectionID: input.CollectionID,
		RecordKey:    recordKey,
		Title:        title,
		PayloadJSON:  payloadJSON,
		PayloadSize:  int64(len(payloadJSON)),
	}, nil
}

func toBaaSCollectionItem(collection model.BaaSCollection, usedStorageBytes int64) BaaSCollectionItem {
	return BaaSCollectionItem{
		ID:               collection.ID,
		Name:             collection.Name,
		CollectionCode:   collection.CollectionCode,
		Description:      collection.Description,
		SchemaJSON:       collection.SchemaJSON,
		RecordCount:      collection.RecordCount,
		StorageQuotaGB:   collection.StorageQuotaGB,
		UsedStorageBytes: usedStorageBytes,
		CreatedAt:        collection.CreatedAt.Format(time.RFC3339),
		UpdatedAt:        collection.UpdatedAt.Format(time.RFC3339),
	}
}

func toBaaSRecordItem(record model.BaaSRecord) BaaSRecordItem {
	return BaaSRecordItem{
		ID:           record.ID,
		CollectionID: record.CollectionID,
		RecordKey:    record.RecordKey,
		Title:        record.Title,
		PayloadJSON:  record.PayloadJSON,
		PayloadSize:  record.PayloadSize,
		CreatedAt:    record.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    record.UpdatedAt.Format(time.RFC3339),
	}
}
