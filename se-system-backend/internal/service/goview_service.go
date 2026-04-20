package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/auth"
	"smart-home-system/se-system-backend/internal/model"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	// goviewTokenName 负责约定 GoView Header 鉴权字段名。
	goviewTokenName = "goview-token"
	// goviewSSOTicketTTL 负责限制一次性票据有效期，避免长时间滥用。
	goviewSSOTicketTTL = 2 * time.Minute
)

// GoviewToken 描述 GoView 登录返回的 Token 结构。
type GoviewToken struct {
	TokenValue string `json:"tokenValue"`
	TokenName  string `json:"tokenName"`
	IsLogin    bool   `json:"isLogin"`
	LoginID    string `json:"loginId"`
}

// GoviewUserinfo 描述 GoView 登录返回的用户信息。
type GoviewUserinfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

// GoviewLoginResult 描述 GoView 登录成功后的完整返回结构。
type GoviewLoginResult struct {
	Token    GoviewToken    `json:"token"`
	Userinfo GoviewUserinfo `json:"userinfo"`
}

// GoviewOssInfo 描述 GoView 上传文件访问地址。
type GoviewOssInfo struct {
	BucketName string `json:"BucketName"`
	BucketURL  string `json:"bucketURL"`
}

// GoviewProjectListResult 描述 GoView 项目列表分页结果。
type GoviewProjectListResult struct {
	List  []model.GoviewProject `json:"list"`
	Total int64                 `json:"total"`
}

// GoviewProjectDetail 描述 GoView 预览页读取的项目详情。
type GoviewProjectDetail struct {
	ID           string `json:"id"`
	ProjectName  string `json:"projectName"`
	State        int16  `json:"state"`
	IndexImage   string `json:"indexImage"`
	Remarks      string `json:"remarks"`
	CreateUserID uint   `json:"createUserId"`
	CreateTime   string `json:"createTime"`
	Content      string `json:"content"`
}

// GoviewRegisterInput 描述 GoView 独立登录页注册参数。
type GoviewRegisterInput struct {
	Username string
	Password string
	Nickname string
}

// GoviewProjectCreateInput 描述 GoView 新建项目参数。
type GoviewProjectCreateInput struct {
	ProjectName string
	Remarks     string
	IndexImage  string
}

// GoviewProjectEditInput 描述 GoView 编辑项目参数。
type GoviewProjectEditInput struct {
	ID          string
	ProjectName *string
	Remarks     *string
	IndexImage  *string
}

// GoviewProjectListQuery 描述 GoView 项目列表查询参数。
type GoviewProjectListQuery struct {
	Page       int
	PageSize   int
	CreateUser *uint
}

// GoviewPublishInput 描述 GoView 发布状态切换参数。
type GoviewPublishInput struct {
	ID    string
	State int16
}

// GoviewSaveProjectDataInput 描述 GoView 保存画布数据参数。
type GoviewSaveProjectDataInput struct {
	ProjectID string
	Content   string
	UserID    uint
}

// GoviewService 负责承接 GoView 子系统需要的项目、文件与 SSO 能力。
type GoviewService struct {
	db          *gorm.DB
	redis       *redis.Client
	jwtManager  *auth.JWTManager
	authService *AuthService
}

// NewGoviewService 负责创建 GoView 服务实例。
func NewGoviewService(
	db *gorm.DB,
	redisClient *redis.Client,
	jwtManager *auth.JWTManager,
	authService *AuthService,
) *GoviewService {
	return &GoviewService{
		db:          db,
		redis:       redisClient,
		jwtManager:  jwtManager,
		authService: authService,
	}
}

// Login 负责复用现有用户体系完成 GoView 登录。
func (s *GoviewService) Login(
	ctx context.Context,
	username string,
	password string,
) (*GoviewLoginResult, error) {
	tokenPair, _, err := s.authService.Login(ctx, strings.TrimSpace(username), password)
	if err != nil {
		return nil, err
	}

	var user model.User
	if err := s.db.WithContext(ctx).
		Where("username = ?", strings.TrimSpace(username)).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("用户不存在")
		}

		return nil, fmt.Errorf("查询 GoView 登录用户失败: %w", err)
	}

	return s.buildLoginResult(user, tokenPair.AccessToken), nil
}

// LoginByUserID 负责为指定用户直接签发 GoView 登录态，供 SSO 与会话恢复复用。
func (s *GoviewService) LoginByUserID(ctx context.Context, userID uint) (*GoviewLoginResult, error) {
	user, err := s.getActiveUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	tokenPair, err := s.jwtManager.GenerateTokenPair(user.ID, user.Username, user.RoleCode)
	if err != nil {
		return nil, err
	}

	return s.buildLoginResult(*user, tokenPair.AccessToken), nil
}

