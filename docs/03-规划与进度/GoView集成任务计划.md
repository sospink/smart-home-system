# GoView 集成任务计划

> 创建时间：2026-04-15  
> 背景：当前大屏模块（React 壳层 + 空占位）质量不达标，废弃重建。  
> 方案：GoView（MIT，Vue3，Gitee 16k⭐）独立部署，主平台提供入口跳转页，后端集成 12 个 GoView API。  
> 执行者：Codex  
> 合同覆盖：第 35 / 36 / 37 / 38 条

---

## 执行顺序总览

```
TASK 1 → TASK 2 → TASK 3 → TASK 4   后端（按顺序）
TASK 5 → TASK 6 → TASK 7             前端（按顺序）
TASK 8                                文档收尾
```

---

## TASK 1：后端新增 GoView 数据模型

**操作**：新建文件  
**路径**：`se-system-backend/internal/model/goview.go`

新增 3 个 GORM 模型，并在 `internal/database/mysql.go` 的 `AutoMigrate` 列表中加入这 3 个模型。

```go
// GoviewProject 大屏项目表（对应合同第35条）
type GoviewProject struct {
    ID           string `gorm:"primaryKey;size:64"  json:"id"`
    ProjectName  string `gorm:"size:255;not null"   json:"projectName"`
    State        int16  `gorm:"default:-1"          json:"state"`        // -1未发布 1已发布
    IndexImage   string `gorm:"size:500"            json:"indexImage"`
    Remarks      string `gorm:"size:500"            json:"remarks"`
    CreateUserID uint   `                           json:"createUserId"`
    IsDelete     int16  `gorm:"default:0"           json:"isDelete"`     // 0正常 1已删除
    CreateTime   string `                           json:"createTime"`
}

// GoviewProjectData 大屏画布 JSON 数据表
type GoviewProjectData struct {
    ID           string `gorm:"primaryKey;size:64" json:"id"`
    ProjectID    string `gorm:"size:64;index"      json:"projectId"`
    Content      string `gorm:"type:longtext"      json:"content"`   // 完整画布 JSON 字符串
    CreateUserID uint   `                          json:"createUserId"`
    CreateTime   string `                          json:"createTime"`
}

// GoviewFile 上传文件记录表（封面图等）
type GoviewFile struct {
    ID           string `gorm:"primaryKey;size:64" json:"id"`
    FileName     string `gorm:"size:255"           json:"fileName"`
    FileSize     int64  `                          json:"fileSize"`
    FileSuffix   string `gorm:"size:32"            json:"fileSuffix"`
    VirtualKey   string `gorm:"size:255"           json:"virtualKey"`    // 前端拼接访问 URL 用
    RelativePath string `gorm:"size:500"           json:"relativePath"`
    AbsolutePath string `gorm:"size:500"           json:"absolutePath"`
    CreateTime   string `                          json:"createTime"`
}
```

---

## TASK 2：后端新增 GoView Service

**操作**：新建文件  
**路径**：`se-system-backend/internal/service/goview_service.go`

### 响应结构体

```go
// GoviewToken GoView 登录 Token 结构（前端硬编码读取这几个字段）
type GoviewToken struct {
    TokenValue   string `json:"tokenValue"`
    TokenName    string `json:"tokenName"`  // 固定返回 "goview-token"
    IsLogin      bool   `json:"isLogin"`
    LoginId      string `json:"loginId"`
}

// GoviewUserinfo GoView 用户信息
type GoviewUserinfo struct {
    ID       string `json:"id"`
    Username string `json:"username"`
    Nickname string `json:"nickname"`
}

// GoviewLoginResult GoView 登录响应 data 字段
type GoviewLoginResult struct {
    Token    GoviewToken    `json:"token"`
    Userinfo GoviewUserinfo `json:"userinfo"`
}

// GoviewOssInfo GoView OSS 信息响应
type GoviewOssInfo struct {
    BucketName string `json:"BucketName"`
    BucketURL  string `json:"bucketURL"`  // 前端用此地址拼接文件访问路径
}
```

### Service 方法列表（全部加中文注释）

| 方法 | 说明 |
|------|------|
| `Login(username, password, jwtManager) (*GoviewLoginResult, error)` | 复用现有 users 表验证，返回 GoView 格式 Token |
| `GetOssInfo(baseURL string) GoviewOssInfo` | 返回文件访问基础 URL |
| `CreateProject(name, remarks, indexImage string, userID uint) (*GoviewProject, error)` | 新建大屏项目，ID 用 UUID |
| `EditProject(id, name, remarks, indexImage string) (*GoviewProject, error)` | 编辑项目基本信息 |
| `DeleteProject(id string) error` | 软删除（is_delete=1） |
| `ListProjects(page, pageSize int) ([]GoviewProject, int64, error)` | 分页查询，过滤 is_delete=0 |
| `PublishProject(id string, state int16) (*GoviewProject, error)` | 修改发布状态 |
| `UploadFile(fileHeader *multipart.FileHeader, savePath string) (*GoviewFile, error)` | 保存文件到 `./static/uploads/goview/`，写记录 |
| `GetProjectData(projectID string) (*GoviewProjectData, error)` | 查询画布 JSON（免登录接口用） |
| `SaveProjectData(projectID, content string, userID uint) (*GoviewProjectData, error)` | 有则更新，无则创建 |

