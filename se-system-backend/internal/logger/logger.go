package logger

import (
	"fmt"
	"os"
	"strings"

	"smart-home-system/se-system-backend/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New 负责根据配置创建统一日志实例。
func New(cfg config.LogConfig) (*zap.Logger, error) {
	// 先解析日志级别，避免运行期出现不可控的日志行为。
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "time"
	encoderConfig.MessageKey = "message"
	encoderConfig.LevelKey = "level"

	var encoder zapcore.Encoder
	if strings.EqualFold(cfg.Format, "json") {
		// JSON 更适合生产环境日志采集。
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		// Console 格式更适合本地开发直接阅读。
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// 当前阶段先统一输出到标准输出，便于本地开发与容器部署共用。
	writeSyncer := zapcore.AddSync(os.Stdout)

	core := zapcore.NewCore(encoder, writeSyncer, level)

	return zap.New(
		core,
		zap.AddCaller(),
		zap.AddCallerSkip(1),
	), nil
}

// parseLevel 负责把字符串日志级别转换为 zap 级别。
func parseLevel(level string) (zapcore.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "", "info":
		return zapcore.InfoLevel, nil
	case "debug":
		return zapcore.DebugLevel, nil
	case "warn", "warning":
		return zapcore.WarnLevel, nil
	case "error":
		return zapcore.ErrorLevel, nil
	default:
		return zapcore.InfoLevel, fmt.Errorf("不支持的日志级别: %s", level)
	}
}
