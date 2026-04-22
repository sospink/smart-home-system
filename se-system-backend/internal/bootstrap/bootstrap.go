package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"
	"smart-home-system/se-system-backend/internal/storage"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Initialize 负责完成迁移、Casbin 初始化与种子数据准备。
func Initialize(
	db *gorm.DB,
	cfg config.Config,
	log *zap.Logger,
	minioClient *minio.Client,
) (*casbin.Enforcer, error) {
	// 先执行表结构迁移，保证后续种子数据写入有明确的数据载体。
	if err := migrate(db); err != nil {
		return nil, err
	}

	enforcer, err := newEnforcer(db, cfg.Casbin.ModelPath)
	if err != nil {
		return nil, err
	}

	// 先准备工作空间，再写入按租户隔离的角色与账号数据。
	if err := seedTenants(db); err != nil {
		return nil, err
	}

	// 迁移完成后写入基础角色、管理员账号、示例设备和默认权限规则。
	if err := seedRoles(db); err != nil {
		return nil, err
	}

	if err := seedAdminUser(db, cfg.Bootstrap); err != nil {
		return nil, err
	}

	if err := seedDemoUsers(db); err != nil {
		return nil, err
	}

	if err := seedDevices(db); err != nil {
		return nil, err
	}

	if err := seedDeviceGateway(db); err != nil {
		return nil, err
	}

	if err := seedDeviceModels(db); err != nil {
		return nil, err
	}

	if err := seedBaaSCollections(db, cfg.BaaS.DatabaseCapacityGB); err != nil {
		return nil, err
	}

	if err := seedBaaSRecords(db); err != nil {
		return nil, err
	}

	if err := seedBaaSObjectFiles(db, minioClient); err != nil {
		return nil, err
	}

	if err := seedBaaSScheduledTasks(db); err != nil {
		return nil, err
	}

	if err := seedBaaSCloudFunctions(db); err != nil {
		return nil, err
	}

	if err := seedDataCollectionRules(db); err != nil {
		return nil, err
	}

	if err := seedTelemetryPoints(db); err != nil {
		return nil, err
	}

	if err := seedProjects(db); err != nil {
		return nil, err
	}

	if err := seedProjectVersions(db); err != nil {
		return nil, err
	}

	if err := seedPackages(db); err != nil {
		return nil, err
	}

	if err := seedReleases(db); err != nil {
		return nil, err
	}

	if err := seedDeviceAccessPolicies(db); err != nil {
		return nil, err
	}

	if err := seedPolicies(enforcer); err != nil {
		return nil, err
	}

	log.Info("启动初始化完成")

	return enforcer, nil
}

// migrate 负责执行当前阶段必要的表结构迁移。
func migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.Role{},
		&model.User{},
		&model.GoviewProject{},
		&model.GoviewProjectData{},
		&model.GoviewFile{},
		&model.Device{},
		&model.DeviceGateway{},
		&model.DeviceModelDefinition{},
		&model.BaaSCollection{},
		&model.BaaSRecord{},
		&model.BaaSCloudFunction{},
		&model.BaaSObjectFile{},
		&model.BaaSScheduledTask{},
		&model.DataCollectionRule{},
		&model.TelemetryPoint{},
		&model.Tenant{},
		&model.AppProject{},
		&model.AppProjectLowcodePage{},
		&model.AppProjectVersion{},
		&model.AppPackage{},
		&model.AppRelease{},
		&model.DeviceAccessPolicy{},
		&model.AuditLog{},
	); err != nil {
		return fmt.Errorf("执行表结构迁移失败: %w", err)
	}

	if err := migrateRoleTenantScope(db); err != nil {
		return err
	}

	if err := migrateDeviceGatewayTenantScope(db); err != nil {
		return err
	}

	if err := migrateDeviceModelTenantScope(db); err != nil {
		return err
	}

	if err := migrateBaaSFunctionTenantScope(db); err != nil {
		return err
	}

	return nil
}

// migrateRoleTenantScope 负责把角色表从全局唯一编码迁移为“租户 + 编码”联合唯一。
func migrateRoleTenantScope(db *gorm.DB) error {
	if db.Migrator().HasIndex(&model.Role{}, "code") {
		if err := db.Migrator().DropIndex(&model.Role{}, "code"); err != nil {
			return fmt.Errorf("删除角色旧唯一索引失败: %w", err)
		}
	}
	if db.Migrator().HasIndex(&model.Role{}, "idx_roles_code") {
		if err := db.Migrator().DropIndex(&model.Role{}, "idx_roles_code"); err != nil {
			return fmt.Errorf("删除角色旧索引 idx_roles_code 失败: %w", err)
		}
	}

	if db.Migrator().HasIndex(&model.Role{}, "uk_role_tenant_code") {
		return nil
	}

	if err := db.Migrator().CreateIndex(&model.Role{}, "uk_role_tenant_code"); err != nil {
		return fmt.Errorf("创建角色租户联合唯一索引失败: %w", err)
	}

	return nil
}

// migrateDeviceGatewayTenantScope 负责把设备接入网关表迁移为“租户 + 网关编码”联合唯一。
func migrateDeviceGatewayTenantScope(db *gorm.DB) error {
	if db.Migrator().HasIndex(&model.DeviceGateway{}, "gateway_code") {
		if err := db.Migrator().DropIndex(&model.DeviceGateway{}, "gateway_code"); err != nil {
			return fmt.Errorf("删除网关旧唯一索引失败: %w", err)
		}
	}
	if db.Migrator().HasIndex(&model.DeviceGateway{}, "idx_device_gateways_gateway_code") {
		if err := db.Migrator().DropIndex(&model.DeviceGateway{}, "idx_device_gateways_gateway_code"); err != nil {
			return fmt.Errorf("删除网关旧索引 idx_device_gateways_gateway_code 失败: %w", err)
		}
	}

	if db.Migrator().HasIndex(&model.DeviceGateway{}, "uk_device_gateway_tenant_code") {
		return nil
	}

	if err := db.Migrator().CreateIndex(&model.DeviceGateway{}, "uk_device_gateway_tenant_code"); err != nil {
		return fmt.Errorf("创建设备网关租户联合唯一索引失败: %w", err)
	}

	return nil
}

// migrateDeviceModelTenantScope 负责把设备模型表迁移为“租户 + 模型编码”联合唯一。
func migrateDeviceModelTenantScope(db *gorm.DB) error {
	if db.Migrator().HasIndex(&model.DeviceModelDefinition{}, "model_code") {
		if err := db.Migrator().DropIndex(&model.DeviceModelDefinition{}, "model_code"); err != nil {
			return fmt.Errorf("删除设备模型旧唯一索引失败: %w", err)
		}
	}
	if db.Migrator().HasIndex(&model.DeviceModelDefinition{}, "idx_device_model_definitions_model_code") {
		if err := db.Migrator().DropIndex(&model.DeviceModelDefinition{}, "idx_device_model_definitions_model_code"); err != nil {
			return fmt.Errorf("删除设备模型旧索引 idx_device_model_definitions_model_code 失败: %w", err)
		}
	}

	if db.Migrator().HasIndex(&model.DeviceModelDefinition{}, "uk_device_model_tenant_code") {
		return nil
	}

	if err := db.Migrator().CreateIndex(&model.DeviceModelDefinition{}, "uk_device_model_tenant_code"); err != nil {
		return fmt.Errorf("创建设备模型租户联合唯一索引失败: %w", err)
	}

	return nil
}

