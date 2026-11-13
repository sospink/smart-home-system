package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/storage"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// BaaSStorageService 负责对象存储管理页的文件服务。
type BaaSStorageService struct {
	db                      *gorm.DB
	redis                   *redis.Client
	minioClient             *minio.Client
	objectStorageCapacityGB int
}

// NewBaaSStorageService 负责创建对象存储服务。
func NewBaaSStorageService(
	db *gorm.DB,
	redisClient *redis.Client,
	minioClient *minio.Client,
	objectStorageCapacityGB int,
) *BaaSStorageService {
	return &BaaSStorageService{
		db:                      db,
		redis:                   redisClient,
		minioClient:             minioClient,
		objectStorageCapacityGB: objectStorageCapacityGB,
	}
}

// BaaSObjectFileListQuery 描述对象存储文件列表查询参数。
type BaaSObjectFileListQuery struct {
	Page       int
	PageSize   int
	Keyword    string
	Category   string
	BucketName string
}

// BaaSObjectFileItem 描述对象存储文件列表项。
type BaaSObjectFileItem struct {
	ID          uint   `json:"id"`
	TenantCode  string `json:"tenant_code"`
	BucketName  string `json:"bucket_name"`
	FileName    string `json:"file_name"`
	StoredName  string `json:"stored_name"`
	ContentType string `json:"content_type"`
	Category    string `json:"category"`
	SizeBytes   int64  `json:"size_bytes"`
	StoragePath string `json:"storage_path"`
	UploadedBy  string `json:"uploaded_by"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	DownloadURL string `json:"download_url"`
}

// BaaSObjectFileListResult 描述对象存储文件分页结果。
type BaaSObjectFileListResult struct {
	Items    []BaaSObjectFileItem `json:"items"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
	Summary  BaaSStorageSummary   `json:"summary"`
}

// BaaSStorageSummary 描述对象存储统计信息。
type BaaSStorageSummary struct {
	FileCount               int64  `json:"file_count"`
	UsedStorageBytes        int64  `json:"used_storage_bytes"`
	ObjectStorageCapacityGB int    `json:"object_storage_capacity_gb"`
	StorageAvailable        bool   `json:"storage_available"`
	StorageStatusMessage    string `json:"storage_status_message"`
}

// BaaSUploadObjectInput 描述对象存储上传入参。
type BaaSUploadObjectInput struct {
	BucketName string
	Category   string
	UploadedBy string
	FileHeader *multipart.FileHeader
}

// ListFiles 负责返回对象存储文件分页列表。
func (s *BaaSStorageService) ListFiles(
	ctx context.Context,
	query BaaSObjectFileListQuery,
) (*BaaSObjectFileListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	dbQuery := s.db.WithContext(ctx).Model(&model.BaaSObjectFile{}).Where("tenant_code = ?", tenantCode)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"file_name LIKE ? OR stored_name LIKE ? OR uploaded_by LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	category := strings.TrimSpace(query.Category)
	if category != "" {
		dbQuery = dbQuery.Where("category = ?", category)
	}

	bucketName := strings.TrimSpace(query.BucketName)
	if bucketName != "" {
		dbQuery = dbQuery.Where("bucket_name = ?", bucketName)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计对象存储文件失败: %w", err)
	}

	var files []model.BaaSObjectFile
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&files).Error; err != nil {
		return nil, fmt.Errorf("查询对象存储文件失败: %w", err)
	}

	items := make([]BaaSObjectFileItem, 0, len(files))
	for _, file := range files {
		items = append(items, toBaaSObjectFileItem(file))
	}

	summary, err := s.GetSummary(ctx)
	if err != nil {
		return nil, err
	}

	return &BaaSObjectFileListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Summary:  *summary,
	}, nil
}

