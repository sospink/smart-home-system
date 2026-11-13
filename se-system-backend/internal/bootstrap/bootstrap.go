package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/config"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const defaultTenantCode = "sample-room-a"
const defaultDataBootstrapKey = "default-data-v1"

// DefaultRoleDefinition 描述每个工作空间必须具备的基础角色与权限集合。
type DefaultRoleDefinition struct {
	Code            string
	Name            string
	Description     string
	PermissionCodes []string
}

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
	shouldSeedDefaultData, err := prepareDefaultDataBootstrap(db)
	if err != nil {
		return nil, err
	}

	enforcer, err := newEnforcer(db, cfg.Casbin.ModelPath)
	if err != nil {
		return nil, err
	}

	if shouldSeedDefaultData {
		// 默认样例只在首次安装时写入，后续启动不得覆盖或复活用户已修改、删除的数据。
		if err := seedDefaultData(db, cfg); err != nil {
			return nil, err
		}
	}

	if err := cleanupLegacyBaaSSampleData(db, minioClient); err != nil {
		return nil, err
	}

	if err := reconcileBaaSCollectionRecordCounts(db); err != nil {
		return nil, err
	}

	if err := cleanupLegacyAppDeliverySamples(db); err != nil {
		return nil, err
	}
	if err := reconcileAppPackagePreviewURLs(db); err != nil {
		return nil, err
	}

	if err := reconcileDeviceModelBoundCounts(db); err != nil {
		return nil, err
	}
	if err := reconcileSmartSceneExecutionStatus(db); err != nil {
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
	hadDeviceIntegrationEventTenantScope := db.Migrator().HasColumn(&model.DeviceIntegrationEvent{}, "TenantCode")
	hadAuditLogTenantScope := db.Migrator().HasColumn(&model.AuditLog{}, "TenantCode")
	hadDeviceSourceKind := db.Migrator().HasColumn(&model.Device{}, "SourceKind")
	if err := db.AutoMigrate(
		&model.Role{},
		&model.User{},
		&model.BootstrapState{},
		&model.GoviewProject{},
		&model.GoviewProjectData{},
		&model.GoviewFile{},
		&model.Device{},
		&model.DeviceGateway{},
		&model.DeviceIntegrationEvent{},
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
		&model.AmisSSOTicket{},
		&model.AppProjectVersion{},
		&model.AppPackage{},
		&model.AppRelease{},
		&model.DeviceAccessPolicy{},
		&model.SmartScene{},
		&model.SmartSceneExecution{},
		&model.AuditLog{},
	); err != nil {
		return fmt.Errorf("执行表结构迁移失败: %w", err)
	}

	if err := migrateRoleTenantScope(db); err != nil {
		return err
	}
	if err := migrateAppProjectTenantScope(db); err != nil {
		return err
	}
	if err := migrateLegacyDefaultRolePermissions(db); err != nil {
		return err
	}

	if err := migrateDeviceGatewayTenantScope(db); err != nil {
		return err
	}
	if err := migrateDeviceIntegrationEventTenantScope(db, !hadDeviceIntegrationEventTenantScope); err != nil {
		return err
	}
	if err := migrateAuditLogTenantScope(db, !hadAuditLogTenantScope); err != nil {
		return err
	}

	if err := migrateDeviceModelTenantScope(db); err != nil {
		return err
	}
	if err := migrateDeviceSourceKind(db, !hadDeviceSourceKind); err != nil {
		return err
	}
	if err := migrateHomeAssistantDeviceSemantics(db); err != nil {
		return err
	}
	if err := migrateHomeAssistantTelemetrySemantics(db); err != nil {
		return err
	}
	if err := migrateSmartSceneDefinitionStatus(db); err != nil {
		return err
	}

	if err := migrateBaaSFunctionTenantScope(db); err != nil {
		return err
	}

	if err := migrateBaaSTenantScope(db); err != nil {
		return err
	}

	if err := migrateAppManagementTenantScope(db); err != nil {
		return err
	}

	return nil
}

// migrateDeviceSourceKind 负责在首次新增来源性质字段时兼容历史设备与时序数据。
func migrateDeviceSourceKind(db *gorm.DB, columnAdded bool) error {
	if !columnAdded {
		// 仅首次新增列时按历史来源回填，避免后续启动覆盖真实 MQTT、Zigbee 等现场设备。
		return nil
	}

	if err := db.Model(&model.Device{}).
		Where("source_type = ?", "home-assistant").
		Update("source_kind", model.DeviceSourceKindReal).Error; err != nil {
		return fmt.Errorf("标记历史 Home Assistant 真实接入设备失败: %w", err)
	}
	if err := db.Model(&model.Device{}).
		Where("source_kind IS NULL OR source_kind = ?", "").
		Update("source_kind", model.DeviceSourceKindSample).Error; err != nil {
		return fmt.Errorf("标记历史平台样例设备失败: %w", err)
	}

	// 历史时序点同步继承设备来源性质，保证数据服务与设备列表使用同一事实来源。
	if err := db.Model(&model.TelemetryPoint{}).
		Where("device_id IN (?)", db.Model(&model.Device{}).
			Select("id").
			Where("source_kind = ?", model.DeviceSourceKindReal)).
		Update("is_sample", false).Error; err != nil {
		return fmt.Errorf("修正历史真实设备时序来源失败: %w", err)
	}
	if err := db.Model(&model.TelemetryPoint{}).
		Where("device_id IN (?)", db.Model(&model.Device{}).
			Select("id").
			Where("source_kind = ?", model.DeviceSourceKindSample)).
		Update("is_sample", true).Error; err != nil {
		return fmt.Errorf("修正历史平台样例时序来源失败: %w", err)
	}

	return nil
}

// migrateAppProjectTenantScope 负责把应用项目编码迁移为“租户 + 项目编码”联合唯一。
func migrateAppProjectTenantScope(db *gorm.DB) error {
	if db.Migrator().HasIndex(&model.AppProject{}, "project_code") {
		if err := db.Migrator().DropIndex(&model.AppProject{}, "project_code"); err != nil {
			return fmt.Errorf("删除应用项目旧唯一索引失败: %w", err)
		}
	}
	if db.Migrator().HasIndex(&model.AppProject{}, "idx_app_projects_project_code") {
		if err := db.Migrator().DropIndex(&model.AppProject{}, "idx_app_projects_project_code"); err != nil {
			return fmt.Errorf("删除应用项目旧索引 idx_app_projects_project_code 失败: %w", err)
		}
	}

	if db.Migrator().HasIndex(&model.AppProject{}, "uk_app_project_tenant_code") {
		return nil
	}
	if err := db.Migrator().CreateIndex(&model.AppProject{}, "uk_app_project_tenant_code"); err != nil {
		return fmt.Errorf("创建应用项目租户联合唯一索引失败: %w", err)
	}

	return nil
}

