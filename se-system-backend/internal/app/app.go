package app

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/bootstrap"
	"smart-home-system/se-system-backend/internal/cache"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/database"
	"smart-home-system/se-system-backend/internal/integration"
	"smart-home-system/se-system-backend/internal/logger"
	"smart-home-system/se-system-backend/internal/middleware"
	"smart-home-system/se-system-backend/internal/realtime"
	"smart-home-system/se-system-backend/internal/server"
	"smart-home-system/se-system-backend/internal/service"
	"smart-home-system/se-system-backend/internal/storage"

	"github.com/casbin/casbin/v3"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Application 负责统一管理系统运行期依赖与生命周期。
type Application struct {
	Config   *config.Config
	Logger   *zap.Logger
	DB       *gorm.DB
	SQLDB    *sql.DB
	Redis    *redis.Client
	Enforcer *casbin.Enforcer
	Server   *server.Server

	deviceStatusCancel context.CancelFunc
	schedulerCancel    context.CancelFunc
}

// New 负责按固定顺序初始化配置、日志、数据库、缓存与 HTTP 服务。
func New() (*Application, error) {
	// 先加载配置，后续所有依赖都基于统一配置初始化。
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	log, err := logger.New(cfg.Log)
	if err != nil {
		return nil, err
	}

	// 启动阶段先验证 MinIO 连通性，避免对象存储在运行期首次上传时才暴露配置问题。
	minioClient, err := storage.NewMinIOClient(cfg.BaaS.MinIO)
	if err != nil {
		return nil, err
	}

	minioContext, minioCancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := storage.ValidateMinIOConnection(minioContext, minioClient); err != nil {
		minioCancel()
		return nil, err
	}
	minioCancel()

	// 数据库和缓存都在启动阶段完成连通性验证，避免启动后半瘫痪。
	gormDB, sqlDB, err := database.NewMySQL(cfg.MySQL)
	if err != nil {
		return nil, err
	}

	redisClient, err := cache.NewRedis(cfg.Redis)
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	// 初始化迁移、种子数据与权限引擎，确保服务启动后具备基础业务能力。
	enforcer, err := bootstrap.Initialize(gormDB, *cfg, log, minioClient)
	if err != nil {
		_ = redisClient.Close()
		_ = sqlDB.Close()
		return nil, err
	}

	jwtManager := auth.NewJWTManager(cfg.JWT)

	authService := service.NewAuthService(gormDB, redisClient, jwtManager)
	roleService := service.NewRoleService(gormDB, redisClient)
	tenantService := service.NewTenantService(gormDB, redisClient)
	userService := service.NewUserService(gormDB, redisClient)
	integrationRegistry := integration.NewRegistry()
	deviceGatewayService := service.NewDeviceGatewayService(gormDB, redisClient, integrationRegistry)
	deviceService := service.NewDeviceService(gormDB, redisClient, deviceGatewayService)
	deviceModelService := service.NewDeviceModelService(gormDB, redisClient)
	deviceAccessService := service.NewDeviceAccessService(gormDB, redisClient)
	baasDatabaseService := service.NewBaaSDatabaseService(gormDB, cfg.BaaS.DatabaseCapacityGB)
	baasFunctionService := service.NewBaaSFunctionService(gormDB, redisClient)
	baasStorageService := service.NewBaaSStorageService(
		gormDB,
		minioClient,
		cfg.BaaS.ObjectStorageCapacityGB,
	)
	baasSchedulerService := service.NewBaaSSchedulerService(gormDB)
	baasDeployService := service.NewBaaSDeployService(*cfg)
	dataService := service.NewDataService(gormDB, redisClient)
	amisService := service.NewAmisService(gormDB, redisClient, jwtManager, authService)
	projectService := service.NewProjectService(gormDB, redisClient, amisService)
	templateService := service.NewTemplateService(projectService)
	projectVersionService := service.NewProjectVersionService(gormDB)
	appPackageService := service.NewAppPackageService(gormDB)
	appReleaseService := service.NewAppReleaseService(gormDB, cfg.App.PublicBaseURL)
	auditService := service.NewAuditService(gormDB)
	apiPlatformService := service.NewAPIPlatformService(
		*cfg,
		gormDB,
		redisClient,
		auditService,
		userService,
		deviceService,
		projectService,
		projectVersionService,
		appReleaseService,
		dataService,
	)
	goviewService := service.NewGoviewService(gormDB, redisClient, jwtManager, authService)

	// 启动时提前创建 GoView 上传目录，避免首次上传时才暴露目录缺失问题。
	if err := os.MkdirAll("./static/uploads/goview", 0o755); err != nil {
		_ = redisClient.Close()
		_ = sqlDB.Close()
		return nil, fmt.Errorf("创建 GoView 上传目录失败: %w", err)
	}

	deviceStatusHub := realtime.NewDeviceStatusHub(
		gormDB,
		log,
		cfg.WebSocket.BroadcastInterval,
	)
	deviceStatusContext, deviceStatusCancel := context.WithCancel(context.Background())
	deviceStatusHub.Start(deviceStatusContext)

	schedulerContext, schedulerCancel := context.WithCancel(context.Background())
	baasSchedulerService.Start(schedulerContext)

	httpServer := server.New(
		*cfg,
		log,
		sqlDB,
		redisClient,
		server.Services{
			Auth:            authService,
			Roles:           roleService,
			Tenants:         tenantService,
			Users:           userService,
			Devices:         deviceService,
			DeviceGateway:   deviceGatewayService,
			DeviceModels:    deviceModelService,
			DeviceAccess:    deviceAccessService,
			APIPlatform:     apiPlatformService,
			BaaSDatabase:    baasDatabaseService,
			BaaSFunctions:   baasFunctionService,
			BaaSStorage:     baasStorageService,
			BaaSScheduler:   baasSchedulerService,
			BaaSDeploy:      baasDeployService,
			Data:            dataService,
			Amis:            amisService,
			Projects:        projectService,
			Templates:       templateService,
			ProjectVersions: projectVersionService,
			Packages:        appPackageService,
			Releases:        appReleaseService,
			Audits:          auditService,
			Goview:          goviewService,
			DeviceStatus:    deviceStatusHub,
		},
		middleware.AuditMiddleware(auditService),
		middleware.AuthMiddleware(authService),
		middleware.CasbinMiddleware(enforcer),
	)

	return &Application{
		Config:   cfg,
		Logger:   log,
		DB:       gormDB,
		SQLDB:    sqlDB,
		Redis:    redisClient,
		Enforcer: enforcer,
		Server:   httpServer,

		deviceStatusCancel: deviceStatusCancel,
		schedulerCancel:    schedulerCancel,
	}, nil
}