// UploadFile 负责接收上传文件并保存对象元数据。
func (s *BaaSStorageService) UploadFile(
	ctx context.Context,
	input BaaSUploadObjectInput,
) (*BaaSObjectFileItem, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	if input.FileHeader == nil {
		return nil, fmt.Errorf("上传文件不能为空")
	}

	bucketName := strings.TrimSpace(input.BucketName)
	if bucketName == "" {
		bucketName = "default-assets"
	}

	category := strings.TrimSpace(input.Category)
	if category == "" {
		category = detectStorageCategory(input.FileHeader.Filename, input.FileHeader.Header.Get("Content-Type"))
	}

	if err := storage.EnsureBucket(ctx, s.minioClient, bucketName); err != nil {
		return nil, err
	}

	src, err := input.FileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("读取上传文件失败: %w", err)
	}
	defer src.Close()

	ext := filepath.Ext(input.FileHeader.Filename)
	storedName := fmt.Sprintf("%s%s", uuid.NewString(), ext)
	objectKey := filepath.ToSlash(filepath.Join(tenantCode, time.Now().Format("20060102"), storedName))
	contentType := strings.TrimSpace(input.FileHeader.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	uploadInfo, err := s.minioClient.PutObject(ctx, bucketName, objectKey, src, input.FileHeader.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return nil, fmt.Errorf("上传对象存储文件到 MinIO 失败: %w", err)
	}

	file := model.BaaSObjectFile{
		TenantCode:  tenantCode,
		BucketName:  bucketName,
		FileName:    input.FileHeader.Filename,
		StoredName:  storedName,
		ContentType: contentType,
		Category:    category,
		SizeBytes:   uploadInfo.Size,
		StoragePath: objectKey,
		UploadedBy:  strings.TrimSpace(input.UploadedBy),
	}

	if err := s.db.WithContext(ctx).Create(&file).Error; err != nil {
		_ = s.minioClient.RemoveObject(ctx, bucketName, objectKey, minio.RemoveObjectOptions{})
		return nil, fmt.Errorf("保存对象存储元数据失败: %w", err)
	}

	item := toBaaSObjectFileItem(file)
	return &item, nil
}

// DeleteFile 负责删除对象存储文件及其元数据。
func (s *BaaSStorageService) DeleteFile(ctx context.Context, fileID uint) error {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return err
	}

	var file model.BaaSObjectFile
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", fileID).
		First(&file).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return newAccessError("当前工作空间下未找到目标对象存储文件")
		}
		return fmt.Errorf("查询对象存储文件失败: %w", err)
	}

	objectKey := normalizeMinIOObjectKey(file.BucketName, file.StoragePath)
	if err := s.minioClient.RemoveObject(ctx, file.BucketName, objectKey, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("删除 MinIO 对象失败: %w", err)
	}

	result := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Delete(&model.BaaSObjectFile{}, fileID)
	if result.Error != nil {
		return fmt.Errorf("删除对象存储元数据失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return newAccessError("当前工作空间下未找到目标对象存储文件")
	}

	return nil
}

// OpenFileForDownload 负责打开对象存储文件并返回下载所需信息。
func (s *BaaSStorageService) OpenFileForDownload(
	ctx context.Context,
	fileID uint,
) (*BaaSObjectFileItem, io.ReadCloser, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, nil, err
	}

	var file model.BaaSObjectFile
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", fileID).
		First(&file).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, newAccessError("当前工作空间下未找到目标对象存储文件")
		}
		return nil, nil, fmt.Errorf("查询对象存储文件失败: %w", err)
	}

	objectKey := normalizeMinIOObjectKey(file.BucketName, file.StoragePath)
	objectReader, err := s.minioClient.GetObject(
		ctx,
		file.BucketName,
		objectKey,
		minio.GetObjectOptions{},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("打开 MinIO 对象失败: %w", err)
	}

	if _, err := objectReader.Stat(); err != nil {
		_ = objectReader.Close()
		return nil, nil, fmt.Errorf("读取 MinIO 对象信息失败: %w", err)
	}

	item := toBaaSObjectFileItem(file)
	return &item, objectReader, nil
}