// migrateAuditLogTenantScope 负责为历史审计记录补齐默认工作空间，后续新记录由会话实时写入。
func migrateAuditLogTenantScope(db *gorm.DB, columnAdded bool) error {
	if !columnAdded {
		return nil
	}
	if err := db.Model(&model.AuditLog{}).
		Where("tenant_code IS NULL OR tenant_code = ?", "").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("补齐历史审计日志工作空间失败: %w", err)
	}
	return nil
}

// migrateLegacyDefaultRolePermissions 负责升级未被用户修改过的旧管理员默认权限集合。
func migrateLegacyDefaultRolePermissions(db *gorm.DB) error {
	const legacyAdminPermissions = "tenant.manage,role.manage,user.manage,device.manage,baas.manage,device.access.manage,project.manage,release.manage,baas.manage,developer.resource.view,audit.view"
	definitions := DefaultRoleDefinitions()
	if len(definitions) == 0 || definitions[0].Code != "admin" {
		return fmt.Errorf("管理员默认角色定义缺失")
	}

	if err := db.Model(&model.Role{}).
		Where("code = ? AND permission_codes = ?", "admin", legacyAdminPermissions).
		Update("permission_codes", strings.Join(definitions[0].PermissionCodes, ",")).Error; err != nil {
		return fmt.Errorf("升级管理员默认权限集合失败: %w", err)
	}

	return nil
}

// prepareDefaultDataBootstrap 判断当前数据库是否需要首次安装默认数据，并兼容没有状态标记的历史库。
func prepareDefaultDataBootstrap(db *gorm.DB) (bool, error) {
	var state model.BootstrapState
	err := db.Where("state_key = ?", defaultDataBootstrapKey).First(&state).Error
	if err == nil {
		return false, nil
	}
	if err != gorm.ErrRecordNotFound {
		return false, fmt.Errorf("查询默认数据初始化状态失败: %w", err)
	}

	var tenantCount int64
	if err := db.Model(&model.Tenant{}).Count(&tenantCount).Error; err != nil {
		return false, fmt.Errorf("检查历史工作空间数据失败: %w", err)
	}
	if tenantCount == 0 {
		return true, nil
	}

	// 历史库在引入状态表之前已经完成过初始化，直接补标记，避免用户删除的样例再次出现。
	state = model.BootstrapState{StateKey: defaultDataBootstrapKey, StateValue: "completed"}
	if err := db.Create(&state).Error; err != nil {
		return false, fmt.Errorf("迁移默认数据初始化状态失败: %w", err)
	}

	return false, nil
}

// seedDefaultData 负责在全新数据库中事务性写入一次默认数据，并在全部成功后记录完成状态。
func seedDefaultData(db *gorm.DB, cfg config.Config) error {
	return db.Transaction(func(tx *gorm.DB) error {
		seedSteps := []func(*gorm.DB) error{
			seedTenants,
			seedRoles,
			func(currentDB *gorm.DB) error { return seedAdminUser(currentDB, cfg.Bootstrap) },
			seedDemoUsers,
			seedDevices,
			seedSmartScenes,
			seedDeviceGateway,
			seedDeviceModels,
			func(currentDB *gorm.DB) error { return seedBaaSCollections(currentDB, cfg.BaaS.DatabaseCapacityGB) },
			seedBaaSScheduledTasks,
			seedBaaSCloudFunctions,
			seedDataCollectionRules,
			seedTelemetryPoints,
			seedProjects,
			seedProjectVersions,
			seedDeviceAccessPolicies,
		}
		for _, seedStep := range seedSteps {
			if err := seedStep(tx); err != nil {
				return err
			}
		}

		state := model.BootstrapState{StateKey: defaultDataBootstrapKey, StateValue: "completed"}
		if err := tx.Create(&state).Error; err != nil {
			return fmt.Errorf("记录默认数据初始化状态失败: %w", err)
		}

		return nil
	})
}

// migrateHomeAssistantDeviceSemantics 负责修正历史 HA 传感实体的分类和模型绑定。
func migrateHomeAssistantDeviceSemantics(db *gorm.DB) error {
	// 早期发现逻辑把未知域统一归为安防模型，需按实体域恢复真实语义。
	if err := db.Model(&model.Device{}).
		Where("source_type = ? AND (external_device_id LIKE ? OR external_device_id LIKE ?)", "home-assistant", "sensor.%", "binary_sensor.%").
		Where("category = ? AND model_code = ?", "security", "model-security-basic").
		Updates(map[string]any{
			"category":   "sensor",
			"model_code": "model-sensor-basic",
		}).Error; err != nil {
		return fmt.Errorf("修正 Home Assistant 传感实体分类失败: %w", err)
	}
	if err := db.Model(&model.DeviceGateway{}).
		Where("driver_type = ? AND protocol_summary = ?", "home-assistant", "Home Assistant / MQTT / Zigbee / WiFi / BLE蓝牙协议").
		Update("protocol_summary", "Home Assistant REST API").Error; err != nil {
		return fmt.Errorf("修正 Home Assistant 网关接入摘要失败: %w", err)
	}

	return nil
}

// migrateHomeAssistantTelemetrySemantics 负责将历史 HA 开关状态从功率指标中分离。
func migrateHomeAssistantTelemetrySemantics(db *gorm.DB) error {
	// 仅修正适配器旧版本生成的“开关状态 + 空单位”记录，真实 W 功率和用户数据保持不变。
	query := db.Model(&model.TelemetryPoint{}).
		Where("source_type = ? AND metric_type = ? AND string_value = ?", "home-assistant", "power", "开关状态").
		Where("unit IS NULL OR unit = ?", "")
	if err := query.Updates(map[string]any{
		"metric_type": "switch_state",
		"string_value": gorm.Expr(
			"CASE WHEN numeric_value >= ? THEN ? ELSE ? END",
			0.5,
			"on",
			"off",
		),
	}).Error; err != nil {
		return fmt.Errorf("修正 Home Assistant 开关遥测指标失败: %w", err)
	}
	return nil
}

