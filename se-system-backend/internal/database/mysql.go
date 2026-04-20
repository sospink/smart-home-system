package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"smart-home-system/se-system-backend/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewMySQL 负责创建 GORM 与底层 sql.DB，并在启动阶段完成连通性检查。
func NewMySQL(cfg config.MySQLConfig) (*gorm.DB, *sql.DB, error) {
	// 先确保目标数据库存在，降低首次部署的手工准备成本。
	if err := ensureDatabase(cfg); err != nil {
		return nil, nil, err
	}

	// 先拼接 DSN，保证连接参数统一从配置生成。
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.Params,
	)

	gormDB, err := gorm.Open(
		mysql.Open(dsn),
		&gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("连接 MySQL 失败: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("获取 MySQL 底层连接失败: %w", err)
	}

	// 连接池参数在启动时统一设置，避免后续散落到业务层。
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// 启动时立即做一次 Ping，尽早暴露配置错误。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, nil, fmt.Errorf("MySQL Ping 失败: %w", err)
	}

	return gormDB, sqlDB, nil
}

// ensureDatabase 负责在首次启动时自动创建目标数据库。
func ensureDatabase(cfg config.MySQLConfig) error {
	rootDSN := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/?%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Params,
	)

	rootDB, err := sql.Open("mysql", rootDSN)
	if err != nil {
		return fmt.Errorf("连接 MySQL 根实例失败: %w", err)
	}
	defer func() {
		_ = rootDB.Close()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		cfg.DBName,
	)

	if _, err := rootDB.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("自动创建数据库失败: %w", err)
	}

	return nil
}