// GetSummary 负责返回对象存储统计信息。
func (s *BaaSStorageService) GetSummary(ctx context.Context) (*BaaSStorageSummary, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var fileCount int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSObjectFile{}).
		Where("tenant_code = ?", tenantCode).
		Count(&fileCount).Error; err != nil {
		return nil, fmt.Errorf("统计对象存储文件总数失败: %w", err)
	}

	var usedStorageBytes int64
	if err := s.db.WithContext(ctx).Model(&model.BaaSObjectFile{}).
		Where("tenant_code = ?", tenantCode).
		Select("COALESCE(SUM(size_bytes), 0)").
		Scan(&usedStorageBytes).Error; err != nil {
		return nil, fmt.Errorf("统计对象存储容量失败: %w", err)
	}

	storageAvailable, storageStatusMessage := s.inspectStorageStatus(ctx)

	return &BaaSStorageSummary{
		FileCount:               fileCount,
		UsedStorageBytes:        usedStorageBytes,
		ObjectStorageCapacityGB: s.objectStorageCapacityGB,
		StorageAvailable:        storageAvailable,
		StorageStatusMessage:    storageStatusMessage,
	}, nil
}

// inspectStorageStatus 负责只读检查 MinIO 运行状态，异常时仍保留元数据查询能力。
func (s *BaaSStorageService) inspectStorageStatus(ctx context.Context) (bool, string) {
	if s.minioClient == nil {
		return false, "对象存储客户端未配置"
	}

	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := storage.ValidateMinIOConnection(checkCtx, s.minioClient); err != nil {
		return false, fmt.Sprintf("MinIO 连接检查失败：%v", err)
	}
	return true, "MinIO 连接正常"
}

func detectStorageCategory(fileName string, contentType string) string {
	lowerName := strings.ToLower(fileName)
	lowerType := strings.ToLower(contentType)

	switch {
	case strings.HasPrefix(lowerType, "image/"):
		return "image"
	case strings.HasPrefix(lowerType, "video/"):
		return "video"
	case strings.HasPrefix(lowerType, "audio/"):
		return "audio"
	case strings.Contains(lowerType, "pdf"),
		strings.HasSuffix(lowerName, ".doc"),
		strings.HasSuffix(lowerName, ".docx"),
		strings.HasSuffix(lowerName, ".xls"),
		strings.HasSuffix(lowerName, ".xlsx"),
		strings.HasSuffix(lowerName, ".ppt"),
		strings.HasSuffix(lowerName, ".pptx"):
		return "document"
	default:
		return "asset"
	}
}

func normalizeMinIOObjectKey(bucketName string, storagePath string) string {
	objectKey := strings.TrimSpace(storagePath)
	if objectKey == "" {
		return ""
	}

	bucketPrefix := strings.TrimSpace(bucketName) + "/"
	if strings.HasPrefix(objectKey, bucketPrefix) {
		objectKey = strings.TrimPrefix(objectKey, bucketPrefix)
	}

	return strings.TrimLeft(filepath.ToSlash(objectKey), "/")
}

func toBaaSObjectFileItem(file model.BaaSObjectFile) BaaSObjectFileItem {
	return BaaSObjectFileItem{
		ID:          file.ID,
		TenantCode:  file.TenantCode,
		BucketName:  file.BucketName,
		FileName:    file.FileName,
		StoredName:  file.StoredName,
		ContentType: file.ContentType,
		Category:    file.Category,
		SizeBytes:   file.SizeBytes,
		StoragePath: file.StoragePath,
		UploadedBy:  file.UploadedBy,
		CreatedAt:   file.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   file.UpdatedAt.Format(time.RFC3339),
		DownloadURL: fmt.Sprintf("/api/v1/baas/storage/files/%d/download", file.ID),
	}
}
