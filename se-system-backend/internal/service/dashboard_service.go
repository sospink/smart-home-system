package service

import (
	"context"
	"fmt"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// DashboardService 负责聚合管理控制台首页所需的当前工作空间摘要。
type DashboardService struct {
	db      *gorm.DB
	redis   *redis.Client
	devices *DeviceService
}

// NewDashboardService 负责创建管理控制台首页摘要服务。
func NewDashboardService(db *gorm.DB, redisClient *redis.Client, devices *DeviceService) *DashboardService {
	return &DashboardService{
		db:      db,
		redis:   redisClient,
		devices: devices,
	}
}

// DashboardDeviceSummary 描述当前账号可见的真实接入设备摘要。
type DashboardDeviceSummary struct {
	RealHardwareCount       int64  `json:"real_hardware_count"`
	OnlineRealHardwareCount int64  `json:"online_real_hardware_count"`
	ReadOnlyEntityCount     int64  `json:"read_only_entity_count"`
	AccessRestricted        bool   `json:"access_restricted"`
	OnlineStatusSource      string `json:"online_status_source"`
	LatestStatusAt          string `json:"latest_status_at"`
	SnapshotFresh           bool   `json:"snapshot_fresh"`
	SnapshotAgeSeconds      int64  `json:"snapshot_age_seconds"`
}

// DashboardProjectSummary 描述当前工作空间应用项目状态与终端类型摘要。
type DashboardProjectSummary struct {
	Total          int64 `json:"total"`
	DraftCount     int64 `json:"draft_count"`
	PublishedCount int64 `json:"published_count"`
	ArchivedCount  int64 `json:"archived_count"`
	H5Count        int64 `json:"h5_count"`
	WebCount       int64 `json:"web_count"`
}

// DashboardUserSummary 描述当前工作空间用户状态摘要。
type DashboardUserSummary struct {
	Total       int64 `json:"total"`
	ActiveCount int64 `json:"active_count"`
}

// DashboardSummary 描述管理控制台首页一次请求返回的业务聚合结果。
type DashboardSummary struct {
	Devices  DashboardDeviceSummary  `json:"devices"`
	Projects DashboardProjectSummary `json:"projects"`
	Users    DashboardUserSummary    `json:"users"`
}

// GetSummary 负责按当前工作空间和设备访问策略统计首页业务指标。
func (s *DashboardService) GetSummary(ctx context.Context) (*DashboardSummary, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	deviceScope, err := s.devices.resolveDeviceAccessScope(ctx, tenantCode, deviceAccessLevelView)
	if err != nil {
		return nil, err
	}

	deviceSummary, err := s.getDeviceSummary(ctx, tenantCode, deviceScope)
	if err != nil {
		return nil, err
	}
	projectSummary, err := s.getProjectSummary(ctx, tenantCode)
	if err != nil {
		return nil, err
	}
	userSummary, err := s.getUserSummary(ctx, tenantCode)
	if err != nil {
		return nil, err
	}

	return &DashboardSummary{
		Devices:  deviceSummary,
		Projects: projectSummary,
		Users:    userSummary,
	}, nil
}

// getDeviceSummary 负责统计当前账号可见且已完成现场接入的设备。
func (s *DashboardService) getDeviceSummary(
	ctx context.Context,
	tenantCode string,
	scope *DeviceAccessScope,
) (DashboardDeviceSummary, error) {
	if scope.Restricted && len(scope.DeviceIDs) == 0 {
		return DashboardDeviceSummary{AccessRestricted: true, OnlineStatusSource: "snapshot"}, nil
	}

	query := s.db.WithContext(ctx).
		Where("tenant_code = ? AND source_kind = ?", tenantCode, model.DeviceSourceKindReal)
	if scope.Restricted {
		query = query.Where("id IN ?", scope.DeviceIDs)
	}

	var devices []model.Device
	if err := query.Order("id asc").Find(&devices).Error; err != nil {
		return DashboardDeviceSummary{}, fmt.Errorf("查询首页真实设备摘要失败: %w", err)
	}

	summary := DashboardDeviceSummary{OnlineStatusSource: "snapshot"}
	statusTimes := make([]*time.Time, 0, len(devices))
	for _, device := range devices {
		// 首页不直接探测现场网关，避免断网时拖慢首屏；状态数量明确按最近同步快照统计。
		statusTimes = append(statusTimes, device.LastSyncAt)
		// 可控性统一走网关驱动元信息，不能再用 Home Assistant 实体域推断其它协议设备。
		if s.devices != nil && s.devices.ensureDeviceControlAvailable(ctx, device) == nil {
			summary.RealHardwareCount++
			if device.Status == "online" {
				summary.OnlineRealHardwareCount++
			}
			continue
		}
		summary.ReadOnlyEntityCount++
	}
	summary.AccessRestricted = scope.Restricted
	latestStatusAt, snapshotFresh, snapshotAgeSeconds := evaluateDeviceStatusSnapshots(time.Now(), statusTimes)
	if !latestStatusAt.IsZero() {
		summary.LatestStatusAt = latestStatusAt.Format(time.RFC3339)
	}
	summary.SnapshotFresh = snapshotFresh
	summary.SnapshotAgeSeconds = snapshotAgeSeconds

	return summary, nil
}

// getProjectSummary 负责按当前工作空间聚合全部应用项目，不受分页大小影响。
func (s *DashboardService) getProjectSummary(ctx context.Context, tenantCode string) (DashboardProjectSummary, error) {
	var summary DashboardProjectSummary
	if err := s.db.WithContext(ctx).
		Model(&model.AppProject{}).
		Where("tenant_code = ?", tenantCode).
		Select(`COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN status = 'draft' THEN 1 ELSE 0 END), 0) AS draft_count,
			COALESCE(SUM(CASE WHEN status = 'published' THEN 1 ELSE 0 END), 0) AS published_count,
			COALESCE(SUM(CASE WHEN status = 'archived' THEN 1 ELSE 0 END), 0) AS archived_count,
			COALESCE(SUM(CASE WHEN target_type = 'H5' THEN 1 ELSE 0 END), 0) AS h5_count,
			COALESCE(SUM(CASE WHEN target_type = 'Web' THEN 1 ELSE 0 END), 0) AS web_count`).
		Scan(&summary).Error; err != nil {
		return DashboardProjectSummary{}, fmt.Errorf("统计首页应用项目摘要失败: %w", err)
	}

	return summary, nil
}

// getUserSummary 负责按当前工作空间聚合用户数量，不返回账号明细。
func (s *DashboardService) getUserSummary(ctx context.Context, tenantCode string) (DashboardUserSummary, error) {
	var summary DashboardUserSummary
	if err := s.db.WithContext(ctx).
		Model(&model.User{}).
		Where("tenant_code = ?", tenantCode).
		Select(`COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END), 0) AS active_count`).
		Scan(&summary).Error; err != nil {
		return DashboardUserSummary{}, fmt.Errorf("统计首页用户摘要失败: %w", err)
	}

	return summary, nil
}