// Run 负责启动应用的 HTTP 服务。
func (a *Application) Run() error {
	a.Logger.Info(
		"应用初始化完成",
		zap.String("app", a.Config.App.Name),
		zap.String("env", a.Config.App.Env),
	)

	return a.Server.Run()
}

// Shutdown 负责按正确顺序优雅关闭各类资源。
func (a *Application) Shutdown(ctx context.Context) error {
	// 先给关闭流程打日志，便于后续排查停机问题。
	a.Logger.Info("应用开始关闭")

	if err := a.Server.Shutdown(ctx); err != nil {
		return err
	}

	// 关闭实时广播循环，避免数据库关闭后后台协程仍继续读写。
	if a.deviceStatusCancel != nil {
		a.deviceStatusCancel()
	}
	if a.schedulerCancel != nil {
		a.schedulerCancel()
	}

	// Redis 关闭较快，先释放缓存连接。
	if err := a.Redis.Close(); err != nil {
		return fmt.Errorf("关闭 Redis 失败: %w", err)
	}

	// 最后关闭数据库连接池。
	if err := a.SQLDB.Close(); err != nil {
		return fmt.Errorf("关闭 MySQL 连接池失败: %w", err)
	}

	a.Logger.Info("应用关闭完成")

	// 给日志落盘留一点时间，避免退出过快丢失尾部日志。
	_ = a.Logger.Sync()
	time.Sleep(100 * time.Millisecond)

	return nil
}