// migrateSmartSceneDefinitionStatus 负责停用历史上缺少设备动作的空场景。
func migrateSmartSceneDefinitionStatus(db *gorm.DB) error {
	var scenes []model.SmartScene
	if err := db.Where("status = ?", "enabled").Find(&scenes).Error; err != nil {
		return fmt.Errorf("查询待修正智慧家居场景失败: %w", err)
	}

	for index := range scenes {
		if len(scenes[index].Actions) > 0 {
			continue
		}
		if err := db.Model(&scenes[index]).Update("status", "disabled").Error; err != nil {
			return fmt.Errorf("停用缺少设备动作的智慧家居场景失败: %w", err)
		}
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

// migrateDeviceIntegrationEventTenantScope 负责为历史设备接入事件回填工作空间，避免同编码网关跨租户串读。
func migrateDeviceIntegrationEventTenantScope(db *gorm.DB, backfillAll bool) error {
	var events []model.DeviceIntegrationEvent
	query := db.Model(&model.DeviceIntegrationEvent{})
	if !backfillAll {
		query = query.Where("tenant_code = '' OR tenant_code IS NULL")
	}
	if err := query.Find(&events).Error; err != nil {
		return fmt.Errorf("查询待迁移设备接入事件失败: %w", err)
	}

	for index := range events {
		tenantCode := ""
		if events[index].DeviceID != nil {
			var device model.Device
			if err := db.Select("tenant_code").First(&device, *events[index].DeviceID).Error; err == nil {
				tenantCode = device.TenantCode
			} else if err != gorm.ErrRecordNotFound {
				return fmt.Errorf("查询设备接入事件所属设备失败: %w", err)
			}
		}
		if tenantCode == "" {
			var gateway model.DeviceGateway
			if err := db.Where("gateway_code = ?", events[index].GatewayCode).Order("id asc").First(&gateway).Error; err == nil {
				tenantCode = gateway.TenantCode
			} else if err != gorm.ErrRecordNotFound {
				return fmt.Errorf("查询设备接入事件所属网关失败: %w", err)
			}
		}
		if tenantCode == "" {
			tenantCode = defaultTenantCode
		}

		if err := db.Model(&events[index]).Update("tenant_code", tenantCode).Error; err != nil {
			return fmt.Errorf("回填设备接入事件工作空间失败: %w", err)
		}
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

// migrateBaaSTenantScope 负责把 BaaS 数据库、对象存储与定时任务补齐工作空间隔离。
func migrateBaaSTenantScope(db *gorm.DB) error {
	if err := db.Model(&model.BaaSCollection{}).
		Where("tenant_code = '' OR tenant_code IS NULL").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("迁移云端数据库集合工作空间失败: %w", err)
	}
	if err := db.Model(&model.BaaSRecord{}).
		Where("tenant_code = '' OR tenant_code IS NULL").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("迁移云端数据库记录工作空间失败: %w", err)
	}
	if err := db.Model(&model.BaaSObjectFile{}).
		Where("tenant_code = '' OR tenant_code IS NULL").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("迁移对象存储文件工作空间失败: %w", err)
	}
	if err := db.Model(&model.BaaSScheduledTask{}).
		Where("tenant_code = '' OR tenant_code IS NULL").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("迁移定时任务工作空间失败: %w", err)
	}

	if db.Migrator().HasIndex(&model.BaaSCollection{}, "collection_code") {
		if err := db.Migrator().DropIndex(&model.BaaSCollection{}, "collection_code"); err != nil {
			return fmt.Errorf("删除云端数据库集合旧唯一索引失败: %w", err)
		}
	}
	if db.Migrator().HasIndex(&model.BaaSCollection{}, "idx_baa_s_collections_collection_code") {
		if err := db.Migrator().DropIndex(&model.BaaSCollection{}, "idx_baa_s_collections_collection_code"); err != nil {
			return fmt.Errorf("删除云端数据库集合旧索引 idx_baa_s_collections_collection_code 失败: %w", err)
		}
	}
	if !db.Migrator().HasIndex(&model.BaaSCollection{}, "uk_baas_collection_tenant_code") {
		if err := db.Migrator().CreateIndex(&model.BaaSCollection{}, "uk_baas_collection_tenant_code"); err != nil {
			return fmt.Errorf("创建云端数据库集合租户联合唯一索引失败: %w", err)
		}
	}

	if db.Migrator().HasIndex(&model.BaaSScheduledTask{}, "task_code") {
		if err := db.Migrator().DropIndex(&model.BaaSScheduledTask{}, "task_code"); err != nil {
			return fmt.Errorf("删除定时任务旧唯一索引失败: %w", err)
		}
	}
	if db.Migrator().HasIndex(&model.BaaSScheduledTask{}, "idx_baa_s_scheduled_tasks_task_code") {
		if err := db.Migrator().DropIndex(&model.BaaSScheduledTask{}, "idx_baa_s_scheduled_tasks_task_code"); err != nil {
			return fmt.Errorf("删除定时任务旧索引 idx_baa_s_scheduled_tasks_task_code 失败: %w", err)
		}
	}
	if !db.Migrator().HasIndex(&model.BaaSScheduledTask{}, "uk_baas_task_tenant_code") {
		if err := db.Migrator().CreateIndex(&model.BaaSScheduledTask{}, "uk_baas_task_tenant_code"); err != nil {
			return fmt.Errorf("创建定时任务租户联合唯一索引失败: %w", err)
		}
	}

	return nil
}

