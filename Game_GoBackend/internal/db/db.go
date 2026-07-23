package db

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/shturl/wa-gobackend/internal/config"
	"github.com/shturl/wa-gobackend/internal/model"
	"golang.org/x/exp/slog"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var log = slog.With("component", "db")

// Init 打开 SQLite 连接并执行 AutoMigrate。
// 使用 glebarez/sqlite(纯 Go, 无需 CGO), 适合 Windows。
func Init(cfg *config.DBConfig) (*gorm.DB, error) {
	// 确保 db 文件所在目录存在。
	if dir := filepath.Dir(cfg.Path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	logLevel := parseLogLevel(cfg.LogLevel)
	gdb, err := gorm.Open(sqlite.Open(cfg.Path), &gorm.Config{
		Logger: gormlogger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// SQLite Pragmas: 开启外键约束(默认关闭) + WAL 模式提升读写并发。
	pragmas := []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	}
	for _, p := range pragmas {
		if execErr := gdb.Exec(p).Error; execErr != nil {
			log.Warn("pragma exec failed", "pragma", p, "err", execErr)
		}
	}

	// AutoMigrate 建表(注意循环外键 matches<->game_rooms, 迁移时两表都存在后再约束生效)。
	if err := gdb.AutoMigrate(allModels()...); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	log.Info("sqlite ready", "path", cfg.Path)
	return gdb, nil
}

func parseLogLevel(level string) gormlogger.LogLevel {
	switch level {
	case "silent":
		return gormlogger.Silent
	case "error":
		return gormlogger.Error
	case "warn":
		return gormlogger.Warn
	case "info":
		return gormlogger.Info
	default:
		return gormlogger.Warn
	}
}

func allModels() []interface{} {
	return []interface{}{
		// 用户 & 社交
		&model.User{},
		&model.UserProfile{},
		&model.Friendship{},
		// 认证
		&model.AuthToken{},
		// 卡牌系统
		&model.CardDept{},
		&model.Card{},
		&model.CardEffect{},
		&model.CardComboRule{},
		// 游戏配置
		&model.SystemConfig{},
		&model.BossConfig{},
		&model.Bully{},
		&model.CustomerType{},
		&model.Task{},
		&model.AchievementDef{},
		&model.UserAchievement{},
		&model.UserCardPool{},
		// 房间 & 对局
		&model.GameRoom{},
		&model.RoomMember{},
		&model.RoomInvite{},
		&model.Match{},
		&model.MatchPlayer{},
		&model.MatchRound{},
		&model.MatchAction{},
		&model.MatchReplay{},
	}
}

// Ping 健康检查。
func Ping(gdb *gorm.DB) error {
	sqlDB, err := gdb.DB()
	if err != nil {
		return err
	}
	sqlDB.SetConnMaxIdleTime(5 * time.Second)
	return sqlDB.Ping()
}
