package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"smart-home-system/se-system-backend/internal/app"
)

// main 负责初始化应用、监听退出信号并执行优雅关闭。
func main() {
	// 先创建根上下文，统一接收系统退出信号。
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	application, err := app.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化应用失败: %v\n", err)
		os.Exit(1)
	}

	errCh := make(chan error, 1)
	go func() {
		// HTTP 服务单独放到协程运行，主协程专注处理退出信号。
		errCh <- application.Run()
	}()

	select {
	case <-ctx.Done():
		// 接收到退出信号后，进入优雅关闭流程。
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			application.Config.HTTP.ShutdownTimeout,
		)
		defer cancel()

		if err := application.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "关闭应用失败: %v\n", err)
			os.Exit(1)
		}
	case err := <-errCh:
		// 如果 HTTP 服务异常退出，直接返回非零状态码。
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "运行服务失败: %v\n", err)
			os.Exit(1)
		}
	}
}
