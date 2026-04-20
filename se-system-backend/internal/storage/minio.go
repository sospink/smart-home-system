package storage

import (
	"context"
	"fmt"
	"strings"

	"smart-home-system/se-system-backend/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// NewMinIOClient 负责基于统一配置创建 MinIO 客户端。
func NewMinIOClient(cfg config.MinIOConfig) (*minio.Client, error) {
	// 启动前先把最关键的地址和凭证做一次裁剪，避免因为空白字符导致连接失败。
	endpoint := strings.TrimSpace(cfg.Endpoint)
	accessKey := strings.TrimSpace(cfg.AccessKey)
	secretKey := strings.TrimSpace(cfg.SecretKey)

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("初始化 MinIO 客户端失败: %w", err)
	}

	return client, nil
}

// ValidateMinIOConnection 负责在启动阶段验证 MinIO 连通性。
func ValidateMinIOConnection(ctx context.Context, client *minio.Client) error {
	// 通过列桶快速验证网络、鉴权和服务端可达性，避免对象存储在运行期才暴露异常。
	if _, err := client.ListBuckets(ctx); err != nil {
		return fmt.Errorf("验证 MinIO 连通性失败: %w", err)
	}

	return nil
}

// EnsureBucket 负责保证指定桶已存在。
func EnsureBucket(
	ctx context.Context,
	client *minio.Client,
	bucketName string,
) error {
	// 先检测桶是否存在，避免每次上传都重复创建产生额外请求。
	exists, err := client.BucketExists(ctx, bucketName)
	if err != nil {
		return fmt.Errorf("检查 MinIO 桶存在性失败: %w", err)
	}
	if exists {
		return nil
	}

	// 桶不存在时再创建，保持上传链路对首次启动也可用。
	if err := client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("创建 MinIO 桶失败: %w", err)
	}

	return nil
}