// migrateBaaSFunctionTenantScope 负责把云函数表迁移为“租户 + 函数编码”联合唯一。
func migrateBaaSFunctionTenantScope(db *gorm.DB) error {
	if db.Migrator().HasIndex(&model.BaaSCloudFunction{}, "function_code") {
		if err := db.Migrator().DropIndex(&model.BaaSCloudFunction{}, "function_code"); err != nil {
			return fmt.Errorf("删除云函数旧唯一索引失败: %w", err)
		}
	}
	if db.Migrator().HasIndex(&model.BaaSCloudFunction{}, "idx_baa_s_cloud_functions_function_code") {
		if err := db.Migrator().DropIndex(&model.BaaSCloudFunction{}, "idx_baa_s_cloud_functions_function_code"); err != nil {
			return fmt.Errorf("删除云函数旧索引 idx_baa_s_cloud_functions_function_code 失败: %w", err)
		}
	}

	if db.Migrator().HasIndex(&model.BaaSCloudFunction{}, "uk_baas_function_tenant_code") {
		return nil
	}

	if err := db.Migrator().CreateIndex(&model.BaaSCloudFunction{}, "uk_baas_function_tenant_code"); err != nil {
		return fmt.Errorf("创建云函数租户联合唯一索引失败: %w", err)
	}

	return nil
}

// newEnforcer 负责基于 GORM 适配器创建 Casbin Enforcer。
func newEnforcer(db *gorm.DB, modelPath string) (*casbin.Enforcer, error) {
	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("初始化 Casbin 适配器失败: %w", err)
	}

	enforcer, err := casbin.NewEnforcer(modelPath, adapter)
	if err != nil {
		return nil, fmt.Errorf("初始化 Casbin Enforcer 失败: %w", err)
	}

	if err := enforcer.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("加载 Casbin 策略失败: %w", err)
	}

	return enforcer, nil
}

// seedRoles 负责写入系统基础角色。
func seedRoles(db *gorm.DB) error {
	var tenants []model.Tenant
	if err := db.Order("id asc").Find(&tenants).Error; err != nil {
		return fmt.Errorf("查询租户列表失败: %w", err)
	}
	if len(tenants) == 0 {
		return nil
	}

	baseRoles := []model.Role{
		{
			Code:            "admin",
			Name:            "管理员",
			Description:     "拥有系统全部管理权限",
			PermissionCodes: strings.Join(defaultAdminPermissionCodes(), ","),
		},
		{
			Code:            "developer",
			Name:            "开发者",
			Description:     "拥有开发、查看和调试相关权限",
			PermissionCodes: strings.Join(defaultDeveloperPermissionCodes(), ","),
		},
	}

	for _, tenant := range tenants {
		for _, role := range baseRoles {
			current := role
			current.TenantCode = tenant.TenantCode
			if err := db.
				Where("tenant_code = ? AND code = ?", current.TenantCode, current.Code).
				Assign(map[string]any{
					"tenant_code":      current.TenantCode,
					"name":             current.Name,
					"description":      current.Description,
					"permission_codes": current.PermissionCodes,
				}).
				FirstOrCreate(&current).Error; err != nil {
				return fmt.Errorf("写入角色数据失败: %w", err)
			}
		}
	}

	return nil
}

// seedTenants 负责写入默认多租户工作空间数据。
func seedTenants(db *gorm.DB) error {
	tenants := []model.Tenant{
		{
			TenantCode:    "sample-room-a",
			Name:          "样板间A项目组",
			WorkspaceName: "样板间A工作空间",
			Status:        "active",
			OwnerName:     "系统管理员",
			MemberCount:   6,
			ProjectCount:  4,
			Description:   "负责样板间A的设备联调、低代码应用开发和发布验证。",
			IsCurrent:     true,
		},
		{
			TenantCode:    "sample-room-b",
			Name:          "样板间B项目组",
			WorkspaceName: "样板间B工作空间",
			Status:        "active",
			OwnerName:     "开发负责人",
			MemberCount:   4,
			ProjectCount:  3,
			Description:   "负责样板间B的环境监测、能源管理和数字大屏接入。",
			IsCurrent:     false,
		},
	}

	for _, tenant := range tenants {
		current := tenant
		if err := db.
			Where("tenant_code = ?", current.TenantCode).
			Assign(map[string]any{
				"name":           current.Name,
				"workspace_name": current.WorkspaceName,
				"status":         current.Status,
				"owner_name":     current.OwnerName,
				"member_count":   current.MemberCount,
				"project_count":  current.ProjectCount,
				"description":    current.Description,
				"is_current":     current.IsCurrent,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入默认租户失败: %w", err)
		}
	}

	return nil
}

// seedAdminUser 负责写入系统默认管理员账号。
func seedAdminUser(db *gorm.DB, cfg config.BootstrapConfig) error {
	passwordHash, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return fmt.Errorf("生成管理员密码哈希失败: %w", err)
	}

	adminUser := model.User{
		Username:     cfg.AdminUsername,
		DisplayName:  cfg.AdminDisplayName,
		Email:        "admin@smart-home.local",
		PasswordHash: passwordHash,
		RoleCode:     "admin",
		TenantCode:   "sample-room-a",
		Status:       "active",
	}

	if err := db.
		Where("username = ?", adminUser.Username).
		Assign(map[string]any{
			"display_name":  adminUser.DisplayName,
			"email":         adminUser.Email,
			"password_hash": adminUser.PasswordHash,
			"role_code":     adminUser.RoleCode,
			"tenant_code":   adminUser.TenantCode,
			"status":        adminUser.Status,
		}).
		FirstOrCreate(&adminUser).Error; err != nil {
		return fmt.Errorf("写入管理员账号失败: %w", err)
	}

	return nil
}