---

## TASK 3：后端新增 GoView Handler + 路由

**操作**：修改文件  
**路径**：`se-system-backend/internal/server/routes.go`

### 统一响应辅助函数（加在文件顶部）

GoView 前端要求的响应格式与主平台不同，**不可复用主平台的 response helper**：

```go
// goviewOK 返回 GoView 规范的成功响应
func goviewOK(c *gin.Context, data any) {
    c.JSON(200, gin.H{"code": 200, "data": data, "message": "success"})
}

// goviewFail 返回 GoView 规范的失败响应
func goviewFail(c *gin.Context, code int, msg string) {
    c.JSON(200, gin.H{"code": code, "data": nil, "message": msg})
}
```

### GoView 专用鉴权中间件

```go
// goviewAuthMiddleware 读取 Header "goview-token" 验证 JWT
// 与主平台 authMiddleware 独立，token 名不同
func (h *apiHandler) goviewAuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("goview-token")
        if token == "" {
            goviewFail(c, 401, "未登录或 Token 已过期")
            c.Abort()
            return
        }
        // 用现有 JWTManager 解析，失败返回 401
        // 解析成功将 userID 写入 c.Set("goview_user_id", claims.UserID)
        c.Next()
    }
}
```

### 路由注册（加入 RegisterAPIRoutes 函数末尾）

```go
// GoView 免登录路由
goview := router.Group("/api/goview")
{
    sys := goview.Group("/sys")
    sys.POST("/login",      handler.goviewLogin)
    sys.GET("/logout",      handler.goviewLogout)
    sys.GET("/getOssInfo",  handler.goviewGetOssInfo)
    sys.POST("/register",   handler.goviewRegister)

    // getData 必须在鉴权组之外（GoView 预览页免登录读取）
    goview.GET("/project/getData", handler.goviewGetProjectData)
}

// GoView 需鉴权路由
goviewAuth := router.Group("/api/goview", handler.goviewAuthMiddleware())
{
    p := goviewAuth.Group("/project")
    p.POST("/create",    handler.goviewCreateProject)
    p.POST("/edit",      handler.goviewEditProject)
    p.DELETE("/delete",  handler.goviewDeleteProject)
    p.GET("/list",       handler.goviewListProjects)
    p.PUT("/publish",    handler.goviewPublishProject)
    p.POST("/upload",    handler.goviewUploadFile)
    p.POST("/save/data", handler.goviewSaveProjectData)
}

// 静态文件服务（GoView 上传的封面图通过此路径访问）
router.Static("/static/uploads/goview", "./static/uploads/goview")
```

### 12 个 Handler 接口规范

#### POST `/api/goview/sys/login`
- 请求体：`{ "username": "string", "password": "string" }`
- 响应 data：`GoviewLoginResult`（含 tokenName="goview-token"）

#### GET `/api/goview/sys/logout`
- 响应 data：`{}`

#### GET `/api/goview/sys/getOssInfo`
- 响应 data：`{ "BucketName": "goview", "bucketURL": "http://host/static/uploads/goview/" }`
- bucketURL 从请求 Host 动态拼接

#### POST `/api/goview/sys/register`
- 请求体：`{ "username", "password", "nickname" }`
- 响应 data：新建用户对象

#### POST `/api/goview/project/create`
- 请求体 JSON：`{ "projectName", "remarks", "indexImage" }`
- 响应 data：`GoviewProject`

#### POST `/api/goview/project/edit`
- 请求体 JSON：`{ "id", "projectName", "remarks", "indexImage" }`
- 响应 data：`GoviewProject`

#### DELETE `/api/goview/project/delete`
- Query 参数：`ids=<project_id>`
- 软删除，响应 data：被删除的项目对象

#### GET `/api/goview/project/list`
- Query 参数：`page=1&pageSize=10`
- 响应 data：`{ "list": [...], "total": 100 }`

#### PUT `/api/goview/project/publish`
- 请求体 JSON：`{ "id", "state" }`（state: 1已发布 -1未发布）
- 响应 data：`GoviewProject`

#### POST `/api/goview/project/upload`
- Content-Type：`multipart/form-data`，字段名：`object`
- 保存到 `./static/uploads/goview/{uuid}.{ext}`
- 响应 data：`GoviewFile`

#### GET `/api/goview/project/getData`（免登录）
- Query 参数：`projectId=<id>`
- 响应 data：`GoviewProjectData`（含项目基本信息 + content）

#### POST `/api/goview/project/save/data`
- Content-Type：`application/x-www-form-urlencoded`
- 字段：`projectId`、`content`（画布 JSON 字符串）
- 有则更新，无则插入
- 响应 data：`GoviewProjectData`