// migrateAppManagementTenantScope 负责给应用版本、打包、发布历史补齐工作空间字段。
func migrateAppManagementTenantScope(db *gorm.DB) error {
	if err := db.Model(&model.AppProjectVersion{}).
		Where("tenant_code = '' OR tenant_code IS NULL").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("迁移应用版本工作空间失败: %w", err)
	}
	if err := db.Model(&model.AppPackage{}).
		Where("tenant_code = '' OR tenant_code IS NULL").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("迁移应用打包工作空间失败: %w", err)
	}
	if err := db.Model(&model.AppRelease{}).
		Where("tenant_code = '' OR tenant_code IS NULL").
		Update("tenant_code", defaultTenantCode).Error; err != nil {
		return fmt.Errorf("迁移应用发布工作空间失败: %w", err)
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

	roleDefinitions := DefaultRoleDefinitions()

	for _, tenant := range tenants {
		for _, definition := range roleDefinitions {
			current := model.Role{
				TenantCode:      tenant.TenantCode,
				Code:            definition.Code,
				Name:            definition.Name,
				Description:     definition.Description,
				PermissionCodes: strings.Join(definition.PermissionCodes, ","),
			}
			// 基础角色只在首次初始化时创建，后续启动不得覆盖管理员已配置的权限集合。
			if err := db.
				Where("tenant_code = ? AND code = ?", current.TenantCode, current.Code).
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
		// 默认工作空间只在首次初始化时创建，保留用户后续维护的名称、状态和统计信息。
		if err := db.
			Where("tenant_code = ?", current.TenantCode).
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

	// 默认管理员只在首次初始化时创建；密码重置、停用和工作空间调整不能被服务重启撤销。
	if err := db.
		Where("username = ?", adminUser.Username).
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

		// 示例账号只在首次初始化时创建，后续密码重置与启停状态均以用户操作为准。
		if err := db.
			Where("username = ?", current.Username).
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
			Name:             "客厅主灯",
			ProductKey:       "light-living-room-001",
			Category:         "light",
			ModelCode:        "model-light-basic",
			TenantCode:       "sample-room-a",
			GroupName:        "客厅",
			Tags:             "照明,主灯",
			Status:           "online",
			AlarmInfo:        "无告警",
			GatewayCode:      "gateway-room-a-main",
			ProtocolType:     "zigbee",
			SourceType:       "zigbee_bridge",
			SourceKind:       model.DeviceSourceKindSample,
			ExternalDeviceID: "gateway-room-a-main-zigbee-node-seed-01",
			Description:      "客厅主照明设备",
		},
		{
			Name:             "卧室空调",
			ProductKey:       "ac-bedroom-001",
			Category:         "air_conditioner",
			ModelCode:        "model-ac-smart",
			TenantCode:       "sample-room-b",
			GroupName:        "卧室",
			Tags:             "空调,温控",
			Status:           "offline",
			AlarmInfo:        "离线告警：设备超过 10 分钟未上报",
			GatewayCode:      "gateway-room-b-main",
			ProtocolType:     "wifi",
			SourceType:       "wifi_hub",
			SourceKind:       model.DeviceSourceKindSample,
			ExternalDeviceID: "gateway-room-b-main-wifi-node-seed-01",
			Description:      "卧室环境调节设备",
		},
		{
			Name:             "玄关门锁",
			ProductKey:       "lock-entry-001",
			Category:         "door_lock",
			ModelCode:        "model-security-basic",
			TenantCode:       "sample-room-a",
			GroupName:        "玄关",
			Tags:             "门锁,安防",
			Status:           "online",
			AlarmInfo:        "低电量预警：门锁电量 18%",
			GatewayCode:      "gateway-room-a-main",
			ProtocolType:     "ble",
			SourceType:       "ble_nearby",
			SourceKind:       model.DeviceSourceKindSample,
			ExternalDeviceID: "gateway-room-a-main-ble-node-seed-01",
			Description:      "玄关门锁与来访场景联动设备",
		},
		{
			Name:             "书房环境传感器",
			ProductKey:       "sensor-study-001",
			Category:         "sensor",
			ModelCode:        "model-security-basic",
			TenantCode:       "sample-room-b",
			GroupName:        "书房",
			Tags:             "传感器,环境",
			Status:           "online",
			AlarmInfo:        "无告警",
			GatewayCode:      "gateway-room-b-main",
			ProtocolType:     "mqtt",
			SourceType:       "mqtt_core",
			SourceKind:       model.DeviceSourceKindSample,
			ExternalDeviceID: "gateway-room-b-main-mqtt-node-seed-01",
			Description:      "书房温湿度与空气质量传感器",
		},
	}

	for _, device := range devices {
		current := device
		// 平台样例设备只在首次初始化时创建，保留页面编辑和样例控制形成的最新状态。
		if err := db.
			Where("product_key = ?", current.ProductKey).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入默认设备失败: %w", err)
		}
	}

	return nil
}

// seedSmartScenes 负责初始化第17条 RESTful API 场景管理闭环所需的默认场景。
func seedSmartScenes(db *gorm.DB) error {
	scenes := []model.SmartScene{
		{
			TenantCode:     defaultTenantCode,
			Name:           "回家模式",
			SceneCode:      "home-arrival",
			Status:         "disabled",
			TriggerType:    "manual",
			TriggerSummary: "用户在移动端或 API 调试台手动触发。",
			ActionSummary:  "打开玄关灯、客厅主灯并将空调切换到舒适模式。",
			DeviceScope:    "",
			CreatedBy:      "系统管理员",
		},
		{
			TenantCode:     defaultTenantCode,
			Name:           "离家安防",
			SceneCode:      "away-security",
			Status:         "disabled",
			TriggerType:    "device-event",
			TriggerSummary: "门锁上锁后触发安防场景。",
			ActionSummary:  "关闭照明、启用门锁安防提醒并记录离家事件。",
			DeviceScope:    "",
			CreatedBy:      "系统管理员",
		},
	}

	for _, scene := range scenes {
		current := scene
		// 默认场景只在首次初始化时创建，后续不得覆盖用户配置的触发条件、动作和启停状态。
		if err := db.Where("tenant_code = ? AND scene_code = ?", current.TenantCode, current.SceneCode).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入智慧家居场景失败: %w", err)
		}
	}

	return nil
}

// reconcileSmartSceneExecutionStatus 负责按真实执行记录校准所有场景的执行次数和最近结果。
func reconcileSmartSceneExecutionStatus(db *gorm.DB) error {
	var scenes []model.SmartScene
	if err := db.Find(&scenes).Error; err != nil {
		return fmt.Errorf("查询待校准智慧家居场景失败: %w", err)
	}

	for _, scene := range scenes {
		// 执行次数和最近结果必须从执行记录回算，不能由初始化数据制造历史成绩。
		var executionCount int64
		if err := db.Model(&model.SmartSceneExecution{}).
			Where("tenant_code = ? AND scene_id = ?", scene.TenantCode, scene.ID).
			Count(&executionCount).Error; err != nil {
			return fmt.Errorf("统计智慧家居场景执行记录失败: %w", err)
		}

		executionFields := map[string]any{
			"execute_count":    executionCount,
			"last_executed_at": nil,
			"last_result":      "尚无执行记录。",
		}
		if executionCount > 0 {
			var latestExecution model.SmartSceneExecution
			if err := db.Where("tenant_code = ? AND scene_id = ?", scene.TenantCode, scene.ID).
				Order("created_at desc, id desc").
				First(&latestExecution).Error; err != nil {
				return fmt.Errorf("查询智慧家居场景最近执行记录失败: %w", err)
			}
			executionFields["last_executed_at"] = latestExecution.CreatedAt
			executionFields["last_result"] = latestExecution.ResultMessage
		}

		nextLastExecutedAt, _ := executionFields["last_executed_at"].(time.Time)
		lastExecutedAtUnchanged := scene.LastExecutedAt == nil && nextLastExecutedAt.IsZero()
		if scene.LastExecutedAt != nil && !nextLastExecutedAt.IsZero() {
			lastExecutedAtUnchanged = scene.LastExecutedAt.Equal(nextLastExecutedAt)
		}
		if int64(scene.ExecuteCount) == executionCount && scene.LastResult == executionFields["last_result"] && lastExecutedAtUnchanged {
			continue
		}
		if err := db.Model(&model.SmartScene{}).
			Where("id = ?", scene.ID).
			Updates(executionFields).Error; err != nil {
			return fmt.Errorf("修正智慧家居场景执行状态失败: %w", err)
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
			ProtocolSummary: "Zigbee / WiFi / BLE蓝牙协议 / MQTT",
			Description:     "统一管理样板间A主流智能家居协议的接入、认证、指令转发与状态同步。",
		},
		{
			TenantCode:      "sample-room-b",
			Name:            "样板间B统一接入网关",
			GatewayCode:     "gateway-room-b-main",
			Host:            "10.10.0.25",
			ProtocolSummary: "WiFi / BLE蓝牙协议 / MQTT",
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
			DriverType:      "mqtt-core",
			DriverVersion:   "v1.0-platform",
			Capabilities:    "discover,control,telemetry",
			Description:     seed.Description,
			LastHeartbeatAt: time.Now(),
		}

		// 平台样例网关只在首次初始化时创建，保留用户保存的接入地址、驱动和启停状态。
		if err := db.
			Where("tenant_code = ? AND gateway_code = ?", gateway.TenantCode, gateway.GatewayCode).
			FirstOrCreate(&gateway).Error; err != nil {
			return fmt.Errorf("写入设备接入网关失败: %w", err)
		}
	}

	return nil
}

