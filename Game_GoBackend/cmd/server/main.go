package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/shturl/wa-gobackend/internal/config"
	"github.com/shturl/wa-gobackend/internal/db"
	"github.com/shturl/wa-gobackend/internal/server"
	"github.com/shturl/wa-gobackend/seed"
	"golang.org/x/exp/slog"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()

	// 配置
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	// 结构化日志
	lvl := slog.LevelInfo
	if cfg.Server.Mode == "debug" {
		lvl = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))
	log := slog.Default()

	// 数据库
	gdb, err := db.Init(&cfg.DB)
	if err != nil {
		log.Error("db init failed", "err", err)
		os.Exit(1)
	}
	if err := seed.Run(gdb); err != nil {
		log.Error("seed failed", "err", err)
		os.Exit(1)
	}

	// HTTP + Socket.IO server
	srv, err := server.New(cfg, gdb)
	if err != nil {
		log.Error("server init failed", "err", err)
		os.Exit(1)
	}

	// 优雅退出
	go func() {
		if err := srv.Run(); err != nil {
			log.Error("server run failed", "err", err)
			os.Exit(1)
		}
	}()
	log.Info("server started", "port", cfg.Server.Port, "mode", cfg.Server.Mode, "realtime", cfg.Realtime.Enabled)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down...")
	if err := srv.Shutdown(); err != nil {
		log.Error("server shutdown error", "err", err)
	}
	log.Info("server exited")
}