---

## TASK 4：后端注入 GoviewService

**操作**：修改文件  
**路径**：`se-system-backend/internal/app/app.go`

1. 在 `Services` struct 中新增字段：
```go
Goview *service.GoviewService
```

2. 初始化时注入：
```go
Goview: service.NewGoviewService(db),
```

3. 启动时创建上传目录（加在服务启动前）：
```go
if err := os.MkdirAll("./static/uploads/goview", 0755); err != nil {
    logger.Error("创建 GoView 上传目录失败", zap.Error(err))
}
```

---

## TASK 5：主平台前端改造大屏入口页

**操作**：重写文件  
**路径**：`se-system-frontend/src/pages/screen/screen-dashboard-list-page.tsx`

### 页面功能要求

- 用 `ProTable` 展示 GoView 项目列表，调用 `GET /api/goview/project/list`
- 顶部工具栏：标题"智慧家居数字大屏"、右侧"新建大屏"按钮
- 新建大屏：调用 `POST /api/goview/project/create`（弹 ModalForm，填写项目名称和备注）创建成功后自动跳转 GoView 设计器
- 表格列：项目名称、状态（已发布/未发布 Tag）、创建时间、操作列
- 操作列（fixed: 'right'）：
  - **设计**：`window.open(\`${GOVIEW_URL}/#/chart/home/${record.id}\`, '_blank')`
  - **预览**：`window.open(\`${GOVIEW_URL}/#/chart/view/${record.id}\`, '_blank')`
  - **删除**：调用 `DELETE /api/goview/project/delete?ids=${record.id}`，二次确认后执行，成功刷新列表
- 空列表时展示引导提示，说明需在 GoView 中设计大屏
- `GOVIEW_URL` 从 `import.meta.env.VITE_GOVIEW_URL` 读取，默认值 `'http://localhost:3001'`
- GoView API 请求需携带 `goview-token` Header，token 存储在 `localStorage` 的 `goview_token` key 中
- 进入页面时若无 `goview_token`，自动用当前主平台登录账号静默调用 `/api/goview/sys/login` 获取并存储 token

---

## TASK 6：主平台前端删除废弃大屏代码

**操作**：删除文件和目录

| 路径 | 操作 |
|------|------|
| `se-system-frontend/src/pages/screen/screen-overview-page.tsx` | 删除 |
| `se-system-frontend/src/pages/screen/screen-layout-editor-page.tsx` | 删除 |
| `se-system-frontend/src/features/screen/` | 整个目录删除 |

**操作**：修改路由文件  
**路径**：`se-system-frontend/src/router/index.tsx`

- 移除路由：`/screen/display/:templateKey`、`/screen/layout-editor`
- `/screen/dashboard` 路由保留，改为指向新的 `ScreenDashboardListPage`
- 移除对已删除组件的所有 import

---

## TASK 7：主平台前端新增环境变量

**操作**：修改文件  
**路径**：`se-system-frontend/.env`（追加以下内容）

```
# GoView 独立前端地址（开发环境）
VITE_GOVIEW_URL=http://localhost:3001
```

---

## TASK 8：更新进度文档

**操作**：修改文件  
**路径**：`docs/03-规划与进度/项目当前状态.md`

完成以上所有任务后，在文档中：

1. 将合同条款 35/36/37/38 状态从"占位壳"更新为"GoView 集成完成，待截图验收"
2. 在"当前风险"中移除大屏相关风险项
3. 在"下一步建议"中添加：截图 GoView 设计器 + 大屏展示页，归档至验收材料

---

## 验收标准

| 验收项 | 检查方式 |
|--------|---------|
| GoView 前端能跑起来 | `cd se-goview-frontend && pnpm dev` → 打开 http://localhost:3001 能看到登录页 |
| GoView 能用主平台账号登录 | 填写 admin/admin（或现有账号）能成功进入设计器 |
| 能创建并保存大屏项目 | 拖入图表组件 → 保存 → 刷新后数据仍在 |
| 主平台入口页正常 | `/screen/dashboard` 能看到 GoView 项目列表卡片 |
| 设计跳转正常 | 点击"设计"新标签页打开 GoView 且进入对应项目 |
| 无废弃代码残留 | `features/screen/` 目录不存在，路由无 404 |
| 合同截图可拍 | GoView 设计器界面 + 拖拽组件截图覆盖第 35/36/37/38 条 |

---

## 参考信息

| 项目 | 地址 |
|------|------|
| GoView 官方文档 | https://www.mtruning.club |
| GoView Gitee 仓库 | https://gitee.com/dromara/go-view |
| GoView 本地前端 | http://localhost:3001（`se-goview-frontend/`） |
| 主平台后端 | http://localhost:8080 |
| GoView 后端路由前缀 | `/api/goview/` |
| 文件上传目录 | `se-system-backend/static/uploads/goview/` |
| 文件访问路径 | `http://localhost:8080/static/uploads/goview/{virtualKey}` |