// seedDeviceModels 负责初始化设备模型管理页的演示数据。
func seedDeviceModels(db *gorm.DB) error {
	type deviceModelSeed struct {
		Name          string
		ModelCode     string
		Category      string
		PropertyCodes []string
		FunctionCodes []string
		EventCodes    []string
		Description   string
	}

	seeds := []deviceModelSeed{
		{
			Name:          "智能照明模型",
			ModelCode:     "model-light-basic",
			Category:      "light",
			PropertyCodes: []string{"power", "brightness", "color_temperature"},
			FunctionCodes: []string{"turn_on", "turn_off", "scene_switch"},
			EventCodes:    []string{"fault", "energy_report"},
			Description:   "适用于主灯、筒灯、氛围灯等智能照明设备。",
		},
		{
			Name:          "环境调节模型",
			ModelCode:     "model-ac-smart",
			Category:      "air_conditioner",
			PropertyCodes: []string{"temperature", "humidity", "wind_speed"},
			FunctionCodes: []string{"set_mode", "set_target_temperature", "turn_off"},
			EventCodes:    []string{"offline", "maintenance_due"},
			Description:   "适用于空调、新风、地暖等环境调节设备。",
		},
		{
			Name:          "安防监控模型",
			ModelCode:     "model-security-basic",
			Category:      "security",
			PropertyCodes: []string{"online", "battery", "motion_detected"},
			FunctionCodes: []string{"arm", "disarm", "capture_snapshot"},
			EventCodes:    []string{"alarm", "tamper", "low_battery"},
			Description:   "适用于门磁、摄像头、红外传感器等安防设备。",
		},
		{
			Name:          "传感诊断模型",
			ModelCode:     "model-sensor-basic",
			Category:      "sensor",
			PropertyCodes: []string{"state", "value", "unit", "last_updated"},
			FunctionCodes: []string{},
			EventCodes:    []string{"offline", "value_changed"},
			Description:   "适用于环境传感器、网关诊断和 Home Assistant 只读实体。",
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
				TenantCode:    tenantCode,
				Name:          seed.Name,
				ModelCode:     seed.ModelCode,
				Category:      seed.Category,
				PropertyCodes: string(propertyCodes),
				FunctionCodes: string(functionCodes),
				EventCodes:    string(eventCodes),
				Description:   seed.Description,
			}

			// 默认模型定义只在首次初始化时创建，后续保存的属性、功能点和事件不得被重启覆盖。
			if err := db.
				Where("tenant_code = ? AND model_code = ?", current.TenantCode, current.ModelCode).
				FirstOrCreate(&current).Error; err != nil {
				return fmt.Errorf("写入设备模型失败: %w", err)
			}

			var boundDeviceCount int64
			if err := db.Model(&model.Device{}).
				Where("tenant_code = ? AND model_code = ?", current.TenantCode, current.ModelCode).
				Count(&boundDeviceCount).Error; err != nil {
				return fmt.Errorf("统计设备模型绑定设备数失败: %w", err)
			}
			// 绑定数属于设备关系的派生结果，允许按真实设备表回算，禁止继续保留静态演示数字。
			if err := db.Model(&model.DeviceModelDefinition{}).
				Where("id = ?", current.ID).
				Update("bound_device_count", boundDeviceCount).Error; err != nil {
				return fmt.Errorf("校准设备模型绑定设备数失败: %w", err)
			}
		}
	}

	return nil
}

// reconcileDeviceModelBoundCounts 负责按设备表真实关系校准所有模型的绑定设备数。
func reconcileDeviceModelBoundCounts(db *gorm.DB) error {
	var definitions []model.DeviceModelDefinition
	if err := db.Find(&definitions).Error; err != nil {
		return fmt.Errorf("查询待校准设备模型失败: %w", err)
	}

	for _, definition := range definitions {
		var boundDeviceCount int64
		if err := db.Model(&model.Device{}).
			Where("tenant_code = ? AND model_code = ?", definition.TenantCode, definition.ModelCode).
			Count(&boundDeviceCount).Error; err != nil {
			return fmt.Errorf("统计设备模型绑定设备数失败: %w", err)
		}
		if int64(definition.BoundDeviceCount) == boundDeviceCount {
			continue
		}

		// 绑定数只来源于当前工作空间下实际存在的设备关系，不保留初始化阶段的静态演示数字。
		if err := db.Model(&model.DeviceModelDefinition{}).
			Where("id = ?", definition.ID).
			Update("bound_device_count", boundDeviceCount).Error; err != nil {
			return fmt.Errorf("校准设备模型绑定设备数失败: %w", err)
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
			Status:         "draft",
			TemplateName:   "智能照明模板",
			ModuleCount:    6,
			ComponentCount: 18,
			OwnerName:      "系统管理员",
			Description:    "用于样板间灯光控制、回家模式和亮度联动验证。",
			EntryPath:      "/apps/lighting-control-demo",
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
			TenantCode:  project.TenantCode,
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

// cleanupLegacyAppDeliverySamples 负责清理早期把初始化演示动作记录为成功的打包和发布数据。
func cleanupLegacyAppDeliverySamples(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 发布记录引用打包记录，必须先删除固定历史发布编码，避免外键阻止后续清理。
		if err := tx.Where("release_code = ?", "rel-lighting-control-demo-init").Delete(&model.AppRelease{}).Error; err != nil {
			return fmt.Errorf("清理旧初始化发布记录失败: %w", err)
		}

		// 仅匹配旧版本内置的固定编码，用户真实生成的打包记录不会被删除。
		if err := tx.Where("package_code = ?", "pkg-lighting-control-demo-init").Delete(&model.AppPackage{}).Error; err != nil {
			return fmt.Errorf("清理旧初始化打包记录失败: %w", err)
		}

		return nil
	})
}

// reconcileAppPackagePreviewURLs 负责让打包记录只引用真实存在的发布页，未发布包保持空预览地址。
func reconcileAppPackagePreviewURLs(db *gorm.DB) error {
	var packages []model.AppPackage
	if err := db.Find(&packages).Error; err != nil {
		return fmt.Errorf("查询待校准应用打包记录失败: %w", err)
	}

	for index := range packages {
		var release model.AppRelease
		err := db.
			Where("tenant_code = ? AND package_id = ? AND status = ?", packages[index].TenantCode, packages[index].ID, "success").
			Order("created_at desc").
			First(&release).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return fmt.Errorf("查询打包记录关联发布结果失败: %w", err)
		}

		previewURL := ""
		if err == nil {
			previewURL = strings.TrimSpace(release.AccessURL)
		}
		if packages[index].PreviewURL == previewURL && packages[index].QRContent == previewURL {
			continue
		}

		// 只有成功发布后的真实访问地址可以用于包预览和二维码，避免生成不可访问的占位链接。
		if err := db.Model(&packages[index]).Updates(map[string]any{
			"preview_url": previewURL,
			"qr_content":  previewURL,
		}).Error; err != nil {
			return fmt.Errorf("校准应用打包预览地址失败: %w", err)
		}
	}

	return nil
}