// BuildSessionResult 负责基于已有访问令牌恢复当前 GoView 会话。
func (s *GoviewService) BuildSessionResult(ctx context.Context, accessToken string) (*GoviewLoginResult, error) {
	claims, err := s.jwtManager.ParseAccessToken(strings.TrimSpace(accessToken))
	if err != nil {
		return nil, err
	}

	user, err := s.getActiveUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	return s.buildLoginResult(*user, accessToken), nil
}

// CreateSSOTicket 负责为当前主平台登录用户签发一次性 GoView 票据。
func (s *GoviewService) CreateSSOTicket(ctx context.Context, userID uint) (string, error) {
	if s.redis == nil {
		return "", fmt.Errorf("当前环境未启用 Redis，无法签发 GoView 单点登录票据")
	}
	if userID == 0 {
		return "", fmt.Errorf("缺少当前登录用户，无法签发 GoView 单点登录票据")
	}

	user, err := s.getActiveUserByID(ctx, userID)
	if err != nil {
		return "", err
	}

	ticket := uuid.NewString()
	if err := s.redis.Set(ctx, s.ssoTicketKey(ticket), fmt.Sprintf("%d", user.ID), goviewSSOTicketTTL).Err(); err != nil {
		return "", fmt.Errorf("写入 GoView 单点登录票据失败: %w", err)
	}

	return ticket, nil
}

// ConsumeSSOTicket 负责校验一次性票据并返回对应用户 ID。
func (s *GoviewService) ConsumeSSOTicket(ctx context.Context, ticket string) (uint, error) {
	if s.redis == nil {
		return 0, fmt.Errorf("当前环境未启用 Redis，无法校验 GoView 单点登录票据")
	}

	normalizedTicket := strings.TrimSpace(ticket)
	if normalizedTicket == "" {
		return 0, fmt.Errorf("GoView 单点登录票据不能为空")
	}

	rawUserID, err := s.redis.GetDel(ctx, s.ssoTicketKey(normalizedTicket)).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, fmt.Errorf("GoView 单点登录票据已失效或不存在")
		}

		return 0, fmt.Errorf("校验 GoView 单点登录票据失败: %w", err)
	}

	var userID uint
	if _, err := fmt.Sscanf(rawUserID, "%d", &userID); err != nil || userID == 0 {
		return 0, fmt.Errorf("GoView 单点登录票据数据非法")
	}

	return userID, nil
}

// GetOssInfo 负责返回 GoView 文件上传访问地址。
func (s *GoviewService) GetOssInfo(baseURL string) GoviewOssInfo {
	normalizedBaseURL := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return GoviewOssInfo{
		BucketName: "goview",
		BucketURL:  normalizedBaseURL + "/static/uploads/goview/",
	}
}

// Register 负责提供 GoView 原生登录页的兜底注册能力。
func (s *GoviewService) Register(ctx context.Context, input GoviewRegisterInput) (*model.User, error) {
	username := strings.TrimSpace(input.Username)
	password := strings.TrimSpace(input.Password)
	nickname := strings.TrimSpace(input.Nickname)
	if username == "" {
		return nil, fmt.Errorf("用户名不能为空")
	}
	if password == "" {
		return nil, fmt.Errorf("密码不能为空")
	}
	if nickname == "" {
		return nil, fmt.Errorf("昵称不能为空")
	}

	var existed model.User
	if err := s.db.WithContext(ctx).
		Where("username = ?", username).
		First(&existed).Error; err == nil {
		return nil, fmt.Errorf("用户名已存在")
	} else if err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("校验用户名是否存在失败: %w", err)
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("生成密码哈希失败: %w", err)
	}

	roleCode := "developer"
	var role model.Role
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ? AND code = ?", defaultTenantCode, roleCode).
		First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			roleCode = "admin"
		} else {
			return nil, fmt.Errorf("查询默认角色失败: %w", err)
		}
	}

	user := &model.User{
		Username:     username,
		DisplayName:  nickname,
		PasswordHash: passwordHash,
		RoleCode:     roleCode,
		TenantCode:   defaultTenantCode,
		Status:       "active",
	}
	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, fmt.Errorf("创建 GoView 用户失败: %w", err)
	}

	return user, nil
}

// CreateProject 负责新建 GoView 大屏项目。
func (s *GoviewService) CreateProject(
	ctx context.Context,
	input GoviewProjectCreateInput,
	userID uint,
) (*model.GoviewProject, error) {
	projectName := strings.TrimSpace(input.ProjectName)
	if projectName == "" {
		return nil, fmt.Errorf("项目名称不能为空")
	}
	if userID == 0 {
		return nil, fmt.Errorf("缺少当前登录用户，无法创建 GoView 项目")
	}

	project := &model.GoviewProject{
		ID:           uuid.NewString(),
		ProjectName:  projectName,
		State:        -1,
		IndexImage:   strings.TrimSpace(input.IndexImage),
		Remarks:      strings.TrimSpace(input.Remarks),
		CreateUserID: userID,
		IsDelete:     0,
	}
	if err := s.db.WithContext(ctx).Create(project).Error; err != nil {
		return nil, fmt.Errorf("创建 GoView 项目失败: %w", err)
	}

	return project, nil
}

