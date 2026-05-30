package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"speedtest/internal/config"
	"speedtest/internal/server"
	"speedtest/internal/storage"
)

func main() {
	// 启动时只从环境变量读取配置，便于 systemd、PowerShell 和容器统一注入。
	cfg := config.Load()
	ctx := context.Background()

	var store *storage.Store
	if cfg.DatabaseURL != "" {
		// 数据库存储是可选能力；未配置时仍可测速，但不会保存历史结果。
		pgStore, err := storage.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("connect PostgreSQL: %v", err)
		}
		defer pgStore.Close()
		store = pgStore
		log.Printf("postgresql connected")
	} else {
		log.Printf("SPEEDTEST_DATABASE_URL is empty; result storage and telemetry are disabled")
	}

	handler, err := server.New(cfg, store)
	if err != nil {
		log.Fatalf("create server: %v", err)
	}

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       90 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("speedtest server listening on %s", cfg.Addr)
		errCh <- httpServer.ListenAndServe()
	}()

	// 监听系统中断信号，保证 PostgreSQL 连接池和 HTTP 连接能优雅关闭。
	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-stopCh:
		log.Printf("received %s, shutting down", sig)
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
		return
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}