// seedBaaSCollections 负责初始化云端数据库集合定义。
func seedBaaSCollections(db *gorm.DB, databaseCapacityGB int) error {
	collections := []model.BaaSCollection{
		{
			TenantCode:     defaultTenantCode,
			Name:           "设备遥测数据",
			CollectionCode: "device-telemetry",
			Description:    "用于展示环境监测、能耗统计和设备状态的结构化数据集合。",
			SchemaJSON:     `[{"field":"device_code","type":"string"},{"field":"temperature","type":"number"},{"field":"humidity","type":"number"},{"field":"reported_at","type":"datetime"}]`,
			StorageQuotaGB: databaseCapacityGB,
			RecordCount:    0,
		},
		{
			TenantCode:     defaultTenantCode,
			Name:           "场景执行记录",
			CollectionCode: "scene-executions",
			Description:    "用于展示场景触发结果、执行耗时和目标设备反馈。",
			SchemaJSON:     `[{"field":"scene_code","type":"string"},{"field":"status","type":"string"},{"field":"duration_ms","type":"number"},{"field":"triggered_at","type":"datetime"}]`,
			StorageQuotaGB: databaseCapacityGB,
			RecordCount:    0,
		},
	}

	for _, collection := range collections {
		current := collection
		// 默认集合只在首次初始化时创建，后续由用户维护的 Schema 和容量配置必须保留。
		if err := db.Where("tenant_code = ? AND collection_code = ?", current.TenantCode, current.CollectionCode).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入云端数据库集合失败: %w", err)
		}
	}

	return nil
}

// cleanupLegacyBaaSSampleData 负责清理旧版会被误认为真实业务结果的初始化记录与对象文件。
func cleanupLegacyBaaSSampleData(db *gorm.DB, minioClient *minio.Client) error {
	legacyRecords := map[string]string{
		"living-room-telemetry": `{"device_code":"env-living-room-01","temperature":24.6,"humidity":48,"reported_at":"2026-04-13T10:00:00+08:00"}`,
		"bedroom-telemetry":     `{"device_code":"env-bedroom-01","temperature":23.2,"humidity":52,"reported_at":"2026-04-13T10:03:00+08:00"}`,
		"scene-night-mode":      `{"scene_code":"night-home","status":"success","duration_ms":1380,"triggered_at":"2026-04-13T09:40:00+08:00"}`,
	}
	for recordKey, payloadJSON := range legacyRecords {
		if err := db.Where("tenant_code = ? AND record_key = ? AND payload_json = ?", defaultTenantCode, recordKey, payloadJSON).
			Delete(&model.BaaSRecord{}).Error; err != nil {
			return fmt.Errorf("清理云端数据库旧初始化记录失败: %w", err)
		}
	}

	legacyFiles := []model.BaaSObjectFile{
		{TenantCode: defaultTenantCode, BucketName: "smart-home-assets", StoredName: "device-manual-seed.txt", StoragePath: defaultTenantCode + "/seed/device-manual-seed.txt"},
		{TenantCode: defaultTenantCode, BucketName: "smart-home-assets", StoredName: "energy-report-seed.json", StoragePath: defaultTenantCode + "/seed/energy-report-seed.json"},
	}
	for _, file := range legacyFiles {
		var current model.BaaSObjectFile
		if err := db.Where("tenant_code = ? AND stored_name = ? AND storage_path = ?", file.TenantCode, file.StoredName, file.StoragePath).
			First(&current).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				continue
			}
			return fmt.Errorf("查询对象存储旧初始化元数据失败: %w", err)
		}
		// 先删除真实对象，再删除元数据，避免清理过程留下不可追踪的孤立文件。
		if minioClient != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			err := minioClient.RemoveObject(ctx, file.BucketName, file.StoragePath, minio.RemoveObjectOptions{})
			cancel()
			if err != nil {
				return fmt.Errorf("清理 MinIO 旧初始化对象失败: %w", err)
			}
		}
		if err := db.Delete(&current).Error; err != nil {
			return fmt.Errorf("清理对象存储旧初始化元数据失败: %w", err)
		}
	}

	return nil
}

// reconcileBaaSCollectionRecordCounts 负责用真实记录重新校准集合统计，避免启动数据覆盖用户操作结果。
func reconcileBaaSCollectionRecordCounts(db *gorm.DB) error {
	var collections []model.BaaSCollection
	if err := db.Find(&collections).Error; err != nil {
		return fmt.Errorf("查询云端数据库集合失败: %w", err)
	}
	for _, collection := range collections {
		var count int64
		if err := db.Model(&model.BaaSRecord{}).
			Where("tenant_code = ? AND collection_id = ?", collection.TenantCode, collection.ID).
			Count(&count).Error; err != nil {
			return fmt.Errorf("统计云端数据库集合真实记录数失败: %w", err)
		}
		if int64(collection.RecordCount) == count {
			continue
		}
		if err := db.Model(&model.BaaSCollection{}).
			Where("id = ?", collection.ID).
			Update("record_count", count).Error; err != nil {
			return fmt.Errorf("校准云端数据库集合记录数失败: %w", err)
		}
	}
	return nil
}

// seedBaaSScheduledTasks 负责初始化分钟级定时任务样例数据。
func seedBaaSScheduledTasks(db *gorm.DB) error {
	tasks := []model.BaaSScheduledTask{
		{
			TenantCode:      defaultTenantCode,
			Name:            "设备定时控制示例",
			TaskCode:        "living-room-light-check",
			TaskType:        "device-control",
			Status:          "paused",
			IntervalMinutes: 5,
			TargetValue:     "light-living-room-001",
			ActionValue:     "turn_on",
			ActionSummary:   "初始化示例，保持暂停；启用前需确认目标设备与动作。",
			CreatedBy:       "系统管理员",
		},
		{
			TenantCode:      defaultTenantCode,
			Name:            "状态数据定时采集示例",
			TaskCode:        "energy-report-collect",
			TaskType:        "data-collect",
			Status:          "paused",
			IntervalMinutes: 10,
			TargetValue:     "device-status-collect",
			ActionValue:     "collect",
			ActionSummary:   "初始化示例，保持暂停；启用前需确认采集规则。",
			CreatedBy:       "系统管理员",
		},
	}

	for _, task := range tasks {
		current := task
		// 初始化任务只在首次启动时创建，后续启动不得覆盖用户启停状态和调度配置。
		if err := db.Where("tenant_code = ? AND task_code = ?", current.TenantCode, current.TaskCode).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入定时任务失败: %w", err)
		}

		// 清除旧版本直接写入的固定成功记录；真实执行结果不会使用这段旧前缀。
		if err := db.Model(&model.BaaSScheduledTask{}).
			Where("tenant_code = ? AND task_code = ?", current.TenantCode, current.TaskCode).
			Where("last_result LIKE ?", "自动调度执行成功%").
			Updates(map[string]any{
				"status":      "paused",
				"last_status": "idle",
				"last_result": "",
				"run_count":   0,
				"last_run_at": nil,
				"next_run_at": nil,
			}).Error; err != nil {
			return fmt.Errorf("清理定时任务旧执行记录失败: %w", err)
		}
	}

	return nil
}

