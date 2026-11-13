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
	"smart-home-system/se-system-backend/internal/messaging"
	"smart-home-system/se-system-backend/internal/middleware"
	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/realtime"
	"smart-home-system/se-system-backend/internal/server"
	"smart-home-system/se-system-backend/internal/service"
	"smart-home-system/se-system-backend/internal/storage"
	"smart-home-system/se-system-backend/internal/timeseries"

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
	MQTT     *messaging.MQTTClient
	InfluxDB *timeseries.InfluxStore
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

	// 可选基础设施显式开启后必须在启动阶段验证，禁止页面在服务不可达时仍显示为可执行。
	mqttClient, err := messaging.NewMQTTClient(cfg.MQTT)
	if err != nil {
		_ = redisClient.Close()
		_ = sqlDB.Close()
		return nil, err
	}
	influxStore := timeseries.NewInfluxStore(cfg.InfluxDB)
	if influxStore != nil {
		influxContext, influxCancel := context.WithTimeout(context.Background(), cfg.InfluxDB.RequestTimeout)
		if err := influxStore.Validate(influxContext); err != nil {
			influxCancel()
			mqttClient.Close()
			influxStore.Close()
			_ = redisClient.Close()
			_ = sqlDB.Close()
			return nil, err
		}
		influxCancel()

		// 已有 MySQL 时序索引按原始时间戳幂等回填，确保首次接入不是空 Bucket 假状态。
		var existingPoints []model.TelemetryPoint
		if err := gormDB.Order("id asc").Find(&existingPoints).Error; err != nil {
			mqttClient.Close()
			influxStore.Close()
			_ = redisClient.Close()
			_ = sqlDB.Close()
			return nil, fmt.Errorf("查询 InfluxDB 回填数据失败: %w", err)
		}
		backfillContext, backfillCancel := context.WithTimeout(context.Background(), 30*time.Second)
		if err := influxStore.BackfillFromMySQL(backfillContext, existingPoints); err != nil {
			backfillCancel()
			mqttClient.Close()
			influxStore.Close()
			_ = redisClient.Close()
			_ = sqlDB.Close()
			return nil, err
		}
		backfillCancel()
	}

	jwtManager := auth.NewJWTManager(cfg.JWT)

	authService := service.NewAuthService(gormDB, redisClient, jwtManager)
	roleService := service.NewRoleService(gormDB, redisClient)
	tenantService := service.NewTenantService(gormDB, redisClient)
	userService := service.NewUserService(gormDB, redisClient)
	integrationRegistry := integration.NewRegistry(integration.WithHomeAssistantConfig(
		cfg.HomeAssistant.Token,
		cfg.HomeAssistant.RequestTimeout,
		cfg.HomeAssistant.ConfirmationTimeout,
	))
	deviceGatewayService := service.NewDeviceGatewayService(gormDB, redisClient, integrationRegistry)
	deviceGatewayService.SetInfluxStore(influxStore)
	deviceService := service.NewDeviceService(gormDB, redisClient, deviceGatewayService)
	deviceGatewayService.SetDeviceService(deviceService)
	dashboardService := service.NewDashboardService(gormDB, redisClient, deviceService)
	deviceModelService := service.NewDeviceModelService(gormDB, redisClient)
	deviceAccessService := service.NewDeviceAccessService(gormDB, redisClient)
	sceneService := service.NewSceneService(gormDB, redisClient, deviceService)
	baasDatabaseService := service.NewBaaSDatabaseService(gormDB, redisClient, cfg.BaaS.DatabaseCapacityGB)
	baasFunctionService := service.NewBaaSFunctionService(gormDB, redisClient)
	baasStorageService := service.NewBaaSStorageService(
		gormDB,
		redisClient,
		minioClient,
		cfg.BaaS.ObjectStorageCapacityGB,
	)
	baasDeployService := service.NewBaaSDeployService(*cfg)
	dataService := service.NewDataService(gormDB, redisClient, deviceService)
	dataService.SetInfluxStore(influxStore)
	baasSchedulerService := service.NewBaaSSchedulerService(
		gormDB,
		redisClient,
		deviceService,
		dataService,
		sceneService,
	)
	amisService := service.NewAmisService(gormDB, redisClient, jwtManager, authService, deviceService)
	projectService := service.NewProjectService(gormDB, redisClient, amisService)
	templateService := service.NewTemplateService(projectService)
	projectVersionService := service.NewProjectVersionService(gormDB, redisClient)
	appPackageService := service.NewAppPackageService(gormDB, redisClient)
	appReleaseService := service.NewAppReleaseService(gormDB, redisClient, cfg.App.PublicBaseURL, deviceService)
	auditService := service.NewAuditService(gormDB, redisClient)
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
		baasDatabaseService,
		sceneService,
	)
	apiPlatformService.SetMQTTClient(mqttClient)
	goviewService := service.NewGoviewService(gormDB, redisClient, jwtManager, authService, deviceService, dataService)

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
		func(ctx context.Context, tenantCode string) (*realtime.DeviceStatusRefreshResult, error) {
			// 监控广播只读回读已就绪现场网关，不触发发现、控制或遥测历史写入。
			refresh, err := deviceGatewayService.ReadRealtimeDeviceStates(ctx, tenantCode)
			if err != nil {
				return nil, err
			}
			result := &realtime.DeviceStatusRefreshResult{
				SourceStatus:  "snapshot",
				SourceMessage: "当前工作空间未配置可用的现场实时网关",
				States:        make(map[uint]realtime.DeviceStatusRefreshState, len(refresh.States)),
			}
			for _, state := range refresh.States {
				result.States[state.DeviceID] = realtime.DeviceStatusRefreshState{
					Status:       state.Status,
					StatusSource: state.StatusSource,
					ReportedAt:   state.ReportedAt,
				}
			}

			switch {
			case refresh.GatewayCount == 0:
				return result, nil
			case refresh.FailedGatewayCount == refresh.GatewayCount:
				result.SourceMessage = "Home Assistant 实时回读失败，当前展示最近同步快照"
				if refresh.LastError != "" {
					result.SourceMessage += "：" + refresh.LastError
				}
			case refresh.FailedGatewayCount > 0 || refresh.RefreshedDeviceCount < refresh.ExpectedDeviceCount:
				result.SourceStatus = "partial"
				result.SourceMessage = fmt.Sprintf("已实时回读 %d/%d 条 Home Assistant 实体", refresh.RefreshedDeviceCount, refresh.ExpectedDeviceCount)
				result.RefreshedAt = time.Now()
			default:
				result.SourceStatus = "live"
				result.SourceMessage = fmt.Sprintf("已实时回读 %d 条 Home Assistant 实体", refresh.RefreshedDeviceCount)
				result.RefreshedAt = time.Now()
			}
			return result, nil
		},
	)
	deviceStatusHub.SetScopeResolver(func(
		ctx context.Context,
		tenantCode string,
		userID uint,
	) (*realtime.DeviceStatusScope, error) {
		// 每轮广播重新读取用户与策略，确保授权调整无需重新登录即可生效。
		scope, err := deviceService.ResolveDeviceAccessScopeForUser(ctx, tenantCode, userID, "view")
		if err != nil {
			return nil, err
		}
		return &realtime.DeviceStatusScope{
			Restricted: scope.Restricted,
			DeviceIDs:  scope.DeviceIDs,
		}, nil
	})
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
			Dashboard:       dashboardService,
			Roles:           roleService,
			Tenants:         tenantService,
			Users:           userService,
			Devices:         deviceService,
			DeviceGateway:   deviceGatewayService,
			DeviceModels:    deviceModelService,
			DeviceAccess:    deviceAccessService,
			Scenes:          sceneService,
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
		middleware.CasbinMiddleware(enforcer, authService),
	)

	return &Application{
		Config:   cfg,
		Logger:   log,
		DB:       gormDB,
		SQLDB:    sqlDB,
		Redis:    redisClient,
		MQTT:     mqttClient,
		InfluxDB: influxStore,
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

	// 关闭外部基础设施客户端，避免连接在进程退出阶段继续重连。
	if a.MQTT != nil {
		a.MQTT.Close()
	}
	if a.InfluxDB != nil {
		a.InfluxDB.Close()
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
