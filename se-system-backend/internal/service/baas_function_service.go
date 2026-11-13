package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"smart-home-system/se-system-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	baasFunctionMaxTimeoutSeconds = 60
	baasFunctionSourceMaxBytes    = 128 * 1024
	baasFunctionOutputMaxBytes    = 32 * 1024
)

// BaaSFunctionService 负责云函数的管理与执行。
type BaaSFunctionService struct {
	db    *gorm.DB
	redis *redis.Client
}

// BaaSFunctionListQuery 描述云函数列表查询参数。
type BaaSFunctionListQuery struct {
	Page        int
	PageSize    int
	Keyword     string
	Runtime     string
	Status      string
	TriggerType string
}

// BaaSFunctionInput 描述创建和编辑云函数时的输入参数。
type BaaSFunctionInput struct {
	Name           string `json:"name"`
	FunctionCode   string `json:"function_code"`
	Runtime        string `json:"runtime"`
	Status         string `json:"status"`
	TriggerType    string `json:"trigger_type"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	EntryHandler   string `json:"entry_handler"`
	Description    string `json:"description"`
	SourceCode     string `json:"source_code"`
	CreatedBy      string `json:"created_by"`
}

// BaaSFunctionRunInput 描述执行云函数时的上下文输入。
type BaaSFunctionRunInput struct {
	PayloadJSON string `json:"payload_json"`
}

// BaaSFunctionItem 描述云函数页使用的列表结构。
type BaaSFunctionItem struct {
	ID                uint   `json:"id"`
	TenantCode        string `json:"tenant_code"`
	Name              string `json:"name"`
	FunctionCode      string `json:"function_code"`
	Runtime           string `json:"runtime"`
	Status            string `json:"status"`
	TriggerType       string `json:"trigger_type"`
	TimeoutSeconds    int    `json:"timeout_seconds"`
	EntryHandler      string `json:"entry_handler"`
	Description       string `json:"description"`
	SourceCode        string `json:"source_code"`
	LastRunStatus     string `json:"last_run_status"`
	LastRunDurationMS int64  `json:"last_run_duration_ms"`
	LastRunLog        string `json:"last_run_log"`
	LastRunOutput     string `json:"last_run_output"`
	LastRunAt         string `json:"last_run_at"`
	CreatedBy         string `json:"created_by"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

// BaaSFunctionSummary 描述云函数总览信息。
type BaaSFunctionSummary struct {
	TotalCount          int64 `json:"total_count"`
	ActiveCount         int64 `json:"active_count"`
	NodeFunctionCount   int64 `json:"node_function_count"`
	PythonFunctionCount int64 `json:"python_function_count"`
	MaxTimeoutSeconds   int   `json:"max_timeout_seconds"`
}

// BaaSFunctionListResult 描述云函数分页结果。
type BaaSFunctionListResult struct {
	Items    []BaaSFunctionItem  `json:"items"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	Summary  BaaSFunctionSummary `json:"summary"`
}

// BaaSFunctionRunResult 描述云函数执行结果。
type BaaSFunctionRunResult struct {
	Function BaaSFunctionItem `json:"function"`
	Output   string           `json:"output"`
	Log      string           `json:"log"`
	Duration int64            `json:"duration_ms"`
}

// NewBaaSFunctionService 负责创建云函数服务。
func NewBaaSFunctionService(db *gorm.DB, redisClient *redis.Client) *BaaSFunctionService {
	return &BaaSFunctionService{db: db, redis: redisClient}
}

// ListFunctions 负责返回云函数列表。
func (s *BaaSFunctionService) ListFunctions(
	ctx context.Context,
	query BaaSFunctionListQuery,
) (*BaaSFunctionListResult, error) {
	page := normalizeListPage(query.Page)
	pageSize := normalizeListPageSize(query.PageSize)
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	// 云函数列表必须绑定当前用户会话工作空间，避免跨租户函数混入列表。
	dbQuery := s.db.WithContext(ctx).
		Model(&model.BaaSCloudFunction{}).
		Where("tenant_code = ?", tenantCode)

	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		likeKeyword := "%" + keyword + "%"
		dbQuery = dbQuery.Where(
			"name LIKE ? OR function_code LIKE ? OR description LIKE ?",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	runtimeValue := normalizeFunctionRuntime(query.Runtime)
	if runtimeValue != "" {
		dbQuery = dbQuery.Where("runtime = ?", runtimeValue)
	}

	status := normalizeFunctionStatus(query.Status)
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}

	triggerType := normalizeFunctionTriggerType(query.TriggerType)
	if triggerType != "" {
		dbQuery = dbQuery.Where("trigger_type = ?", triggerType)
	}

	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("统计云函数数量失败: %w", err)
	}

	var functions []model.BaaSCloudFunction
	if err := dbQuery.
		Order("updated_at desc").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&functions).Error; err != nil {
		return nil, fmt.Errorf("查询云函数列表失败: %w", err)
	}

	items := make([]BaaSFunctionItem, 0, len(functions))
	for _, function := range functions {
		items = append(items, toBaaSFunctionItem(function))
	}

	summary, err := s.GetSummary(ctx)
	if err != nil {
		return nil, err
	}

	return &BaaSFunctionListResult{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Summary:  *summary,
	}, nil
}

// GetSummary 负责返回云函数管理概览。
func (s *BaaSFunctionService) GetSummary(ctx context.Context) (*BaaSFunctionSummary, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	// 摘要统计与列表口径保持一致，只统计当前工作空间的函数。
	baseQuery := s.db.WithContext(ctx).
		Model(&model.BaaSCloudFunction{}).
		Where("tenant_code = ?", tenantCode)

	var totalCount int64
	if err := baseQuery.Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("统计云函数总数失败: %w", err)
	}

	var activeCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.BaaSCloudFunction{}).
		Where("tenant_code = ?", tenantCode).
		Where("status = ?", "active").
		Count(&activeCount).Error; err != nil {
		return nil, fmt.Errorf("统计启用云函数数量失败: %w", err)
	}

	var nodeCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.BaaSCloudFunction{}).
		Where("tenant_code = ?", tenantCode).
		Where("runtime = ?", "nodejs").
		Count(&nodeCount).Error; err != nil {
		return nil, fmt.Errorf("统计 Node.js 云函数数量失败: %w", err)
	}

	var pythonCount int64
	if err := s.db.WithContext(ctx).
		Model(&model.BaaSCloudFunction{}).
		Where("tenant_code = ?", tenantCode).
		Where("runtime = ?", "python").
		Count(&pythonCount).Error; err != nil {
		return nil, fmt.Errorf("统计 Python 云函数数量失败: %w", err)
	}

	return &BaaSFunctionSummary{
		TotalCount:          totalCount,
		ActiveCount:         activeCount,
		NodeFunctionCount:   nodeCount,
		PythonFunctionCount: pythonCount,
		MaxTimeoutSeconds:   baasFunctionMaxTimeoutSeconds,
	}, nil
}

// CreateFunction 负责创建云函数定义。
func (s *BaaSFunctionService) CreateFunction(
	ctx context.Context,
	input BaaSFunctionInput,
) (*BaaSFunctionItem, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	// 新建函数时直接继承当前工作空间，前端无需也不允许额外传租户。
	function, err := s.buildFunctionModel(ctx, tenantCode, input, 0)
	if err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Create(function).Error; err != nil {
		return nil, fmt.Errorf("创建云函数失败: %w", err)
	}

	item := toBaaSFunctionItem(*function)
	return &item, nil
}

// UpdateFunction 负责更新云函数定义。
func (s *BaaSFunctionService) UpdateFunction(
	ctx context.Context,
	functionID uint,
	input BaaSFunctionInput,
) (*BaaSFunctionItem, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var current model.BaaSCloudFunction
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", functionID).
		First(&current).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标云函数")
		}

		return nil, fmt.Errorf("查询云函数失败: %w", err)
	}

	nextFunction, err := s.buildFunctionModel(ctx, tenantCode, input, functionID)
	if err != nil {
		return nil, err
	}

	current.TenantCode = tenantCode
	current.Name = nextFunction.Name
	current.FunctionCode = nextFunction.FunctionCode
	current.Runtime = nextFunction.Runtime
	current.Status = nextFunction.Status
	current.TriggerType = nextFunction.TriggerType
	current.TimeoutSeconds = nextFunction.TimeoutSeconds
	current.EntryHandler = nextFunction.EntryHandler
	current.Description = nextFunction.Description
	current.SourceCode = nextFunction.SourceCode
	current.CreatedBy = nextFunction.CreatedBy
	current.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&current).Error; err != nil {
		return nil, fmt.Errorf("保存云函数失败: %w", err)
	}

	item := toBaaSFunctionItem(current)
	return &item, nil
}

// DeleteFunction 负责删除云函数定义。
func (s *BaaSFunctionService) DeleteFunction(ctx context.Context, functionID uint) error {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return err
	}

	// 删除动作也必须按当前工作空间过滤，避免误删其它租户资源。
	result := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", functionID).
		Delete(&model.BaaSCloudFunction{})
	if result.Error != nil {
		return fmt.Errorf("删除云函数失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return newAccessError("当前工作空间下未找到目标云函数")
	}

	return nil
}

// RunFunction 负责执行指定云函数，并回写最近一次执行结果。
func (s *BaaSFunctionService) RunFunction(
	ctx context.Context,
	functionID uint,
	input BaaSFunctionRunInput,
) (*BaaSFunctionRunResult, error) {
	tenantCode, err := resolveCurrentTenantCode(ctx, s.db, s.redis)
	if err != nil {
		return nil, err
	}

	var function model.BaaSCloudFunction
	if err := s.db.WithContext(ctx).
		Where("tenant_code = ?", tenantCode).
		Where("id = ?", functionID).
		First(&function).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, newAccessError("当前工作空间下未找到目标云函数")
		}

		return nil, fmt.Errorf("查询云函数失败: %w", err)
	}

	if function.Status == "disabled" {
		return nil, fmt.Errorf("当前云函数已停用，无法执行")
	}

	payloadJSON := strings.TrimSpace(input.PayloadJSON)
	if payloadJSON == "" {
		payloadJSON = `{}`
	}
	var payloadMap map[string]any
	if err := json.Unmarshal([]byte(payloadJSON), &payloadMap); err != nil {
		return nil, fmt.Errorf("云函数执行上下文必须是合法 JSON")
	}

	startedAt := time.Now()
	output, logOutput, err := executeCloudFunction(ctx, function, payloadJSON)
	duration := time.Since(startedAt).Milliseconds()

	function.LastRunDurationMS = duration
	// 最近执行时间只在实际运行后写入，避免新建函数在 MySQL strict 模式下写入零时间。
	executedAt := time.Now()
	function.LastRunAt = &executedAt
	function.LastRunLog = logOutput
	function.LastRunOutput = output
	if err != nil {
		function.LastRunStatus = "failed"
		if saveErr := s.db.WithContext(ctx).Save(&function).Error; saveErr != nil {
			return nil, fmt.Errorf("保存云函数失败结果失败: %w", saveErr)
		}
		return nil, err
	}

	function.LastRunStatus = "success"
	if saveErr := s.db.WithContext(ctx).Save(&function).Error; saveErr != nil {
		return nil, fmt.Errorf("保存云函数执行结果失败: %w", saveErr)
	}

	item := toBaaSFunctionItem(function)
	return &BaaSFunctionRunResult{
		Function: item,
		Output:   output,
		Log:      logOutput,
		Duration: duration,
	}, nil
}

// buildFunctionModel 负责统一生成云函数模型，避免多个入口口径不一致。
func (s *BaaSFunctionService) buildFunctionModel(
	ctx context.Context,
	tenantCode string,
	input BaaSFunctionInput,
	currentFunctionID uint,
) (*model.BaaSCloudFunction, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("云函数名称不能为空")
	}

	runtimeValue := normalizeFunctionRuntime(input.Runtime)
	if runtimeValue == "" {
		return nil, fmt.Errorf("云函数运行时仅支持 Node.js 或 Python")
	}

	status := normalizeFunctionStatus(input.Status)
	if status == "" {
		status = "active"
	}

	triggerType := normalizeFunctionTriggerType(input.TriggerType)
	if triggerType == "" {
		triggerType = "http"
	}

	timeoutSeconds := input.TimeoutSeconds
	if timeoutSeconds <= 0 {
		timeoutSeconds = 10
	}
	if timeoutSeconds > baasFunctionMaxTimeoutSeconds {
		return nil, fmt.Errorf("单函数执行时间上限不能超过 %d 秒", baasFunctionMaxTimeoutSeconds)
	}

	entryHandler := strings.TrimSpace(input.EntryHandler)
	if entryHandler == "" {
		entryHandler = "handler"
	}

	sourceCode := strings.TrimSpace(input.SourceCode)
	if sourceCode == "" {
		return nil, fmt.Errorf("云函数源码不能为空")
	}
	if len([]byte(sourceCode)) > baasFunctionSourceMaxBytes {
		return nil, fmt.Errorf("云函数源码不能超过 %d KB", baasFunctionSourceMaxBytes/1024)
	}
	if err := validateCloudFunctionSource(runtimeValue, sourceCode); err != nil {
		return nil, err
	}

	functionCode := normalizeFunctionCode(input.FunctionCode)
	if functionCode == "" {
		functionCode = buildCloudFunctionCode(name)
	}

	var duplicateCount int64
	// 云函数编码在当前工作空间内保持唯一，避免多租户之间互相占用编码。
	query := s.db.WithContext(ctx).
		Model(&model.BaaSCloudFunction{}).
		Where("tenant_code = ?", tenantCode).
		Where("function_code = ?", functionCode)
	if currentFunctionID > 0 {
		query = query.Where("id <> ?", currentFunctionID)
	}
	if err := query.Count(&duplicateCount).Error; err != nil {
		return nil, fmt.Errorf("检查云函数编码唯一性失败: %w", err)
	}
	if duplicateCount > 0 {
		return nil, fmt.Errorf("云函数编码已存在，请更换后重试")
	}

	return &model.BaaSCloudFunction{
		TenantCode:     tenantCode,
		Name:           name,
		FunctionCode:   functionCode,
		Runtime:        runtimeValue,
		Status:         status,
		TriggerType:    triggerType,
		TimeoutSeconds: timeoutSeconds,
		EntryHandler:   entryHandler,
		Description:    strings.TrimSpace(input.Description),
		SourceCode:     sourceCode,
		CreatedBy:      normalizeProjectOwner(input.CreatedBy),
	}, nil
}

// executeCloudFunction 负责按运行时类型执行云函数代码。
func executeCloudFunction(
	ctx context.Context,
	function model.BaaSCloudFunction,
	payloadJSON string,
) (string, string, error) {
	timeout := time.Duration(function.TimeoutSeconds) * time.Second
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	workdir, err := os.MkdirTemp("", "shs-cloud-function-*")
	if err != nil {
		return "", "", fmt.Errorf("创建云函数执行目录失败: %w", err)
	}
	defer os.RemoveAll(workdir)

	switch function.Runtime {
	case "nodejs":
		return runNodeFunction(runCtx, workdir, function, payloadJSON)
	case "python":
		return runPythonFunction(runCtx, workdir, function, payloadJSON)
	default:
		return "", "", fmt.Errorf("云函数运行时不支持")
	}
}

// runNodeFunction 负责执行 Node.js 云函数。
func runNodeFunction(
	ctx context.Context,
	workdir string,
	function model.BaaSCloudFunction,
	payloadJSON string,
) (string, string, error) {
	if _, err := exec.LookPath("node"); err != nil {
		return "", "", fmt.Errorf("当前环境未安装 Node.js，无法执行 Node.js 云函数")
	}

	sourcePath := filepath.Join(workdir, "index.js")
	if err := os.WriteFile(sourcePath, []byte(function.SourceCode), 0o644); err != nil {
		return "", "", fmt.Errorf("写入 Node.js 云函数源码失败: %w", err)
	}

	runnerPath := filepath.Join(workdir, "runner.js")
	runnerCode := fmt.Sprintf(`const payload = JSON.parse(process.env.SHS_FUNCTION_PAYLOAD || "{}");
const mod = require("./index.js");

async function main() {
  const handler = typeof mod["%s"] === "function"
    ? mod["%s"]
    : (typeof global["%s"] === "function" ? global["%s"] : null);

  if (!handler) {
    throw new Error("缺少可执行的 handler 函数");
  }

  const context = {
    requestId: payload.requestId || payload?.request?.headers?.["x-request-id"] || "local-function-run",
    triggerType: %q,
    functionCode: %q,
  };

  const result = await handler(payload, context);
  process.stdout.write(JSON.stringify(result ?? {}, null, 2));
}

main().catch((error) => {
  console.error(error && error.stack ? error.stack : String(error));
  process.exit(1);
});
`, function.EntryHandler, function.EntryHandler, function.EntryHandler, function.EntryHandler, function.TriggerType, function.FunctionCode)
	if err := os.WriteFile(runnerPath, []byte(runnerCode), 0o644); err != nil {
		return "", "", fmt.Errorf("写入 Node.js 云函数运行器失败: %w", err)
	}

	return executeCommand(ctx, workdir, "node", []string{runnerPath}, payloadJSON)
}

// runPythonFunction 负责执行 Python 云函数。
func runPythonFunction(
	ctx context.Context,
	workdir string,
	function model.BaaSCloudFunction,
	payloadJSON string,
) (string, string, error) {
	pythonBin := "python3"
	if _, err := exec.LookPath(pythonBin); err != nil {
		if _, fallbackErr := exec.LookPath("python"); fallbackErr != nil {
			return "", "", fmt.Errorf("当前环境未安装 Python，无法执行 Python 云函数")
		}
		pythonBin = "python"
	}

	sourcePath := filepath.Join(workdir, "handler.py")
	if err := os.WriteFile(sourcePath, []byte(function.SourceCode), 0o644); err != nil {
		return "", "", fmt.Errorf("写入 Python 云函数源码失败: %w", err)
	}

	runnerPath := filepath.Join(workdir, "runner.py")
	runnerCode := fmt.Sprintf(`import importlib.util
import inspect
import json
import os
import sys
import traceback

payload = json.loads(os.environ.get("SHS_FUNCTION_PAYLOAD", "{}"))
context = {
    "requestId": payload.get("requestId") or payload.get("request", {}).get("headers", {}).get("x-request-id") or "local-function-run",
    "triggerType": "%s",
    "functionCode": "%s",
}
spec = importlib.util.spec_from_file_location("handler", "handler.py")
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

handler = getattr(module, "%s", None)
if not callable(handler):
    raise Exception("缺少可执行的 handler 函数")

try:
    if len(inspect.signature(handler).parameters) >= 2:
        result = handler(payload, context)
    else:
        result = handler(payload)
    sys.stdout.write(json.dumps(result if result is not None else {}, ensure_ascii=False, indent=2))
except Exception:
    traceback.print_exc()
    sys.exit(1)
`, function.TriggerType, function.FunctionCode, function.EntryHandler)
	if err := os.WriteFile(runnerPath, []byte(runnerCode), 0o644); err != nil {
		return "", "", fmt.Errorf("写入 Python 云函数运行器失败: %w", err)
	}

	return executeCommand(ctx, workdir, pythonBin, []string{runnerPath}, payloadJSON)
}

// executeCommand 负责执行命令并返回标准输出与标准错误。
func executeCommand(
	ctx context.Context,
	workdir string,
	binary string,
	args []string,
	payloadJSON string,
) (string, string, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = workdir
	cmd.Env = buildCloudFunctionEnv(payloadJSON)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return truncateCloudFunctionOutput(stdout.String()),
				truncateCloudFunctionOutput(stderr.String()),
				fmt.Errorf("云函数执行超时，超过限制后已终止")
		}
		if stderr.Len() > 0 {
			return truncateCloudFunctionOutput(stdout.String()),
				truncateCloudFunctionOutput(stderr.String()),
				fmt.Errorf("云函数执行失败: %s", truncateCloudFunctionOutput(strings.TrimSpace(stderr.String())))
		}
		return truncateCloudFunctionOutput(stdout.String()),
			truncateCloudFunctionOutput(stderr.String()),
			fmt.Errorf("云函数执行失败: %w", err)
	}

	return truncateCloudFunctionOutput(strings.TrimSpace(stdout.String())),
		truncateCloudFunctionOutput(strings.TrimSpace(stderr.String())),
		nil
}

func validateCloudFunctionSource(runtime string, sourceCode string) error {
	lowerSource := strings.ToLower(sourceCode)
	forbiddenTokens := []string{
		"child_process",
		"require(\"fs\")",
		"require('fs')",
		"require(\"net\")",
		"require('net')",
		"require(\"http\")",
		"require('http')",
		"require(\"https\")",
		"require('https')",
		"process.env",
		"import os",
		"from os import",
		"import subprocess",
		"from subprocess import",
		"import socket",
		"from socket import",
		"open(",
		"__import__",
		"eval(",
		"exec(",
	}

	for _, token := range forbiddenTokens {
		if strings.Contains(lowerSource, token) {
			return fmt.Errorf("云函数源码包含受限能力 %q，请移除文件、网络、进程或动态执行相关调用", token)
		}
	}

	if runtime == "nodejs" && strings.Contains(lowerSource, "require(") {
		return fmt.Errorf("Node.js 云函数暂不允许加载外部模块，请使用纯函数逻辑完成交付验收")
	}

	return nil
}

func buildCloudFunctionEnv(payloadJSON string) []string {
	env := []string{"SHS_FUNCTION_PAYLOAD=" + payloadJSON}
	if pathValue := os.Getenv("PATH"); pathValue != "" {
		env = append(env, "PATH="+pathValue)
	}
	if homeValue := os.Getenv("HOME"); homeValue != "" {
		env = append(env, "HOME="+homeValue)
	}
	return env
}

func truncateCloudFunctionOutput(value string) string {
	if len([]byte(value)) <= baasFunctionOutputMaxBytes {
		return value
	}

	runes := []rune(value)
	var builder strings.Builder
	for _, item := range runes {
		if builder.Len()+len(string(item)) > baasFunctionOutputMaxBytes {
			break
		}
		builder.WriteRune(item)
	}
	builder.WriteString("\n... 输出已截断，最多保留 32KB")
	return builder.String()
}

// toBaaSFunctionItem 负责转换云函数列表项。
func toBaaSFunctionItem(function model.BaaSCloudFunction) BaaSFunctionItem {
	lastRunAt := ""
	if function.LastRunAt != nil && !function.LastRunAt.IsZero() {
		lastRunAt = function.LastRunAt.Format(time.DateTime)
	}

	return BaaSFunctionItem{
		ID:                function.ID,
		TenantCode:        function.TenantCode,
		Name:              function.Name,
		FunctionCode:      function.FunctionCode,
		Runtime:           function.Runtime,
		Status:            function.Status,
		TriggerType:       function.TriggerType,
		TimeoutSeconds:    function.TimeoutSeconds,
		EntryHandler:      function.EntryHandler,
		Description:       function.Description,
		SourceCode:        function.SourceCode,
		LastRunStatus:     function.LastRunStatus,
		LastRunDurationMS: function.LastRunDurationMS,
		LastRunLog:        function.LastRunLog,
		LastRunOutput:     function.LastRunOutput,
		LastRunAt:         lastRunAt,
		CreatedBy:         function.CreatedBy,
		CreatedAt:         function.CreatedAt.Format(time.DateTime),
		UpdatedAt:         function.UpdatedAt.Format(time.DateTime),
	}
}

// normalizeFunctionRuntime 负责统一运行时口径。
func normalizeFunctionRuntime(runtime string) string {
	switch strings.ToLower(strings.TrimSpace(runtime)) {
	case "node", "nodejs", "node.js":
		return "nodejs"
	case "python", "python3":
		return "python"
	default:
		return ""
	}
}

// normalizeFunctionStatus 负责统一云函数状态口径。
func normalizeFunctionStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "active", "启用":
		return "active"
	case "disabled", "停用":
		return "disabled"
	case "":
		return ""
	default:
		return ""
	}
}

// normalizeFunctionTriggerType 负责统一云函数触发类型口径。
func normalizeFunctionTriggerType(triggerType string) string {
	switch strings.ToLower(strings.TrimSpace(triggerType)) {
	case "http", "http-trigger":
		return "http"
	case "schedule", "scheduled":
		return "schedule"
	case "device-event", "device":
		return "device-event"
	case "":
		return ""
	default:
		return ""
	}
}

// normalizeFunctionCode 负责生成稳定的函数编码。
func normalizeFunctionCode(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	code = strings.ReplaceAll(code, " ", "-")
	code = strings.ReplaceAll(code, "_", "-")
	var builder strings.Builder
	for _, r := range code {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			builder.WriteRune(r)
		}
	}

	return strings.Trim(builder.String(), "-")
}

// buildCloudFunctionCode 负责根据函数名称生成默认编码。
func buildCloudFunctionCode(name string) string {
	code := normalizeFunctionCode(strings.ToLower(name))
	if code == "" {
		return fmt.Sprintf("cloud-function-%d", time.Now().Unix())
	}

	return code
}