// seedBaaSCloudFunctions 负责初始化云函数管理页的样例函数。
func seedBaaSCloudFunctions(db *gorm.DB) error {
	functions := []model.BaaSCloudFunction{
		{
			TenantCode:     "sample-room-a",
			Name:           "设备状态聚合示例函数",
			FunctionCode:   "device-status-aggregator",
			Runtime:        "nodejs",
			Status:         "active",
			TriggerType:    "http",
			TimeoutSeconds: 15,
			EntryHandler:   "handler",
			Description:    "初始化示例函数，用于验证 Node.js 运行时与设备状态聚合逻辑。",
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
			LastRunStatus: "idle",
			CreatedBy:     "系统管理员",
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
			LastRunStatus: "idle",
			CreatedBy:     "开发负责人",
		},
	}

	for _, function := range functions {
		current := function
		// 示例函数只在首次初始化时创建，用户修改的源码、运行时和启停状态不得被重启覆盖。
		if err := db.Where("tenant_code = ? AND function_code = ?", current.TenantCode, current.FunctionCode).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入云函数样例数据失败: %w", err)
		}

		// 仅匹配旧版本内置输出，避免覆盖用户真实执行后形成的函数日志。
		legacyOutput := map[string]string{
			"device-status-aggregator": `{"project":"样板间A","total":3,"onlineCount":2,"offlineCount":1}`,
			"energy-daily-report":      `{"reportDate":"2026-04-13","meterCount":2,"totalKwh":328.6,"level":"normal"}`,
		}[current.FunctionCode]
		if legacyOutput != "" {
			if err := db.Model(&model.BaaSCloudFunction{}).
				Where("tenant_code = ? AND function_code = ?", current.TenantCode, current.FunctionCode).
				Where("last_run_output = ?", legacyOutput).
				Updates(map[string]any{
					"last_run_status":      "idle",
					"last_run_duration_ms": 0,
					"last_run_log":         "",
					"last_run_output":      "",
					"last_run_at":          nil,
				}).Error; err != nil {
				return fmt.Errorf("清理云函数旧执行记录失败: %w", err)
			}
		}
	}

	return nil
}

// seedDataCollectionRules 负责初始化设备数据采集规则。
func seedDataCollectionRules(db *gorm.DB) error {
	deviceIDByProductKey := make(map[string]string)
	var devices []model.Device
	if err := db.Find(&devices).Error; err != nil {
		return fmt.Errorf("查询采集规则样例设备失败: %w", err)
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
			Status:          "disabled",
			LatestResult:    "等待首次采集",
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
			Status:          "disabled",
			LatestResult:    "等待首次采集",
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
			Status:          "disabled",
			LatestResult:    "等待首次采集",
			CreatedBy:       "系统管理员",
		},
	}

	for _, rule := range rules {
		current := rule
		// 初始化规则只在首次启动时创建，后续启动不得覆盖用户启停状态和采集配置。
		if err := db.Where("tenant_code = ? AND rule_code = ?", current.TenantCode, current.RuleCode).
			FirstOrCreate(&current).Error; err != nil {
			return fmt.Errorf("写入数据采集规则失败: %w", err)
		}

		// 旧版本只在初始化时写入“采集成功”，这里清除没有数据执行证据的固定结果。
		if err := db.Model(&model.DataCollectionRule{}).
			Where("tenant_code = ? AND rule_code = ?", current.TenantCode, current.RuleCode).
			Where("latest_result LIKE ?", "最近一次采集成功%").
			Updates(map[string]any{
				"latest_run_at": nil,
				"latest_result": "等待首次采集",
			}).Error; err != nil {
			return fmt.Errorf("清理采集规则旧执行记录失败: %w", err)
		}
	}

	return nil
}

