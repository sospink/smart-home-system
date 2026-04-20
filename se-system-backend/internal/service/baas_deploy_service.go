package service

import (
	"context"
	"fmt"
	"strings"

	"smart-home-system/se-system-backend/internal/config"
)

// BaaSDeployService 负责生成本地化部署说明与导出内容。
type BaaSDeployService struct {
	cfg config.Config
}

// BaaSDeployServiceItem 描述部署涉及的核心服务。
type BaaSDeployServiceItem struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	DefaultPort string `json:"default_port"`
}

// BaaSDeployEnvItem 描述部署环境变量项。
type BaaSDeployEnvItem struct {
	Key         string `json:"key"`
	Example     string `json:"example"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

// BaaSDeployProfile 描述部署方案详情。
type BaaSDeployProfile struct {
	Target                    string                  `json:"target"`
	Name                      string                  `json:"name"`
	Description               string                  `json:"description"`
	StartCommand              string                  `json:"start_command"`
	ComposeYAML               string                  `json:"compose_yaml"`
	EnvExample                string                  `json:"env_example"`
	Services                  []BaaSDeployServiceItem `json:"services"`
	EnvVars                   []BaaSDeployEnvItem     `json:"env_vars"`
	Steps                     []string                `json:"steps"`
	DatabaseCapacityGB        int                     `json:"database_capacity_gb"`
	ObjectStorageCapacityGB   int                     `json:"object_storage_capacity_gb"`
	MaxFunctionTimeoutSeconds int                     `json:"max_function_timeout_seconds"`
}

// BaaSDeployProfilesResult 描述本地与云端部署方案集合。
type BaaSDeployProfilesResult struct {
	Local BaaSDeployProfile `json:"local"`
	Cloud BaaSDeployProfile `json:"cloud"`
}

// NewBaaSDeployService 负责创建部署说明服务。
func NewBaaSDeployService(cfg config.Config) *BaaSDeployService {
	return &BaaSDeployService{cfg: cfg}
}

// GetProfiles 负责返回本地与云端部署方案。
func (s *BaaSDeployService) GetProfiles(_ context.Context) (*BaaSDeployProfilesResult, error) {
	services := s.baseServices()
	envVars := s.baseEnvVars()

	localProfile := BaaSDeployProfile{
		Target:                    "local",
		Name:                      "本地化部署方案",
		Description:               "适用于内网样板间、实验室和私有化项目组，可在单机或局域网内快速启动完整 BaaS 服务层。",
		StartCommand:              "docker compose -f deploy/local/docker-compose.yaml up -d",
		ComposeYAML:               s.buildComposeYAML("local"),
		EnvExample:                s.buildEnvExample("local"),
		Services:                  services,
		EnvVars:                   envVars,
		Steps:                     s.buildDeploySteps("local"),
		DatabaseCapacityGB:        s.cfg.BaaS.DatabaseCapacityGB,
		ObjectStorageCapacityGB:   s.cfg.BaaS.ObjectStorageCapacityGB,
		MaxFunctionTimeoutSeconds: baasFunctionMaxTimeoutSeconds,
	}

	cloudProfile := BaaSDeployProfile{
		Target:                    "cloud",
		Name:                      "云端部署方案",
		Description:               "适用于云服务器与公网接入场景，支持通过反向代理暴露 API 与对象存储访问地址。",
		StartCommand:              "docker compose -f deploy/cloud/docker-compose.yaml up -d",
		ComposeYAML:               s.buildComposeYAML("cloud"),
		EnvExample:                s.buildEnvExample("cloud"),
		Services:                  services,
		EnvVars:                   envVars,
		Steps:                     s.buildDeploySteps("cloud"),
		DatabaseCapacityGB:        s.cfg.BaaS.DatabaseCapacityGB,
		ObjectStorageCapacityGB:   s.cfg.BaaS.ObjectStorageCapacityGB,
		MaxFunctionTimeoutSeconds: baasFunctionMaxTimeoutSeconds,
	}

	return &BaaSDeployProfilesResult{
		Local: localProfile,
		Cloud: cloudProfile,
	}, nil
}

// ExportProfileContent 负责按目标和导出类型返回部署文本。
func (s *BaaSDeployService) ExportProfileContent(
	ctx context.Context,
	target string,
	exportType string,
) (string, string, string, error) {
	profiles, err := s.GetProfiles(ctx)
	if err != nil {
		return "", "", "", err
	}

	var profile BaaSDeployProfile
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "local":
		profile = profiles.Local
	case "cloud":
		profile = profiles.Cloud
	default:
		return "", "", "", fmt.Errorf("部署目标仅支持 local 或 cloud")
	}

	switch strings.ToLower(strings.TrimSpace(exportType)) {
	case "compose":
		return profile.ComposeYAML, "text/yaml", fmt.Sprintf("baas-%s-compose.yaml", profile.Target), nil
	case "env":
		return profile.EnvExample, "text/plain", fmt.Sprintf("baas-%s.env", profile.Target), nil
	default:
		return "", "", "", fmt.Errorf("导出类型仅支持 compose 或 env")
	}
}

// baseServices 负责构建部署服务清单。
func (s *BaaSDeployService) baseServices() []BaaSDeployServiceItem {
	return []BaaSDeployServiceItem{
		{Code: "api", Name: "BaaS API 服务", Description: "提供数据库、对象存储、定时任务与云函数接口。", DefaultPort: "8080"},
		{Code: "mysql", Name: "MySQL", Description: "存储业务数据、配置和审计日志。", DefaultPort: "3306"},
		{Code: "redis", Name: "Redis", Description: "提供缓存、会话与实时状态加速。", DefaultPort: "6379"},
		{Code: "storage", Name: "MinIO 对象存储", Description: "承载对象存储文件、模板、打包产物与下载链路。", DefaultPort: "9000 / 9001"},
	}
}

// baseEnvVars 负责构建部署环境变量清单。
func (s *BaaSDeployService) baseEnvVars() []BaaSDeployEnvItem {
	return []BaaSDeployEnvItem{
		{Key: "SHS_HTTP_PORT", Example: "8080", Description: "BaaS API 服务监听端口。", Required: true},
		{Key: "SHS_MYSQL_HOST", Example: s.cfg.MySQL.Host, Description: "MySQL 主机地址。", Required: true},
		{Key: "SHS_MYSQL_PORT", Example: fmt.Sprintf("%d", s.cfg.MySQL.Port), Description: "MySQL 服务端口。", Required: true},
		{Key: "SHS_MYSQL_USER", Example: s.cfg.MySQL.User, Description: "MySQL 登录用户名。", Required: true},
		{Key: "SHS_MYSQL_PASSWORD", Example: "change_me", Description: "MySQL 登录密码。", Required: true},
		{Key: "SHS_REDIS_ADDR", Example: s.cfg.Redis.Addr, Description: "Redis 连接地址。", Required: true},
		{Key: "SHS_REDIS_PASSWORD", Example: "change_me", Description: "Redis 登录密码。", Required: false},
		{Key: "SHS_BAAS_MINIO_ENDPOINT", Example: s.cfg.BaaS.MinIO.Endpoint, Description: "MinIO API 地址。", Required: true},
		{Key: "SHS_BAAS_MINIO_ACCESS_KEY", Example: s.cfg.BaaS.MinIO.AccessKey, Description: "MinIO AccessKey。", Required: true},
		{Key: "SHS_BAAS_MINIO_SECRET_KEY", Example: "change_me", Description: "MinIO SecretKey。", Required: true},
		{Key: "SHS_BAAS_MINIO_USE_SSL", Example: fmt.Sprintf("%t", s.cfg.BaaS.MinIO.UseSSL), Description: "MinIO 是否启用 HTTPS。", Required: true},
		{Key: "SHS_JWT_SECRET", Example: "change_me", Description: "JWT 访问令牌密钥。", Required: true},
	}
}

// buildComposeYAML 负责生成部署示例 Compose。
func (s *BaaSDeployService) buildComposeYAML(target string) string {
	apiPort := "8080:8080"
	if target == "cloud" {
		apiPort = "8080:8080"
	}

	return fmt.Sprintf(`services:
  shs-baas-api:
    image: smart-home-system/baas:latest
    container_name: shs-baas-api-%s
    ports:
      - "%s"
    env_file:
      - ./.env.%s
    depends_on:
      - mysql
      - redis

  mysql:
    image: mysql:8.4
    container_name: shs-baas-mysql-%s
    environment:
      MYSQL_ROOT_PASSWORD: ${SHS_MYSQL_PASSWORD}
      MYSQL_DATABASE: %s
    ports:
      - "3306:3306"
    volumes:
      - ./runtime/mysql:/var/lib/mysql

  redis:
    image: redis:7
    container_name: shs-baas-redis-%s
    command: ["redis-server", "--appendonly", "yes"]
    ports:
      - "6379:6379"
    volumes:
      - ./runtime/redis:/data
`, target, apiPort, target, target, s.cfg.MySQL.DBName, target)
}

// buildEnvExample 负责生成部署示例环境变量。
func (s *BaaSDeployService) buildEnvExample(target string) string {
	return fmt.Sprintf(`SHS_APP_ENV=%s
SHS_HTTP_PORT=8080
SHS_MYSQL_HOST=%s
SHS_MYSQL_PORT=%d
SHS_MYSQL_USER=%s
SHS_MYSQL_PASSWORD=change_me
SHS_MYSQL_DBNAME=%s
SHS_REDIS_ADDR=%s
SHS_REDIS_PASSWORD=
SHS_BAAS_MINIO_ENDPOINT=%s
SHS_BAAS_MINIO_ACCESS_KEY=%s
SHS_BAAS_MINIO_SECRET_KEY=change_me
SHS_BAAS_MINIO_USE_SSL=%t
SHS_JWT_SECRET=change_me
`, target, s.cfg.MySQL.Host, s.cfg.MySQL.Port, s.cfg.MySQL.User, s.cfg.MySQL.DBName, s.cfg.Redis.Addr, s.cfg.BaaS.MinIO.Endpoint, s.cfg.BaaS.MinIO.AccessKey, s.cfg.BaaS.MinIO.UseSSL)
}

// buildDeploySteps 负责生成部署步骤说明。
func (s *BaaSDeployService) buildDeploySteps(target string) []string {
	if target == "cloud" {
		return []string{
			"准备云服务器上的 Docker 与 Docker Compose 环境。",
			"创建 .env.cloud 并填写 MySQL、Redis、JWT 与 MinIO 配置。",
			"执行 docker compose -f deploy/cloud/docker-compose.yaml up -d 启动服务。",
			"通过反向代理暴露 8080 端口，并将域名映射到 BaaS API 服务。",
			"访问 /admin/baas/deploy 校验服务清单、环境变量与导出文件是否一致。",
		}
	}

	return []string{
		"准备本地或内网服务器上的 Docker 与 Docker Compose 环境。",
		"创建 .env.local 并填写 MySQL、Redis、JWT 与 MinIO 配置。",
		"执行 docker compose -f deploy/local/docker-compose.yaml up -d 启动服务。",
		"在局域网内通过 http://本机IP:8080 访问 BaaS API 服务。",
		"通过 /admin/baas/deploy 检查本地部署能力、环境变量与服务清单。",
	}
}
