package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 汇总系统运行所需的全部配置项。
type Config struct {
	App       AppConfig       `mapstructure:"app"`
	HTTP      HTTPConfig      `mapstructure:"http"`
	IDE       IDEConfig       `mapstructure:"ide"`
	BaaS      BaaSConfig      `mapstructure:"baas"`
	WebSocket WebSocketConfig `mapstructure:"websocket"`
	MySQL     MySQLConfig     `mapstructure:"mysql"`
	Redis     RedisConfig     `mapstructure:"redis"`
	Log       LogConfig       `mapstructure:"log"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	Casbin    CasbinConfig    `mapstructure:"casbin"`
	Bootstrap BootstrapConfig `mapstructure:"bootstrap"`
}

// IDEConfig 描述在线 IDE 的接入地址与认证配置。
type IDEConfig struct {
	BaseURL  string `mapstructure:"base_url"`
	Password string `mapstructure:"password"`
}

// BaaSConfig 描述 BaaS 服务层的容量与运行目录配置。
type BaaSConfig struct {
	DatabaseCapacityGB      int         `mapstructure:"database_capacity_gb"`
	ObjectStorageCapacityGB int         `mapstructure:"object_storage_capacity_gb"`
	MinIO                   MinIOConfig `mapstructure:"minio"`
}

// MinIOConfig 描述对象存储 MinIO 连接配置。
type MinIOConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	UseSSL    bool   `mapstructure:"use_ssl"`
}

// AppConfig 描述应用基础信息。
type AppConfig struct {
	Name          string `mapstructure:"name"`
	Env           string `mapstructure:"env"`
	PublicBaseURL string `mapstructure:"public_base_url"`
}

// HTTPConfig 描述 HTTP 服务监听与超时配置。
type HTTPConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	IdleTimeout     time.Duration `mapstructure:"idle_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

// WebSocketConfig 描述设备实时状态通道配置。
type WebSocketConfig struct {
	DeviceStatusPath    string        `mapstructure:"device_status_path"`
	BroadcastInterval   time.Duration `mapstructure:"broadcast_interval"`
	HandshakeTimeout    time.Duration `mapstructure:"handshake_timeout"`
	EnableStatusChannel bool          `mapstructure:"enable_status_channel"`
}

// MySQLConfig 描述 MySQL 连接配置。
type MySQLConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	DBName          string        `mapstructure:"dbname"`
	Params          string        `mapstructure:"params"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// RedisConfig 描述 Redis 连接配置。
type RedisConfig struct {
	Addr         string        `mapstructure:"addr"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

// LogConfig 描述日志输出配置。
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// JWTConfig 描述访问令牌与刷新令牌配置。
type JWTConfig struct {
	Secret     string        `mapstructure:"secret"`
	Issuer     string        `mapstructure:"issuer"`
	AccessTTL  time.Duration `mapstructure:"access_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl"`
}

// CasbinConfig 描述 Casbin 模型配置。
type CasbinConfig struct {
	ModelPath string `mapstructure:"model_path"`
}

// BootstrapConfig 描述系统启动时的种子数据配置。
type BootstrapConfig struct {
	AdminUsername    string `mapstructure:"admin_username"`
	AdminPassword    string `mapstructure:"admin_password"`
	AdminDisplayName string `mapstructure:"admin_display_name"`
}

// Load 负责加载配置文件与环境变量，并完成基础校验。
func Load() (*Config, error) {
	v := viper.New()

	// 先注入默认值，保证没有本地配置时也能得到稳定结构。
	setDefaults(v)

	// 开启环境变量覆盖，便于本地与服务器使用同一份代码。
	v.SetEnvPrefix("SHS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 按优先级尝试加载配置文件：显式指定 > 本地配置 > 通用配置。
	if err := loadConfigFile(v); err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	// 在启动阶段就做关键配置校验，避免服务半启动状态。
	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// setDefaults 负责设置系统默认配置，减少开发阶段的样板配置量。
func setDefaults(v *viper.Viper) {
	// 应用基础默认值。
	v.SetDefault("app.name", "smart-home-system")
	v.SetDefault("app.env", "dev")
	v.SetDefault("app.public_base_url", "http://localhost:8080")

	// HTTP 服务默认值。
	v.SetDefault("http.host", "0.0.0.0")
	v.SetDefault("http.port", 8080)
	v.SetDefault("http.read_timeout", "10s")
	v.SetDefault("http.write_timeout", "10s")
	v.SetDefault("http.idle_timeout", "60s")
	v.SetDefault("http.shutdown_timeout", "10s")

	// 在线 IDE 默认值。
	v.SetDefault("ide.base_url", "http://42.240.132.79:8443")
	v.SetDefault("ide.password", "root@2025")

	// BaaS 服务层默认值。
	v.SetDefault("baas.database_capacity_gb", 10)
	v.SetDefault("baas.object_storage_capacity_gb", 50)
	v.SetDefault("baas.minio.endpoint", "127.0.0.1:9000")
	v.SetDefault("baas.minio.access_key", "minioadmin")
	v.SetDefault("baas.minio.secret_key", "change_me")
	v.SetDefault("baas.minio.use_ssl", false)

	// WebSocket 默认值。
	v.SetDefault("websocket.device_status_path", "/api/v1/ws/device-status")
	v.SetDefault("websocket.broadcast_interval", "3s")
	v.SetDefault("websocket.handshake_timeout", "5s")
	v.SetDefault("websocket.enable_status_channel", true)

	// MySQL 默认值。
	v.SetDefault("mysql.host", "127.0.0.1")
	v.SetDefault("mysql.port", 3306)
	v.SetDefault("mysql.user", "root")
	v.SetDefault("mysql.password", "")
	v.SetDefault("mysql.dbname", "smart_home_system")
	v.SetDefault(
		"mysql.params",
		"charset=utf8mb4&parseTime=True&loc=Local",
	)
	v.SetDefault("mysql.max_idle_conns", 10)
	v.SetDefault("mysql.max_open_conns", 50)
	v.SetDefault("mysql.conn_max_lifetime", "30m")

	// Redis 默认值。
	v.SetDefault("redis.addr", "127.0.0.1:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.dial_timeout", "5s")
	v.SetDefault("redis.read_timeout", "3s")
	v.SetDefault("redis.write_timeout", "3s")

	// 日志默认值。
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "console")

	// JWT 默认值。
	v.SetDefault("jwt.secret", "change_me")
	v.SetDefault("jwt.issuer", "smart-home-system")
	v.SetDefault("jwt.access_ttl", "2h")
	v.SetDefault("jwt.refresh_ttl", "168h")

	// Casbin 默认值。
	v.SetDefault("casbin.model_path", "./configs/rbac_model.conf")

	// 启动种子数据默认值。
	v.SetDefault("bootstrap.admin_username", "admin")
	v.SetDefault("bootstrap.admin_password", "change_me")
	v.SetDefault("bootstrap.admin_display_name", "系统管理员")
}

// loadConfigFile 负责按固定优先级加载配置文件。
func loadConfigFile(v *viper.Viper) error {
	configFile := os.Getenv("SHS_CONFIG_FILE")
	if configFile != "" {
		v.SetConfigFile(configFile)
		if err := v.ReadInConfig(); err != nil {
			return fmt.Errorf("读取指定配置文件失败: %w", err)
		}

		return nil
	}

	candidates := []string{
		"./configs/config.local.yaml",
		"./configs/config.yaml",
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			v.SetConfigFile(candidate)
			if readErr := v.ReadInConfig(); readErr != nil {
				return fmt.Errorf("读取配置文件失败: %w", readErr)
			}

			return nil
		}
	}

	return nil
}

// validate 负责校验最基本的关键配置，避免明显错误进入运行期。
func validate(cfg *Config) error {
	// 端口必须是正数。
	if cfg.HTTP.Port <= 0 {
		return fmt.Errorf("HTTP 端口配置非法: %d", cfg.HTTP.Port)
	}

	// 数据库名不能为空，否则后续连接一定失败。
	if strings.TrimSpace(cfg.MySQL.DBName) == "" {
		return fmt.Errorf("MySQL 数据库名不能为空")
	}

	// Redis 地址不能为空，否则无法建立缓存连接。
	if strings.TrimSpace(cfg.Redis.Addr) == "" {
		return fmt.Errorf("Redis 地址不能为空")
	}

	// JWT Secret 不能为空，否则签发令牌不安全。
	if strings.TrimSpace(cfg.JWT.Secret) == "" {
		return fmt.Errorf("JWT Secret 不能为空")
	}

	// WebSocket 路径不能为空，否则前端无法建立实时连接。
	if strings.TrimSpace(cfg.WebSocket.DeviceStatusPath) == "" {
		return fmt.Errorf("WebSocket 设备状态路径不能为空")
	}

	// Casbin 模型路径不能为空，否则权限引擎无法初始化。
	if strings.TrimSpace(cfg.Casbin.ModelPath) == "" {
		return fmt.Errorf("Casbin 模型路径不能为空")
	}

	// MinIO 地址不能为空，否则对象存储服务无法连接。
	if strings.TrimSpace(cfg.BaaS.MinIO.Endpoint) == "" {
		return fmt.Errorf("BaaS MinIO Endpoint 不能为空")
	}

	// MinIO AccessKey 不能为空，否则对象存储鉴权会失败。
	if strings.TrimSpace(cfg.BaaS.MinIO.AccessKey) == "" {
		return fmt.Errorf("BaaS MinIO AccessKey 不能为空")
	}

	// MinIO SecretKey 不能为空，否则对象存储鉴权会失败。
	if strings.TrimSpace(cfg.BaaS.MinIO.SecretKey) == "" {
		return fmt.Errorf("BaaS MinIO SecretKey 不能为空")
	}

	return nil
}