// seedTelemetryPoints 负责初始化数据服务与分析模块的演示时序数据。
func seedTelemetryPoints(db *gorm.DB) error {
	// 已有平台样例设备产生的历史时序点统一补齐来源标记，避免默认数据页继续与真实接入混合。
	var sampleDeviceIDs []uint
	if err := db.Model(&model.Device{}).
		Where("source_kind = ?", model.DeviceSourceKindSample).
		Pluck("id", &sampleDeviceIDs).Error; err != nil {
		return fmt.Errorf("查询平台样例设备失败: %w", err)
	}
	if len(sampleDeviceIDs) > 0 {
		if err := db.Model(&model.TelemetryPoint{}).
			Where("device_id IN ? AND is_sample = ?", sampleDeviceIDs, false).
			Update("is_sample", true).Error; err != nil {
			return fmt.Errorf("标记平台样例时序数据失败: %w", err)
		}
	}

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
		IsSample:     true,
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
	rolePolicies := [][]string{
		{"admin", "/api/v1/users", "GET"},
		{"admin", "/api/v1/dashboard/summary", "GET"},
		{"admin", "/api/v1/users", "POST"},
		{"admin", "/api/v1/users/import", "POST"},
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
		{"admin", "/api/v1/scenes", "GET"},
		{"admin", "/api/v1/scenes", "POST"},
		{"admin", "/api/v1/scenes/:id", "PUT"},
		{"admin", "/api/v1/scenes/:id", "DELETE"},
		{"admin", "/api/v1/scenes/:id/execute", "POST"},
		{"admin", "/api/v1/scenes/:id/executions", "GET"},
		{"admin", "/api/v1/device-gateway/overview", "GET"},
		{"admin", "/api/v1/device-gateway", "GET"},
		{"admin", "/api/v1/device-gateway", "POST"},
		{"admin", "/api/v1/device-gateway/:id", "PUT"},
		{"admin", "/api/v1/device-gateway/events", "GET"},
		{"admin", "/api/v1/device-gateway/:gatewayCode/discover", "POST"},
		{"admin", "/api/v1/device-gateway/:gatewayCode/sync", "POST"},
		{"admin", "/api/v1/device-models", "GET"},
		{"admin", "/api/v1/device-models", "POST"},
		{"admin", "/api/v1/device-models/:id", "PUT"},
		{"admin", "/api/v1/device-models/:id", "DELETE"},
		{"admin", "/api/v1/api-platform/overview", "GET"},
		{"admin", "/api/v1/api-platform/rest", "GET"},
		{"admin", "/api/v1/api-platform/websocket", "GET"},
		{"admin", "/api/v1/api-platform/mqtt", "GET"},
		{"admin", "/api/v1/api-platform/docs", "GET"},
		{"admin", "/api/v1/api-platform/catalog/export", "GET"},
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
		{"admin", "/api/v1/data/collection/rules/:id/run", "POST"},
		{"admin", "/api/v1/data/collection/rules/:id", "DELETE"},
		{"admin", "/api/v1/data/collection/logs", "GET"},
		{"admin", "/api/v1/data/timeseries/overview", "GET"},
		{"admin", "/api/v1/data/filter-options", "GET"},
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
		{"developer", "/api/v1/dashboard/summary", "GET"},
		{"developer", "/api/v1/devices/:id", "GET"},
		{"developer", "/api/v1/devices/:id/control", "POST"},
		{"developer", "/api/v1/scenes", "GET"},
		{"developer", "/api/v1/scenes", "POST"},
		{"developer", "/api/v1/scenes/:id", "PUT"},
		{"developer", "/api/v1/scenes/:id/execute", "POST"},
		{"developer", "/api/v1/scenes/:id/executions", "GET"},
		{"developer", "/api/v1/device-gateway/overview", "GET"},
		{"developer", "/api/v1/device-gateway", "GET"},
		{"developer", "/api/v1/device-gateway/events", "GET"},
		{"developer", "/api/v1/device-gateway/:gatewayCode/discover", "POST"},
		{"developer", "/api/v1/device-gateway/:gatewayCode/sync", "POST"},
		{"developer", "/api/v1/device-models", "GET"},
		{"developer", "/api/v1/api-platform/overview", "GET"},
		{"developer", "/api/v1/api-platform/rest", "GET"},
		{"developer", "/api/v1/api-platform/websocket", "GET"},
		{"developer", "/api/v1/api-platform/mqtt", "GET"},
		{"developer", "/api/v1/api-platform/docs", "GET"},
		{"developer", "/api/v1/api-platform/catalog/export", "GET"},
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
		{"developer", "/api/v1/data/filter-options", "GET"},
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

	// 清理旧版按固定角色编码写入的规则，避免角色名称与权限集合继续形成两套口径。
	for _, legacyRoleCode := range []string{"admin", "developer"} {
		if _, err := enforcer.RemoveFilteredPolicy(0, legacyRoleCode); err != nil {
			return fmt.Errorf("清理旧角色权限策略失败: %w", err)
		}
		if _, err := enforcer.RemoveFilteredGroupingPolicy(0, legacyRoleCode); err != nil {
			return fmt.Errorf("清理旧角色继承策略失败: %w", err)
		}
	}

	for _, rolePolicy := range rolePolicies {
		// 管理员旧策略覆盖全部受保护路由，用它转换为权限编码策略即可，开发者重复项不再单独写入。
		if rolePolicy[0] != "admin" {
			continue
		}
		permissionCodes := permissionCodesForRoute(rolePolicy[1], rolePolicy[2])
		if len(permissionCodes) == 0 {
			return fmt.Errorf("接口未配置权限编码: %s %s", rolePolicy[2], rolePolicy[1])
		}
		for _, permissionCode := range permissionCodes {
			policy := []string{permissionCode, rolePolicy[1], rolePolicy[2]}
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
	}

	if err := enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("保存权限策略失败: %w", err)
	}

	return nil
}

// permissionCodesForRoute 负责把受保护接口映射到角色页可配置的权限编码。
func permissionCodesForRoute(path string, method string) []string {
	isRead := method == "GET"
	switch {
	case strings.HasPrefix(path, "/api/v1/roles"):
		if isRead {
			return []string{"role.manage", "tenant.view"}
		}
		return []string{"role.manage"}
	case strings.HasPrefix(path, "/api/v1/tenants"):
		if isRead {
			return []string{"tenant.manage", "tenant.view"}
		}
		return []string{"tenant.manage"}
	case strings.HasPrefix(path, "/api/v1/users"):
		return []string{"user.manage"}
	case strings.HasPrefix(path, "/api/v1/dashboard"):
		return []string{"device.manage", "device.view"}
	case strings.HasPrefix(path, "/api/v1/devices"),
		strings.HasPrefix(path, "/api/v1/device-gateway"),
		strings.HasPrefix(path, "/api/v1/device-models"):
		if isRead {
			return []string{"device.manage", "device.view"}
		}
		return []string{"device.manage"}
	case strings.HasPrefix(path, "/api/v1/scenes"):
		return []string{"scene.manage"}
	case strings.HasPrefix(path, "/api/v1/api-platform"):
		return []string{"developer.resource.view"}
	case strings.HasPrefix(path, "/api/v1/baas"), strings.HasPrefix(path, "/api/v1/data"):
		if isRead {
			return []string{"baas.manage", "developer.resource.view"}
		}
		return []string{"baas.manage"}
	case strings.HasPrefix(path, "/api/v1/projects"):
		return []string{"project.manage"}
	case strings.HasPrefix(path, "/api/v1/templates"):
		if isRead {
			return []string{"project.manage", "developer.resource.view"}
		}
		return []string{"project.manage"}
	case strings.HasPrefix(path, "/api/v1/packages"),
		strings.HasPrefix(path, "/api/v1/releases"),
		strings.HasPrefix(path, "/api/v1/apps/projects"):
		return []string{"release.manage"}
	case strings.HasPrefix(path, "/api/v1/device-access"):
		if isRead {
			return []string{"device.access.manage", "device.access.view"}
		}
		return []string{"device.access.manage"}
	case strings.HasPrefix(path, "/api/v1/audit"):
		return []string{"audit.view"}
	case strings.HasPrefix(path, "/api/v1/ws/device-status"):
		return []string{"device.manage", "device.view"}
	default:
		return nil
	}
}

// DefaultRoleDefinitions 负责提供首次初始化与新建工作空间共用的基础角色定义。
func DefaultRoleDefinitions() []DefaultRoleDefinition {
	return []DefaultRoleDefinition{
		{
			Code:        "admin",
			Name:        "管理员",
			Description: "拥有系统全部管理权限",
			PermissionCodes: []string{
				"tenant.manage",
				"role.manage",
				"user.manage",
				"device.manage",
				"scene.manage",
				"baas.manage",
				"device.access.manage",
				"project.manage",
				"release.manage",
				"developer.resource.view",
				"audit.view",
			},
		},
		{
			Code:        "developer",
			Name:        "开发者",
			Description: "拥有开发、查看和调试相关权限",
			PermissionCodes: []string{
				"project.manage",
				"release.manage",
				"developer.resource.view",
				"device.view",
				"scene.manage",
				"device.access.view",
				"tenant.view",
			},
		},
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
	if err := db.Where("tenant_code = ? AND project_code = ?", defaultTenantCode, "lighting-control-demo").First(&project).Error; err != nil {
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
