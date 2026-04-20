package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"smart-home-system/se-system-backend/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Server 封装 Gin 路由与底层 HTTP 服务。
type Server struct {
	httpServer *http.Server
	logger     *zap.Logger
	sqlDB      *sql.DB
	redis      *redis.Client
}

// New 负责创建 HTTP 服务，并完成基础路由注册。
func New(
	cfg config.Config,
	log *zap.Logger,
	sqlDB *sql.DB,
	redisClient *redis.Client,
	services Services,
	auditMiddleware gin.HandlerFunc,
	authMiddleware gin.HandlerFunc,
	casbinMiddleware gin.HandlerFunc,
) *Server {
	// 这里先注册最小可运行路由，后续功能按模块继续扩展。
	if cfg.App.Env != "dev" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	registerHealthRoutes(router, sqlDB, redisClient)
	RegisterAPIRoutes(
		router,
		cfg,
		services,
		auditMiddleware,
		authMiddleware,
		casbinMiddleware,
	)

	httpServer := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.HTTP.Host, cfg.HTTP.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	return &Server{
		httpServer: httpServer,
		logger:     log,
		sqlDB:      sqlDB,
		redis:      redisClient,
	}
}

// Run 负责启动 HTTP 服务。
func (s *Server) Run() error {
	s.logger.Info("HTTP 服务启动中", zap.String("addr", s.httpServer.Addr))

	if err := s.httpServer.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("启动 HTTP 服务失败: %w", err)
	}

	return nil
}

// Shutdown 负责优雅关闭 HTTP 服务。
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("HTTP 服务开始优雅关闭")

	// 优先关闭 HTTP 服务，防止新的请求继续进入。
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("关闭 HTTP 服务失败: %w", err)
	}

	return nil
}

// registerHealthRoutes 负责注册健康检查路由。
func registerHealthRoutes(
	router *gin.Engine,
	sqlDB *sql.DB,
	redisClient *redis.Client,
) {
	router.GET("/healthz", func(c *gin.Context) {
		// 每次健康检查都做一次短超时探测，确保依赖状态可信。
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		mysqlStatus := "up"
		if err := sqlDB.PingContext(ctx); err != nil {
			mysqlStatus = "down"
		}

		redisStatus := "up"
		if err := redisClient.Ping(ctx).Err(); err != nil {
			redisStatus = "down"
		}

		statusCode := http.StatusOK
		if mysqlStatus != "up" || redisStatus != "up" {
			statusCode = http.StatusServiceUnavailable
		}

		c.JSON(statusCode, gin.H{
			"message": "服务健康检查",
			"data": gin.H{
				"mysql": mysqlStatus,
				"redis": redisStatus,
				"time":  time.Now().Format(time.RFC3339),
			},
		})
	})
}