// EditProject 负责保存 GoView 项目基础信息。
func (s *GoviewService) EditProject(
	ctx context.Context,
	input GoviewProjectEditInput,
	userID uint,
) (*model.GoviewProject, error) {
	project, err := s.getEditableProject(ctx, input.ID, userID)
	if err != nil {
		return nil, err
	}

	if input.ProjectName != nil {
		projectName := strings.TrimSpace(*input.ProjectName)
		if projectName == "" {
			return nil, fmt.Errorf("项目名称不能为空")
		}
		project.ProjectName = projectName
	}
	if input.Remarks != nil {
		project.Remarks = strings.TrimSpace(*input.Remarks)
	}
	if input.IndexImage != nil {
		project.IndexImage = strings.TrimSpace(*input.IndexImage)
	}

	if err := s.db.WithContext(ctx).Save(project).Error; err != nil {
		return nil, fmt.Errorf("保存 GoView 项目失败: %w", err)
	}

	return project, nil
}

// DeleteProject 负责软删除 GoView 项目。
func (s *GoviewService) DeleteProject(ctx context.Context, id string, userID uint) (*model.GoviewProject, error) {
	project, err := s.getEditableProject(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	project.IsDelete = 1
	if err := s.db.WithContext(ctx).Save(project).Error; err != nil {
		return nil, fmt.Errorf("删除 GoView 项目失败: %w", err)
	}

	return project, nil
}

// ListProjects 负责分页查询 GoView 项目列表。
func (s *GoviewService) ListProjects(
	ctx context.Context,
	query GoviewProjectListQuery,
) (*GoviewProjectListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)

	dbQuery := s.db.WithContext(ctx).
		Model(&model.GoviewProject{}).
		Where("is_delete = ?", 0)

	if query.CreateUser != nil && *query.CreateUser > 0 {
		dbQuery = dbQuery.Where("create_user_id = ?", *query.CreateUser)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计 GoView 项目总数失败: %w", err)
	}

	var projects []model.GoviewProject
	if err := dbQuery.
		Order("created_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&projects).Error; err != nil {
		return nil, fmt.Errorf("查询 GoView 项目列表失败: %w", err)
	}

	return &GoviewProjectListResult{
		List:  projects,
		Total: total,
	}, nil
}

// PublishProject 负责切换 GoView 项目发布状态。
func (s *GoviewService) PublishProject(
	ctx context.Context,
	input GoviewPublishInput,
	userID uint,
) (*model.GoviewProject, error) {
	project, err := s.getEditableProject(ctx, input.ID, userID)
	if err != nil {
		return nil, err
	}
	if input.State != -1 && input.State != 1 {
		return nil, fmt.Errorf("GoView 项目发布状态非法")
	}

	project.State = input.State
	if err := s.db.WithContext(ctx).Save(project).Error; err != nil {
		return nil, fmt.Errorf("保存 GoView 项目发布状态失败: %w", err)
	}

	return project, nil
}

// UploadFile 负责保存 GoView 上传文件并返回文件记录。
func (s *GoviewService) UploadFile(
	fileHeader *multipart.FileHeader,
	saveDir string,
) (*model.GoviewFile, error) {
	if fileHeader == nil {
		return nil, fmt.Errorf("上传文件不能为空")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("读取上传文件失败: %w", err)
	}
	defer file.Close()

	fileSuffix := strings.ToLower(filepath.Ext(fileHeader.Filename))
	storedName := uuid.NewString() + fileSuffix
	relativePath := filepath.ToSlash(filepath.Join("static", "uploads", "goview", storedName))
	absolutePath := filepath.Join(saveDir, storedName)

	dstFile, err := os.Create(absolutePath)
	if err != nil {
		return nil, fmt.Errorf("创建 GoView 上传文件失败: %w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, file); err != nil {
		return nil, fmt.Errorf("保存 GoView 上传文件失败: %w", err)
	}

	record := &model.GoviewFile{
		ID:           uuid.NewString(),
		FileName:     storedName,
		FileSize:     fileHeader.Size,
		FileSuffix:   fileSuffix,
		VirtualKey:   storedName,
		RelativePath: relativePath,
		AbsolutePath: absolutePath,
	}
	if err := s.db.Create(record).Error; err != nil {
		return nil, fmt.Errorf("写入 GoView 上传文件记录失败: %w", err)
	}

	return record, nil
}

// GetProjectData 负责为 GoView 预览页返回项目与画布数据。
func (s *GoviewService) GetProjectData(ctx context.Context, projectID string) (*GoviewProjectDetail, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return nil, fmt.Errorf("项目 ID 不能为空")
	}

	var project model.GoviewProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND is_delete = 0", projectID).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("GoView 项目不存在")
		}

		return nil, fmt.Errorf("查询 GoView 项目失败: %w", err)
	}

	var projectData model.GoviewProjectData
	if err := s.db.WithContext(ctx).
		Where("project_id = ?", project.ID).
		First(&projectData).Error; err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("查询 GoView 画布数据失败: %w", err)
	}

	return &GoviewProjectDetail{
		ID:           project.ID,
		ProjectName:  project.ProjectName,
		State:        project.State,
		IndexImage:   project.IndexImage,
		Remarks:      project.Remarks,
		CreateUserID: project.CreateUserID,
		CreateTime:   project.CreatedAt.Format(time.RFC3339),
		Content:      projectData.Content,
	}, nil
}