// seedDemoUsers 负责补充设备访问权限控制页所需的演示账号。
func seedDemoUsers(db *gorm.DB) error {
	demoUsers := []struct {
		Username    string
		DisplayName string
		Email       string
		Password    string
		RoleCode    string
		TenantCode  string
	}{
		{
			Username:    "developer-demo",
			DisplayName: "开发演示账号",
			Email:       "developer@smart-home.local",
			Password:    "change_me",
			RoleCode:    "developer",
			TenantCode:  "sample-room-a",
		},
		{
			Username:    "ops-reviewer",
			DisplayName: "运维审查员",
			Email:       "ops-reviewer@smart-home.local",
			Password:    "change_me",
			RoleCode:    "developer",
			TenantCode:  "sample-room-b",
		},
	}

	for _, user := range demoUsers {
		passwordHash, err := auth.HashPassword(user.Password)
		if err != nil {
			return fmt.Errorf("生成演示账号密码哈希失败: %w", err)
		}

		current := model.User{
			Username:     user.Username,
			DisplayName:  user.DisplayName,
			Email:        user.Email,
			PasswordHash: passwordHash,
			RoleCode:     user.RoleCode,
			TenantCode:   user.TenantCode,
			Status:       "active",
		}

		if err := db.
			Where("username = ?", current.Username).
			Assign(map[string]any{
				"display_name":  current.DisplayName,
				"email":         current.Email,
				"password_hash": current.PasswordHash,
				"role_code":     current.RoleCode,
				"tenant_code":   current.TenantCode,
				"status":        current.Status,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入演示账号失败: %w", err)
		}
	}

	return nil
}

// seedDevices 负责为开发阶段准备少量默认设备数据。
func seedDevices(db *gorm.DB) error {
	devices := []model.Device{
		{
			Name:        "客厅主灯",
			ProductKey:  "light-living-room-001",
			Category:    "light",
			TenantCode:  "sample-room-a",
			GroupName:   "客厅",
			Tags:        "照明,主灯",
			Status:      "online",
			Description: "客厅主照明设备",
		},
		{
			Name:        "卧室空调",
			ProductKey:  "ac-bedroom-001",
			Category:    "air_conditioner",
			TenantCode:  "sample-room-b",
			GroupName:   "卧室",
			Tags:        "空调,温控",
			Status:      "offline",
			Description: "卧室环境调节设备",
		},
		{
			Name:        "玄关门锁",
			ProductKey:  "lock-entry-001",
			Category:    "door_lock",
			TenantCode:  "sample-room-a",
			GroupName:   "玄关",
			Tags:        "门锁,安防",
			Status:      "online",
			Description: "玄关门锁与来访场景联动设备",
		},
		{
			Name:        "书房环境传感器",
			ProductKey:  "sensor-study-001",
			Category:    "sensor",
			TenantCode:  "sample-room-b",
			GroupName:   "书房",
			Tags:        "传感器,环境",
			Status:      "online",
			Description: "书房温湿度与空气质量传感器",
		},
	}

	for _, device := range devices {
		current := device
		if err := db.
			Where("product_key = ?", current.ProductKey).
			Assign(map[string]any{
				"name":        current.Name,
				"category":    current.Category,
				"tenant_code": current.TenantCode,
				"group_name":  current.GroupName,
				"tags":        current.Tags,
				"status":      current.Status,
				"description": current.Description,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入默认设备失败: %w", err)
		}
	}

	return nil
}

// seedDeviceGateway 负责初始化统一接入网关演示数据。
func seedDeviceGateway(db *gorm.DB) error {
	type gatewaySeed struct {
		TenantCode      string
		Name            string
		GatewayCode     string
		Host            string
		ProtocolSummary string
		Description     string
	}

	seeds := []gatewaySeed{
		{
			TenantCode:      "sample-room-a",
			Name:            "样板间A统一接入网关",
			GatewayCode:     "gateway-room-a-main",
			Host:            "10.10.0.15",
			ProtocolSummary: "Zigbee / WiFi / BLE / MQTT",
			Description:     "统一管理样板间A主流智能家居协议的接入、认证、指令转发与状态同步。",
		},
		{
			TenantCode:      "sample-room-b",
			Name:            "样板间B统一接入网关",
			GatewayCode:     "gateway-room-b-main",
			Host:            "10.10.0.25",
			ProtocolSummary: "WiFi / BLE / MQTT",
			Description:     "统一管理样板间B环境监测、能源管理与安防设备的接入链路。",
		},
	}

	for _, seed := range seeds {
		gateway := model.DeviceGateway{
			TenantCode:      seed.TenantCode,
			Name:            seed.Name,
			GatewayCode:     seed.GatewayCode,
			Status:          "active",
			Host:            seed.Host,
			Port:            1883,
			ProtocolSummary: seed.ProtocolSummary,
			Description:     seed.Description,
			LastHeartbeatAt: time.Now(),
		}

		if err := db.
			Where("tenant_code = ? AND gateway_code = ?", gateway.TenantCode, gateway.GatewayCode).
			Assign(map[string]any{
				"tenant_code":       gateway.TenantCode,
				"name":              gateway.Name,
				"status":            gateway.Status,
				"host":              gateway.Host,
				"port":              gateway.Port,
				"protocol_summary":  gateway.ProtocolSummary,
				"description":       gateway.Description,
				"last_heartbeat_at": gateway.LastHeartbeatAt,
			}).
			FirstOrCreate(&gateway).Error; err != nil {
			return fmt.Errorf("写入设备接入网关失败: %w", err)
		}
	}

	return nil
}

// seedDeviceModels 负责初始化设备模型管理页的演示数据。
func seedDeviceModels(db *gorm.DB) error {
	type deviceModelSeed struct {
		Name             string
		ModelCode        string
		Category         string
		PropertyCodes    []string
		FunctionCodes    []string
		EventCodes       []string
		Description      string
		BoundDeviceCount int
	}

	seeds := []deviceModelSeed{
		{
			Name:             "智能照明模型",
			ModelCode:        "model-light-basic",
			Category:         "light",
			PropertyCodes:    []string{"power", "brightness", "color_temperature"},
			FunctionCodes:    []string{"turn_on", "turn_off", "scene_switch"},
			EventCodes:       []string{"fault", "energy_report"},
			Description:      "适用于主灯、筒灯、氛围灯等智能照明设备。",
			BoundDeviceCount: 8,
		},
		{
			Name:             "环境调节模型",
			ModelCode:        "model-ac-smart",
			Category:         "air_conditioner",
			PropertyCodes:    []string{"temperature", "humidity", "wind_speed"},
			FunctionCodes:    []string{"set_mode", "set_target_temperature", "turn_off"},
			EventCodes:       []string{"offline", "maintenance_due"},
			Description:      "适用于空调、新风、地暖等环境调节设备。",
			BoundDeviceCount: 5,
		},
		{
			Name:             "安防监控模型",
			ModelCode:        "model-security-basic",
			Category:         "security",
			PropertyCodes:    []string{"online", "battery", "motion_detected"},
			FunctionCodes:    []string{"arm", "disarm", "capture_snapshot"},
			EventCodes:       []string{"alarm", "tamper", "low_battery"},
			Description:      "适用于门磁、摄像头、红外传感器等安防设备。",
			BoundDeviceCount: 6,
		},
	}

	tenantCodes := []string{"sample-room-a", "sample-room-b"}

	for _, tenantCode := range tenantCodes {
		for _, seed := range seeds {
			propertyCodes, err := json.Marshal(seed.PropertyCodes)
			if err != nil {
				return fmt.Errorf("序列化设备模型属性失败: %w", err)
			}
			functionCodes, err := json.Marshal(seed.FunctionCodes)
			if err != nil {
				return fmt.Errorf("序列化设备模型功能点失败: %w", err)
			}
			eventCodes, err := json.Marshal(seed.EventCodes)
			if err != nil {
				return fmt.Errorf("序列化设备模型事件失败: %w", err)
			}

			current := model.DeviceModelDefinition{
				TenantCode:       tenantCode,
				Name:             seed.Name,
				ModelCode:        seed.ModelCode,
				Category:         seed.Category,
				PropertyCodes:    string(propertyCodes),
				FunctionCodes:    string(functionCodes),
				EventCodes:       string(eventCodes),
				Description:      seed.Description,
				BoundDeviceCount: seed.BoundDeviceCount,
			}

			if err := db.
				Where("tenant_code = ? AND model_code = ?", current.TenantCode, current.ModelCode).
				Assign(map[string]any{
					"tenant_code":        current.TenantCode,
					"name":               current.Name,
					"category":           current.Category,
					"property_codes":     current.PropertyCodes,
					"function_codes":     current.FunctionCodes,
					"event_codes":        current.EventCodes,
					"description":        current.Description,
					"bound_device_count": current.BoundDeviceCount,
				}).
				FirstOrCreate(&current).Error; err != nil {
				return fmt.Errorf("写入设备模型失败: %w", err)
			}
		}
	}

	return nil
}

// seedProjects 负责为应用项目管理页准备默认项目数据。
func seedProjects(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.AppProject{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查应用项目数量失败: %w", err)
	}

	if count > 0 {
		return nil
	}

	projects := []model.AppProject{
		{
			TenantCode:     "sample-room-a",
			Name:           "全屋照明中控",
			ProjectCode:    "lighting-control-demo",
			TargetType:     "Web",
			Status:         "published",
			TemplateName:   "智能照明模板",
			ModuleCount:    6,
			ComponentCount: 18,
			OwnerName:      "系统管理员",
			Description:    "用于样板间灯光控制、回家模式和亮度联动演示。",
			EntryPath:      "/apps/lighting-control-demo",
			Domain:         "https://lighting-demo.local",
			LatestVersion:  "v1.2.0",
		},
		{
			TenantCode:     "sample-room-b",
			Name:           "环境调节看板",
			ProjectCode:    "climate-dashboard-demo",
			TargetType:     "Web",
			Status:         "draft",
			TemplateName:   "环境调节模板",
			ModuleCount:    5,
			ComponentCount: 14,
			OwnerName:      "系统管理员",
			Description:    "用于空调、新风和环境传感器联动配置。",
			EntryPath:      "/apps/climate-dashboard-demo",
			LatestVersion:  "v1.0.3",
		},
		{
			TenantCode:     "sample-room-a",
			Name:           "样板间巡检 H5",
			ProjectCode:    "showroom-inspection-h5",
			TargetType:     "H5",
			Status:         "draft",
			TemplateName:   "设备巡检模板",
			ModuleCount:    4,
			ComponentCount: 11,
			OwnerName:      "系统管理员",
			Description:    "用于移动巡检、扫码查看和告警确认。",
			EntryPath:      "/apps/showroom-inspection-h5",
			LatestVersion:  "v1.0.0",
		},
	}

	if err := db.Create(&projects).Error; err != nil {
		return fmt.Errorf("写入默认应用项目失败: %w", err)
	}

	return nil
}

// seedProjectVersions 负责为默认项目准备基础版本历史数据。
func seedProjectVersions(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.AppProjectVersion{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查应用版本数量失败: %w", err)
	}

	if count > 0 {
		return nil
	}

	var projects []model.AppProject
	if err := db.Find(&projects).Error; err != nil {
		return fmt.Errorf("查询默认应用项目失败: %w", err)
	}

	versions := make([]model.AppProjectVersion, 0, len(projects))
	for _, project := range projects {
		snapshot, err := buildProjectVersionSnapshot(project)
		if err != nil {
			return err
		}

		versions = append(versions, model.AppProjectVersion{
			ProjectID:   project.ID,
			VersionCode: project.LatestVersion,
			VersionName: "初始化版本",
			ChangeLog:   "系统初始化时生成的默认版本快照。",
			TriggerType: "manual",
			CreatedBy:   project.OwnerName,
			Snapshot:    snapshot,
		})
	}

	if len(versions) == 0 {
		return nil
	}

	if err := db.Create(&versions).Error; err != nil {
		return fmt.Errorf("写入默认应用版本失败: %w", err)
	}

	return nil
}

// seedPackages 负责为应用打包页准备默认打包记录。
func seedPackages(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.AppPackage{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查应用打包记录数量失败: %w", err)
	}

	if count > 0 {
		return nil
	}

	var project model.AppProject
	if err := db.Where("project_code = ?", "lighting-control-demo").First(&project).Error; err != nil {
		return fmt.Errorf("查询默认打包项目失败: %w", err)
	}

	var version model.AppProjectVersion
	if err := db.
		Where("project_id = ? AND version_code = ?", project.ID, project.LatestVersion).
		First(&version).Error; err != nil {
		return fmt.Errorf("查询默认打包版本失败: %w", err)
	}

	appPackage := model.AppPackage{
		ProjectID:     project.ID,
		VersionID:     &version.ID,
		PackageCode:   "pkg-lighting-control-demo-init",
		PackageName:   "lighting-control-demo-v1.2.0-h5",
		SourceVersion: project.LatestVersion,
		TargetType:    "H5",
		Status:        "success",
		ArtifactName:  "lighting-control-demo-v1.2.0-h5.zip",
		ArtifactURL:   "/api/v1/packages/pkg-lighting-control-demo-init/download",
		PreviewURL:    "https://preview.smart-home.local/lighting-control-demo/v1.2.0",
		QRContent:     "https://preview.smart-home.local/lighting-control-demo/v1.2.0",
		TriggerType:   "manual",
		CreatedBy:     project.OwnerName,
		Summary:       "全屋照明中控已打包为 H5 压缩包，可直接下载并扫码预览。",
	}

	if err := db.Create(&appPackage).Error; err != nil {
		return fmt.Errorf("写入默认打包记录失败: %w", err)
	}

	return nil
}

// seedReleases 负责为应用发布页准备默认发布记录。
func seedReleases(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.AppRelease{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查应用发布记录数量失败: %w", err)
	}

	if count > 0 {
		return nil
	}

	var project model.AppProject
	if err := db.Where("project_code = ?", "lighting-control-demo").First(&project).Error; err != nil {
		return fmt.Errorf("查询默认发布项目失败: %w", err)
	}

	var appPackage model.AppPackage
	if err := db.Where("project_id = ?", project.ID).Order("created_at desc").First(&appPackage).Error; err != nil {
		return fmt.Errorf("查询默认发布打包记录失败: %w", err)
	}

	appRelease := model.AppRelease{
		ProjectID:     project.ID,
		PackageID:     &appPackage.ID,
		ReleaseCode:   "rel-lighting-control-demo-init",
		ReleaseName:   "lighting-control-demo-v1.2.0-cloud",
		PublishTarget: "cloud",
		Environment:   "云端正式环境",
		Status:        "success",
		SourceVersion: project.LatestVersion,
		PackageName:   appPackage.PackageName,
		AccessURL:     "https://lighting-control-demo.cloud.smart-home.local?env=云端正式环境",
		Domain:        "https://lighting-control-demo.cloud.smart-home.local",
		ShareURL:      "https://lighting-control-demo.cloud.smart-home.local?env=云端正式环境&from=share",
		PublishedBy:   project.OwnerName,
		Summary:       "全屋照明中控已发布到云端正式环境，可直接通过独立地址访问。",
	}

	if err := db.Create(&appRelease).Error; err != nil {
		return fmt.Errorf("写入默认应用发布记录失败: %w", err)
	}

	return nil
}

// seedBaaSCollections 负责初始化云端数据库集合定义。
func seedBaaSCollections(db *gorm.DB, databaseCapacityGB int) error {
	collections := []model.BaaSCollection{
		{
			Name:           "设备遥测数据",
			CollectionCode: "device-telemetry",
			Description:    "用于展示环境监测、能耗统计和设备状态的结构化数据集合。",
			SchemaJSON:     `[{"field":"device_code","type":"string"},{"field":"temperature","type":"number"},{"field":"humidity","type":"number"},{"field":"reported_at","type":"datetime"}]`,
			StorageQuotaGB: databaseCapacityGB,
			RecordCount:    2,
		},
		{
			Name:           "场景执行记录",
			CollectionCode: "scene-executions",
			Description:    "用于展示场景触发结果、执行耗时和目标设备反馈。",
			SchemaJSON:     `[{"field":"scene_code","type":"string"},{"field":"status","type":"string"},{"field":"duration_ms","type":"number"},{"field":"triggered_at","type":"datetime"}]`,
			StorageQuotaGB: databaseCapacityGB,
			RecordCount:    1,
		},
	}

	for _, collection := range collections {
		current := collection
		if err := db.Where("collection_code = ?", current.CollectionCode).
			Assign(map[string]any{
				"name":             current.Name,
				"description":      current.Description,
				"schema_json":      current.SchemaJSON,
				"storage_quota_gb": current.StorageQuotaGB,
				"record_count":     current.RecordCount,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入云端数据库集合失败: %w", err)
		}
	}

	return nil
}

// seedBaaSRecords 负责初始化云端数据库演示记录。
func seedBaaSRecords(db *gorm.DB) error {
	var telemetryCollection model.BaaSCollection
	if err := db.Where("collection_code = ?", "device-telemetry").First(&telemetryCollection).Error; err != nil {
		return fmt.Errorf("查询设备遥测集合失败: %w", err)
	}

	var sceneCollection model.BaaSCollection
	if err := db.Where("collection_code = ?", "scene-executions").First(&sceneCollection).Error; err != nil {
		return fmt.Errorf("查询场景执行集合失败: %w", err)
	}

	records := []model.BaaSRecord{
		{
			CollectionID: telemetryCollection.ID,
			RecordKey:    "living-room-telemetry",
			Title:        "客厅环境数据",
			PayloadJSON:  `{"device_code":"env-living-room-01","temperature":24.6,"humidity":48,"reported_at":"2026-04-13T10:00:00+08:00"}`,
		},
		{
			CollectionID: telemetryCollection.ID,
			RecordKey:    "bedroom-telemetry",
			Title:        "卧室环境数据",
			PayloadJSON:  `{"device_code":"env-bedroom-01","temperature":23.2,"humidity":52,"reported_at":"2026-04-13T10:03:00+08:00"}`,
		},
		{
			CollectionID: sceneCollection.ID,
			RecordKey:    "scene-night-mode",
			Title:        "夜间回家场景执行",
			PayloadJSON:  `{"scene_code":"night-home","status":"success","duration_ms":1380,"triggered_at":"2026-04-13T09:40:00+08:00"}`,
		},
	}

	for _, record := range records {
		current := record
		current.PayloadSize = int64(len(current.PayloadJSON))
		if err := db.Where("collection_id = ? AND record_key = ?", current.CollectionID, current.RecordKey).
			Assign(map[string]any{
				"title":        current.Title,
				"payload_json": current.PayloadJSON,
				"payload_size": current.PayloadSize,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入云端数据库记录失败: %w", err)
		}
	}

	return nil
}

// seedBaaSObjectFiles 负责初始化对象存储演示文件。
func seedBaaSObjectFiles(db *gorm.DB, minioClient *minio.Client) error {
	files := []struct {
		BucketName  string
		FileName    string
		StoredName  string
		ContentType string
		Category    string
		Content     string
		UploadedBy  string
	}{
		{
			BucketName:  "smart-home-assets",
			FileName:    "device-manual.txt",
			StoredName:  "device-manual-seed.txt",
			ContentType: "text/plain",
			Category:    "document",
			Content:     "工业级全屋智能中枢控制系统对象存储演示文件。",
			UploadedBy:  "系统管理员",
		},
		{
			BucketName:  "smart-home-assets",
			FileName:    "energy-report.json",
			StoredName:  "energy-report-seed.json",
			ContentType: "application/json",
			Category:    "asset",
			Content:     `{"month":"2026-04","electricity_kwh":328.6,"water_m3":24.1}`,
			UploadedBy:  "系统管理员",
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	for _, file := range files {
		objectKey := "seed/" + file.StoredName
		if err := storage.EnsureBucket(ctx, minioClient, file.BucketName); err != nil {
			return err
		}
		if _, err := minioClient.PutObject(
			ctx,
			file.BucketName,
			objectKey,
			bytes.NewReader([]byte(file.Content)),
			int64(len(file.Content)),
			minio.PutObjectOptions{ContentType: file.ContentType},
		); err != nil {
			return fmt.Errorf("写入 MinIO 对象存储演示文件失败: %w", err)
		}

		current := model.BaaSObjectFile{
			BucketName:  file.BucketName,
			FileName:    file.FileName,
			StoredName:  file.StoredName,
			ContentType: file.ContentType,
			Category:    file.Category,
			SizeBytes:   int64(len(file.Content)),
			StoragePath: objectKey,
			UploadedBy:  file.UploadedBy,
		}
		if err := db.Where("stored_name = ?", current.StoredName).
			Assign(map[string]any{
				"bucket_name":  current.BucketName,
				"file_name":    current.FileName,
				"content_type": current.ContentType,
				"category":     current.Category,
				"size_bytes":   current.SizeBytes,
				"storage_path": current.StoragePath,
				"uploaded_by":  current.UploadedBy,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入对象存储元数据失败: %w", err)
		}
	}

	return nil
}

// seedBaaSScheduledTasks 负责初始化分钟级定时任务演示数据。
func seedBaaSScheduledTasks(db *gorm.DB) error {
	now := time.Now()
	nextFiveMinutes := now.Add(5 * time.Minute).Truncate(time.Minute)
	nextTenMinutes := now.Add(10 * time.Minute).Truncate(time.Minute)

	tasks := []model.BaaSScheduledTask{
		{
			Name:            "客厅灯光定时巡检",
			TaskCode:        "living-room-light-check",
			TaskType:        "device-control",
			Status:          "active",
			IntervalMinutes: 5,
			TargetValue:     "light-living-room-001",
			ActionSummary:   "每 5 分钟检查一次客厅灯光在线状态并尝试恢复控制连接。",
			LastResult:      "自动调度执行成功",
			RunCount:        3,
			CreatedBy:       "系统管理员",
			NextRunAt:       &nextFiveMinutes,
		},
		{
			Name:            "能耗数据定时采集",
			TaskCode:        "energy-report-collect",
			TaskType:        "data-collect",
			Status:          "active",
			IntervalMinutes: 10,
			TargetValue:     "energy-board-main",
			ActionSummary:   "每 10 分钟采集一次主配电箱能耗数据并入库。",
			LastResult:      "自动调度执行成功",
			RunCount:        5,
			CreatedBy:       "系统管理员",
			NextRunAt:       &nextTenMinutes,
		},
	}

	for _, task := range tasks {
		current := task
		if err := db.Where("task_code = ?", current.TaskCode).
			Assign(map[string]any{
				"name":             current.Name,
				"task_type":        current.TaskType,
				"status":           current.Status,
				"interval_minutes": current.IntervalMinutes,
				"target_value":     current.TargetValue,
				"action_summary":   current.ActionSummary,
				"last_result":      current.LastResult,
				"run_count":        current.RunCount,
				"created_by":       current.CreatedBy,
				"next_run_at":      current.NextRunAt,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入定时任务失败: %w", err)
		}
	}

	return nil
}

// seedBaaSCloudFunctions 负责初始化云函数管理页的演示函数。
func seedBaaSCloudFunctions(db *gorm.DB) error {
	functions := []model.BaaSCloudFunction{
		{
			TenantCode:     "sample-room-a",
			Name:           "设备状态聚合函数",
			FunctionCode:   "device-status-aggregator",
			Runtime:        "nodejs",
			Status:         "active",
			TriggerType:    "http",
			TimeoutSeconds: 15,
			EntryHandler:   "handler",
			Description:    "用于聚合设备在线率、告警数和平均响应时间的 Node.js 云函数。",
			SourceCode: `exports.handler = async (payload) => {
  const devices = Array.isArray(payload.devices) ? payload.devices : [];
  const onlineCount = devices.filter((item) => item.status === "online").length;
  return {
    project: payload.project || "样板间A",
    total: devices.length,
    onlineCount,
    offlineCount: Math.max(devices.length - onlineCount, 0),
    generatedAt: new Date().toISOString(),
  };
};`,
			LastRunStatus:     "success",
			LastRunDurationMS: 18,
			LastRunLog:        "Node.js 云函数执行成功",
			LastRunOutput:     `{"project":"样板间A","total":3,"onlineCount":2,"offlineCount":1}`,
			LastRunAt:         time.Now().Add(-15 * time.Minute),
			CreatedBy:         "系统管理员",
		},
		{
			TenantCode:     "sample-room-b",
			Name:           "能耗日报生成函数",
			FunctionCode:   "energy-daily-report",
			Runtime:        "python",
			Status:         "active",
			TriggerType:    "schedule",
			TimeoutSeconds: 20,
			EntryHandler:   "handler",
			Description:    "用于生成能源日报摘要的 Python 云函数。",
			SourceCode: `def handler(payload):
    meters = payload.get("meters", [])
    total = sum(item.get("kwh", 0) for item in meters)
    return {
        "reportDate": payload.get("reportDate", "2026-04-13"),
        "meterCount": len(meters),
        "totalKwh": round(total, 2),
        "level": "normal" if total < 500 else "warning",
    }`,
			LastRunStatus:     "success",
			LastRunDurationMS: 22,
			LastRunLog:        "Python 云函数执行成功",
			LastRunOutput:     `{"reportDate":"2026-04-13","meterCount":2,"totalKwh":328.6,"level":"normal"}`,
			LastRunAt:         time.Now().Add(-25 * time.Minute),
			CreatedBy:         "开发负责人",
		},
	}

	for _, function := range functions {
		current := function
		if err := db.Where("tenant_code = ? AND function_code = ?", current.TenantCode, current.FunctionCode).
			Assign(map[string]any{
				"tenant_code":          current.TenantCode,
				"name":                 current.Name,
				"runtime":              current.Runtime,
				"status":               current.Status,
				"trigger_type":         current.TriggerType,
				"timeout_seconds":      current.TimeoutSeconds,
				"entry_handler":        current.EntryHandler,
				"description":          current.Description,
				"source_code":          current.SourceCode,
				"last_run_status":      current.LastRunStatus,
				"last_run_duration_ms": current.LastRunDurationMS,
				"last_run_log":         current.LastRunLog,
				"last_run_output":      current.LastRunOutput,
				"last_run_at":          current.LastRunAt,
				"created_by":           current.CreatedBy,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入云函数演示数据失败: %w", err)
		}
	}

	return nil
}

// seedDataCollectionRules 负责初始化设备数据采集规则。
func seedDataCollectionRules(db *gorm.DB) error {
	deviceIDByProductKey := make(map[string]string)
	var devices []model.Device
	if err := db.Find(&devices).Error; err != nil {
		return fmt.Errorf("查询采集规则演示设备失败: %w", err)
	}
	for _, device := range devices {
		deviceIDByProductKey[device.ProductKey] = fmt.Sprintf("%d", device.ID)
	}

	rules := []model.DataCollectionRule{
		{
			Name:            "设备状态采集",
			RuleCode:        "device-status-collect",
			SourceType:      "status",
			MetricTypes:     "online_rate,response_time",
			TenantCode:      "sample-room-a",
			DeviceIDs:       strings.Join(filterNotEmpty([]string{deviceIDByProductKey["light-living-room-001"], deviceIDByProductKey["lock-entry-001"]}), ","),
			IntervalSeconds: 10,
			Status:          "active",
			LatestResult:    "最近一次采集成功，已写入设备状态和响应时延。",
			CreatedBy:       "系统管理员",
		},
		{
			Name:            "环境传感器采集",
			RuleCode:        "sensor-collect",
			SourceType:      "sensor",
			MetricTypes:     "temperature,humidity,pm25",
			TenantCode:      "sample-room-b",
			DeviceIDs:       strings.Join(filterNotEmpty([]string{deviceIDByProductKey["ac-bedroom-001"], deviceIDByProductKey["sensor-study-001"]}), ","),
			IntervalSeconds: 60,
			Status:          "active",
			LatestResult:    "最近一次采集成功，已写入温湿度和空气质量数据。",
			CreatedBy:       "系统管理员",
		},
		{
			Name:            "操作日志采集",
			RuleCode:        "operation-log-collect",
			SourceType:      "operation",
			MetricTypes:     "command_count,success_rate",
			TenantCode:      "sample-room-a",
			DeviceIDs:       strings.Join(filterNotEmpty([]string{deviceIDByProductKey["light-living-room-001"], deviceIDByProductKey["lock-entry-001"]}), ","),
			IntervalSeconds: 120,
			Status:          "active",
			LatestResult:    "最近一次采集成功，已同步关键操作日志。",
			CreatedBy:       "系统管理员",
		},
	}

	now := time.Now().Add(-8 * time.Minute)
	for index, rule := range rules {
		current := rule
		latestRunAt := now.Add(time.Duration(index*2) * time.Minute)
		current.LatestRunAt = &latestRunAt
		if err := db.Where("rule_code = ?", current.RuleCode).
			Assign(map[string]any{
				"name":             current.Name,
				"source_type":      current.SourceType,
				"metric_types":     current.MetricTypes,
				"tenant_code":      current.TenantCode,
				"device_ids":       current.DeviceIDs,
				"interval_seconds": current.IntervalSeconds,
				"status":           current.Status,
				"latest_run_at":    current.LatestRunAt,
				"latest_result":    current.LatestResult,
				"created_by":       current.CreatedBy,
			}).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入数据采集规则失败: %w", err)
		}
	}

	return nil
}

// seedTelemetryPoints 负责初始化数据服务与分析模块的演示时序数据。
func seedTelemetryPoints(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.TelemetryPoint{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查时序数据点数量失败: %w", err)
	}
	if count > 0 {
		return nil
	}

	var devices []model.Device
	if err := db.Order("id asc").Find(&devices).Error; err != nil {
		return fmt.Errorf("查询设备列表失败: %w", err)
	}

	if len(devices) == 0 {
		return nil
	}

	points := make([]model.TelemetryPoint, 0, 160)
	baseTime := time.Now().Add(-24 * time.Hour).Truncate(time.Minute)
	for index, device := range devices {
		for offset := 0; offset < 24; offset++ {
			reportedAt := baseTime.Add(time.Duration(offset) * time.Hour)
			hourFactor := float64((offset%6)+1) * 1.8
			switch device.Category {
			case "light":
				points = append(points,
					buildTelemetryPoint(device, "status", "online_rate", 92+float64(offset%4), "%", fmt.Sprintf(`{"status":"online","online_rate":%.1f}`, 92+float64(offset%4)), reportedAt),
					buildTelemetryPoint(device, "operation", "command_count", 6+hourFactor, "次", fmt.Sprintf(`{"commands":%.0f,"scene":"lighting"}`, 6+hourFactor), reportedAt.Add(8*time.Minute)),
				)
			case "air_conditioner":
				points = append(points,
					buildTelemetryPoint(device, "sensor", "temperature", 22.4+float64(offset%5)*0.4, "°C", fmt.Sprintf(`{"temperature":%.1f,"humidity":48}`, 22.4+float64(offset%5)*0.4), reportedAt),
					buildTelemetryPoint(device, "sensor", "humidity", 46+float64(offset%6), "%", fmt.Sprintf(`{"humidity":%.0f}`, 46+float64(offset%6)), reportedAt.Add(6*time.Minute)),
				)
			case "door_lock":
				points = append(points,
					buildTelemetryPoint(device, "status", "response_time", 120+float64(offset*3), "ms", fmt.Sprintf(`{"response_time":%.0f,"status":"online"}`, 120+float64(offset*3)), reportedAt),
					buildTelemetryPoint(device, "operation", "success_rate", 96-float64(offset%3), "%", fmt.Sprintf(`{"success_rate":%.0f,"scene":"security"}`, 96-float64(offset%3)), reportedAt.Add(10*time.Minute)),
				)
			default:
				points = append(points,
					buildTelemetryPoint(device, "sensor", "temperature", 24.1+float64(offset%4)*0.3, "°C", fmt.Sprintf(`{"temperature":%.1f,"pm25":%d}`, 24.1+float64(offset%4)*0.3, 24+offset%8), reportedAt),
					buildTelemetryPoint(device, "sensor", "pm25", 24+float64(offset%8), "μg/m³", fmt.Sprintf(`{"pm25":%.0f,"temperature":%.1f}`, 24+float64(offset%8), 24.1+float64(offset%4)*0.3), reportedAt.Add(5*time.Minute)),
				)
			}

			// 顺带补一组共用的能耗统计，便于图表页和统计页快速出效果。
			points = append(points, buildTelemetryPoint(
				device,
				"sensor",
				"energy_kwh",
				12.5+float64(index)*2.4+float64(offset%7),
				"kWh",
				fmt.Sprintf(`{"energy_kwh":%.1f,"device":"%s"}`, 12.5+float64(index)*2.4+float64(offset%7), device.ProductKey),
				reportedAt.Add(12*time.Minute),
			))
		}
	}

	if err := db.CreateInBatches(points, 200).Error; err != nil {
		return fmt.Errorf("写入时序数据点失败: %w", err)
	}

	return nil
}

// buildTelemetryPoint 负责统一构造时序数据点，避免种子数据字段遗漏。
func buildTelemetryPoint(
	device model.Device,
	sourceType string,
	metricType string,
	numericValue float64,
	unit string,
	payload string,
	reportedAt time.Time,
) model.TelemetryPoint {
	return model.TelemetryPoint{
		DeviceID:     device.ID,
		DeviceName:   device.Name,
		ProductKey:   device.ProductKey,
		TenantCode:   device.TenantCode,
		SourceType:   sourceType,
		MetricType:   metricType,
		NumericValue: numericValue,
		Unit:         unit,
		PayloadJSON:  payload,
		ReportedAt:   reportedAt,
	}
}

// filterNotEmpty 负责过滤空字符串，避免种子数据出现多余分隔符。
func filterNotEmpty(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			result = append(result, value)
		}
	}

	return result
}

// seedPolicies 负责写入当前阶段的最小权限策略。
func seedPolicies(enforcer *casbin.Enforcer) error {
	policies := [][]string{
		{"admin", "/api/v1/users", "GET"},
		{"admin", "/api/v1/users", "POST"},
		{"admin", "/api/v1/roles", "GET"},
		{"admin", "/api/v1/roles", "POST"},
		{"admin", "/api/v1/roles/:id", "PUT"},
		{"admin", "/api/v1/tenants", "GET"},
		{"admin", "/api/v1/tenants", "POST"},
		{"admin", "/api/v1/tenants/:id", "PUT"},
		{"admin", "/api/v1/tenants/:id/switch", "POST"},
		{"admin", "/api/v1/users/:id/status", "PATCH"},
		{"admin", "/api/v1/users/:id/reset-password", "POST"},
		{"admin", "/api/v1/users/:id", "DELETE"},
		{"admin", "/api/v1/devices", "GET"},
		{"admin", "/api/v1/devices", "POST"},
		{"admin", "/api/v1/devices/:id", "GET"},
		{"admin", "/api/v1/devices/:id", "PUT"},
		{"admin", "/api/v1/devices/:id/control", "POST"},
		{"admin", "/api/v1/devices/:id", "DELETE"},
		{"admin", "/api/v1/device-gateway/overview", "GET"},
		{"admin", "/api/v1/device-gateway/:id", "PUT"},
		{"admin", "/api/v1/device-models", "GET"},
		{"admin", "/api/v1/device-models", "POST"},
		{"admin", "/api/v1/device-models/:id", "PUT"},
		{"admin", "/api/v1/device-models/:id", "DELETE"},
		{"admin", "/api/v1/api-platform/overview", "GET"},
		{"admin", "/api/v1/api-platform/rest", "GET"},
		{"admin", "/api/v1/api-platform/websocket", "GET"},
		{"admin", "/api/v1/api-platform/mqtt", "GET"},
		{"admin", "/api/v1/api-platform/docs", "GET"},
		{"admin", "/api/v1/api-platform/debugger/execute", "POST"},
		{"admin", "/api/v1/api-platform/websocket/session", "POST"},
		{"admin", "/api/v1/api-platform/mqtt/session", "POST"},
		{"admin", "/api/v1/baas/summary", "GET"},
		{"admin", "/api/v1/baas/functions", "GET"},
		{"admin", "/api/v1/baas/functions", "POST"},
		{"admin", "/api/v1/baas/functions/:id", "PUT"},
		{"admin", "/api/v1/baas/functions/:id", "DELETE"},
		{"admin", "/api/v1/baas/functions/:id/run", "POST"},
		{"admin", "/api/v1/baas/deploy/profiles", "GET"},
		{"admin", "/api/v1/baas/deploy/export", "GET"},
		{"admin", "/api/v1/baas/collections", "GET"},
		{"admin", "/api/v1/baas/collections", "POST"},
		{"admin", "/api/v1/baas/collections/:id", "PUT"},
		{"admin", "/api/v1/baas/collections/:id", "DELETE"},
		{"admin", "/api/v1/baas/records", "GET"},
		{"admin", "/api/v1/baas/records", "POST"},
		{"admin", "/api/v1/baas/records/:id", "PUT"},
		{"admin", "/api/v1/baas/records/:id", "DELETE"},
		{"admin", "/api/v1/baas/storage/files", "GET"},
		{"admin", "/api/v1/baas/storage/files/upload", "POST"},
		{"admin", "/api/v1/baas/storage/files/:id/download", "GET"},
		{"admin", "/api/v1/baas/storage/files/:id", "DELETE"},
		{"admin", "/api/v1/baas/scheduler/tasks", "GET"},
		{"admin", "/api/v1/baas/scheduler/tasks", "POST"},
		{"admin", "/api/v1/baas/scheduler/tasks/:id", "PUT"},
		{"admin", "/api/v1/baas/scheduler/tasks/:id", "DELETE"},
		{"admin", "/api/v1/baas/scheduler/tasks/:id/run", "POST"},
		{"admin", "/api/v1/data/collection/summary", "GET"},
		{"admin", "/api/v1/data/collection/rules", "GET"},
		{"admin", "/api/v1/data/collection/rules", "POST"},
		{"admin", "/api/v1/data/collection/rules/:id", "PUT"},
		{"admin", "/api/v1/data/collection/rules/:id", "DELETE"},
		{"admin", "/api/v1/data/collection/logs", "GET"},
		{"admin", "/api/v1/data/timeseries/overview", "GET"},
		{"admin", "/api/v1/data/query", "GET"},
		{"admin", "/api/v1/data/analytics", "GET"},
		{"admin", "/api/v1/data/visualization", "GET"},
		{"admin", "/api/v1/data/export", "GET"},
		{"admin", "/api/v1/projects", "GET"},
		{"admin", "/api/v1/projects", "POST"},
		{"admin", "/api/v1/projects/import", "POST"},
		{"admin", "/api/v1/projects/:id", "PUT"},
		{"admin", "/api/v1/projects/:id", "DELETE"},
		{"admin", "/api/v1/projects/:id/export", "GET"},
		{"admin", "/api/v1/templates", "GET"},
		{"admin", "/api/v1/templates/:code", "GET"},
		{"admin", "/api/v1/templates/:code/import", "POST"},
		{"admin", "/api/v1/templates/scaffold/options", "GET"},
		{"admin", "/api/v1/templates/scaffold/generate", "POST"},
		{"admin", "/api/v1/projects/:id/versions", "GET"},
		{"admin", "/api/v1/projects/:id/versions", "POST"},
		{"admin", "/api/v1/projects/:id/versions/compare", "GET"},
		{"admin", "/api/v1/projects/:id/versions/:versionId/rollback", "POST"},
		{"admin", "/api/v1/packages", "GET"},
		{"admin", "/api/v1/packages", "POST"},
		{"admin", "/api/v1/packages/:code/download", "GET"},
		{"admin", "/api/v1/releases", "GET"},
		{"admin", "/api/v1/releases", "POST"},
		{"admin", "/api/v1/apps/projects/:id/quick-publish", "POST"},
		{"admin", "/api/v1/device-access/policies", "GET"},
		{"admin", "/api/v1/device-access/policies", "POST"},
		{"admin", "/api/v1/device-access/policies/:id", "PUT"},
		{"admin", "/api/v1/device-access/policies/:id", "DELETE"},
		{"admin", "/api/v1/audit/logs", "GET"},
		{"admin", "/api/v1/ws/device-status", "GET"},
		{"developer", "/api/v1/devices", "GET"},
		{"developer", "/api/v1/devices/:id", "GET"},
		{"developer", "/api/v1/devices/:id/control", "POST"},
		{"developer", "/api/v1/device-gateway/overview", "GET"},
		{"developer", "/api/v1/device-models", "GET"},
		{"developer", "/api/v1/api-platform/overview", "GET"},
		{"developer", "/api/v1/api-platform/rest", "GET"},
		{"developer", "/api/v1/api-platform/websocket", "GET"},
		{"developer", "/api/v1/api-platform/mqtt", "GET"},
		{"developer", "/api/v1/api-platform/docs", "GET"},
		{"developer", "/api/v1/api-platform/debugger/execute", "POST"},
		{"developer", "/api/v1/api-platform/websocket/session", "POST"},
		{"developer", "/api/v1/api-platform/mqtt/session", "POST"},
		{"developer", "/api/v1/baas/summary", "GET"},
		{"developer", "/api/v1/baas/functions", "GET"},
		{"developer", "/api/v1/baas/functions", "POST"},
		{"developer", "/api/v1/baas/functions/:id", "PUT"},
		{"developer", "/api/v1/baas/functions/:id", "DELETE"},
		{"developer", "/api/v1/baas/functions/:id/run", "POST"},
		{"developer", "/api/v1/baas/deploy/profiles", "GET"},
		{"developer", "/api/v1/baas/deploy/export", "GET"},
		{"developer", "/api/v1/baas/collections", "GET"},
		{"developer", "/api/v1/baas/records", "GET"},
		{"developer", "/api/v1/baas/storage/files", "GET"},
		{"developer", "/api/v1/baas/storage/files/upload", "POST"},
		{"developer", "/api/v1/baas/storage/files/:id/download", "GET"},
		{"developer", "/api/v1/baas/storage/files/:id", "DELETE"},
		{"developer", "/api/v1/baas/scheduler/tasks", "GET"},
		{"developer", "/api/v1/baas/scheduler/tasks", "POST"},
		{"developer", "/api/v1/baas/scheduler/tasks/:id", "PUT"},
		{"developer", "/api/v1/baas/scheduler/tasks/:id", "DELETE"},
		{"developer", "/api/v1/baas/scheduler/tasks/:id/run", "POST"},
		{"developer", "/api/v1/data/collection/summary", "GET"},
		{"developer", "/api/v1/data/collection/rules", "GET"},
		{"developer", "/api/v1/data/collection/logs", "GET"},
		{"developer", "/api/v1/data/timeseries/overview", "GET"},
		{"developer", "/api/v1/data/query", "GET"},
		{"developer", "/api/v1/data/analytics", "GET"},
		{"developer", "/api/v1/data/visualization", "GET"},
		{"developer", "/api/v1/data/export", "GET"},
		{"developer", "/api/v1/roles", "GET"},
		{"developer", "/api/v1/tenants", "GET"},
		{"developer", "/api/v1/projects", "GET"},
		{"developer", "/api/v1/projects/:id/export", "GET"},
		{"developer", "/api/v1/templates", "GET"},
		{"developer", "/api/v1/templates/:code", "GET"},
		{"developer", "/api/v1/templates/:code/import", "POST"},
		{"developer", "/api/v1/templates/scaffold/options", "GET"},
		{"developer", "/api/v1/templates/scaffold/generate", "POST"},
		{"developer", "/api/v1/projects/:id/versions", "GET"},
		{"developer", "/api/v1/projects/:id/versions/compare", "GET"},
		{"developer", "/api/v1/packages", "GET"},
		{"developer", "/api/v1/packages", "POST"},
		{"developer", "/api/v1/packages/:code/download", "GET"},
		{"developer", "/api/v1/releases", "GET"},
		{"developer", "/api/v1/releases", "POST"},
		{"developer", "/api/v1/apps/projects/:id/quick-publish", "POST"},
		{"developer", "/api/v1/device-access/policies", "GET"},
		{"developer", "/api/v1/ws/device-status", "GET"},
	}

	for _, policy := range policies {
		// 避免重复写入相同策略，保持策略表整洁。
		hasPolicy, err := enforcer.HasPolicy(toInterfaces(policy)...)
		if err != nil {
			return fmt.Errorf("检查权限策略失败: %w", err)
		}

		if hasPolicy {
			continue
		}

		if _, err := enforcer.AddPolicy(toInterfaces(policy)...); err != nil {
			return fmt.Errorf("写入权限策略失败: %w", err)
		}
	}

	groupingPolicies := [][]string{
		{"admin", "admin"},
		{"developer", "developer"},
	}

	for _, policy := range groupingPolicies {
		hasPolicy, err := enforcer.HasGroupingPolicy(toInterfaces(policy)...)
		if err != nil {
			return fmt.Errorf("检查角色继承策略失败: %w", err)
		}

		if hasPolicy {
			continue
		}

		if _, err := enforcer.AddGroupingPolicy(toInterfaces(policy)...); err != nil {
			return fmt.Errorf("写入角色继承策略失败: %w", err)
		}
	}

	if err := enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("保存权限策略失败: %w", err)
	}

	return nil
}

// defaultAdminPermissionCodes 负责生成管理员角色的默认权限编码集合。
func defaultAdminPermissionCodes() []string {
	return []string{
		"tenant.manage",
		"role.manage",
		"user.manage",
		"device.manage",
		"baas.manage",
		"device.access.manage",
		"project.manage",
		"release.manage",
		"baas.manage",
		"developer.resource.view",
		"audit.view",
	}
}

// defaultDeveloperPermissionCodes 负责生成开发者角色的默认权限编码集合。
func defaultDeveloperPermissionCodes() []string {
	return []string{
		"project.manage",
		"release.manage",
		"developer.resource.view",
		"device.view",
		"device.access.view",
		"tenant.view",
	}
}

// seedDeviceAccessPolicies 负责初始化设备访问权限控制页的演示矩阵数据。
func seedDeviceAccessPolicies(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.DeviceAccessPolicy{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查设备访问策略数量失败: %w", err)
	}
	if count > 0 {
		return nil
	}

	var developerUser model.User
	if err := db.Where("username = ?", "developer-demo").First(&developerUser).Error; err != nil {
		return fmt.Errorf("查询开发演示账号失败: %w", err)
	}

	var project model.AppProject
	if err := db.Where("project_code = ?", "lighting-control-demo").First(&project).Error; err != nil {
		return fmt.Errorf("查询默认应用项目失败: %w", err)
	}

	var roomADevices []model.Device
	if err := db.Where("tenant_code = ?", "sample-room-a").Order("id asc").Find(&roomADevices).Error; err != nil {
		return fmt.Errorf("查询样板间A设备失败: %w", err)
	}

	if len(roomADevices) == 0 {
		return nil
	}

	deviceIDs := make([]string, 0, len(roomADevices))
	deviceNames := make([]string, 0, len(roomADevices))
	for _, device := range roomADevices {
		deviceIDs = append(deviceIDs, fmt.Sprintf("%d", device.ID))
		deviceNames = append(deviceNames, device.Name)
	}

	policies := []model.DeviceAccessPolicy{
		{
			TenantCode:  "sample-room-a",
			TenantName:  "样板间A工作空间",
			TargetType:  "user",
			TargetID:    developerUser.ID,
			TargetCode:  developerUser.Username,
			TargetName:  developerUser.DisplayName,
			AccessLevel: "control",
			DeviceIDs:   strings.Join(deviceIDs, ","),
			DeviceNames: strings.Join(deviceNames, ","),
			Description: "开发演示账号可在样板间A工作空间控制照明和门锁设备。",
			CreatedBy:   "系统管理员",
		},
		{
			TenantCode:  "sample-room-a",
			TenantName:  "样板间A工作空间",
			TargetType:  "project",
			TargetID:    project.ID,
			TargetCode:  project.ProjectCode,
			TargetName:  project.Name,
			AccessLevel: "view",
			DeviceIDs:   strings.Join(deviceIDs, ","),
			DeviceNames: strings.Join(deviceNames, ","),
			Description: "全屋照明中控应用可读取样板间A工作空间设备状态。",
			CreatedBy:   "系统管理员",
		},
	}

	if err := db.Create(&policies).Error; err != nil {
		return fmt.Errorf("写入默认设备访问策略失败: %w", err)
	}

	return nil
}

// NormalizeRoleCode 负责清洗角色编码，避免大小写和空格导致权限判断不一致。
func NormalizeRoleCode(roleCode string) string {
	return strings.ToLower(strings.TrimSpace(roleCode))
}

// toInterfaces 负责把字符串切片转换为 Casbin 需要的可变参数类型。
func toInterfaces(values []string) []interface{} {
	result := make([]interface{}, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}

	return result
}

// buildProjectVersionSnapshot 负责把默认项目整理为初始化版本快照。
func buildProjectVersionSnapshot(project model.AppProject) (string, error) {
	type bootstrapProjectVersionSnapshot struct {
		Name            string `json:"name"`
		ProjectCode     string `json:"project_code"`
		TargetType      string `json:"target_type"`
		Status          string `json:"status"`
		TemplateName    string `json:"template_name"`
		ModuleCount     int    `json:"module_count"`
		ComponentCount  int    `json:"component_count"`
		OwnerName       string `json:"owner_name"`
		Description     string `json:"description"`
		EntryPath       string `json:"entry_path"`
		Domain          string `json:"domain"`
		LatestVersion   string `json:"latest_version"`
		LastPublishedAt string `json:"last_published_at,omitempty"`
	}

	snapshot := bootstrapProjectVersionSnapshot{
		Name:           project.Name,
		ProjectCode:    project.ProjectCode,
		TargetType:     project.TargetType,
		Status:         project.Status,
		TemplateName:   project.TemplateName,
		ModuleCount:    project.ModuleCount,
		ComponentCount: project.ComponentCount,
		OwnerName:      project.OwnerName,
		Description:    project.Description,
		EntryPath:      project.EntryPath,
		Domain:         project.Domain,
		LatestVersion:  project.LatestVersion,
	}

	if project.LastPublishedAt != nil {
		snapshot.LastPublishedAt = project.LastPublishedAt.Format("2006-01-02T15:04:05Z07:00")
	}

	content, err := json.Marshal(snapshot)
	if err != nil {
		return "", fmt.Errorf("序列化默认应用版本快照失败: %w", err)
	}

	return string(content), nil
}