// SaveProjectData 负责保存 GoView 画布 JSON 数据。
func (s *GoviewService) SaveProjectData(
	ctx context.Context,
	input GoviewSaveProjectDataInput,
) (*model.GoviewProjectData, error) {
	project, err := s.getEditableProject(ctx, input.ProjectID, input.UserID)
	if err != nil {
		return nil, err
	}

	var projectData model.GoviewProjectData
	if err := s.db.WithContext(ctx).
		Where("project_id = ?", project.ID).
		First(&projectData).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("查询 GoView 画布数据失败: %w", err)
		}

		projectData = model.GoviewProjectData{
			ID:           uuid.NewString(),
			ProjectID:    project.ID,
			Content:      input.Content,
			CreateUserID: input.UserID,
		}
		if err := s.db.WithContext(ctx).Create(&projectData).Error; err != nil {
			return nil, fmt.Errorf("创建 GoView 画布数据失败: %w", err)
		}

		return &projectData, nil
	}

	projectData.Content = input.Content
	if err := s.db.WithContext(ctx).Save(&projectData).Error; err != nil {
		return nil, fmt.Errorf("保存 GoView 画布数据失败: %w", err)
	}

	return &projectData, nil
}

// GetUserByID 负责提供 GoView 路由层查询用户信息的统一入口。
func (s *GoviewService) GetUserByID(ctx context.Context, userID uint) (*model.User, error) {
	return s.getActiveUserByID(ctx, userID)
}

// ssoTicketKey 负责生成 GoView 单点登录票据缓存键。
func (s *GoviewService) ssoTicketKey(ticket string) string {
	return "goview:sso:" + ticket
}

// getActiveUserByID 负责查询并校验可登录的用户。
func (s *GoviewService) getActiveUserByID(ctx context.Context, userID uint) (*model.User, error) {
	if userID == 0 {
		return nil, fmt.Errorf("用户 ID 不能为空")
	}

	var user model.User
	if err := s.db.WithContext(ctx).
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("用户不存在")
		}

		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if user.Status != "active" {
		return nil, fmt.Errorf("当前用户已被停用")
	}

	return &user, nil
}

// buildLoginResult 负责把用户信息和访问令牌转换成 GoView 期望的登录格式。
func (s *GoviewService) buildLoginResult(user model.User, accessToken string) *GoviewLoginResult {
	return &GoviewLoginResult{
		Token: GoviewToken{
			TokenValue: accessToken,
			TokenName:  goviewTokenName,
			IsLogin:    true,
			LoginID:    fmt.Sprintf("%d", user.ID),
		},
		Userinfo: GoviewUserinfo{
			ID:       fmt.Sprintf("%d", user.ID),
			Username: user.Username,
			Nickname: user.DisplayName,
		},
	}
}

// getEditableProject 负责返回当前用户可操作的 GoView 项目。
func (s *GoviewService) getEditableProject(
	ctx context.Context,
	projectID string,
	userID uint,
) (*model.GoviewProject, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return nil, fmt.Errorf("项目 ID 不能为空")
	}
	if userID == 0 {
		return nil, fmt.Errorf("缺少当前登录用户，无法操作 GoView 项目")
	}

	var project model.GoviewProject
	if err := s.db.WithContext(ctx).
		Where("id = ? AND is_delete = 0", projectID).
		First(&project).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("GoView 项目不存在")
		}

		return nil, fmt.Errorf("查询 GoView 项目失败: %w", err)
	}

	if project.CreateUserID != userID {
		return nil, newAccessError("当前登录用户无权操作该 GoView 项目")
	}

	return &project, nil
}
