// Package server 装配 HTTP(gin) + Socket.IO, 统一生命周期管理。
package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/config"
	"github.com/shturl/wa-gobackend/internal/handler"
	"github.com/shturl/wa-gobackend/internal/realtime"
	"github.com/shturl/wa-gobackend/internal/router"
	"github.com/shturl/wa-gobackend/internal/service"
	"golang.org/x/exp/slog"
	"gorm.io/gorm"
)

// Server 封装 http server + socket.io server。
type Server struct {
	httpServer *http.Server
	rtServer   *realtime.Server
	cfg        *config.Config
}

// New 装配全部依赖并构建 gin engine。
func New(cfg *config.Config, gdb *gorm.DB) (*Server, error) {
	// services
	tokenSvc := service.NewTokenService(gdb, &cfg.Auth)
	authSvc := service.NewAuthService(gdb, tokenSvc)
	userSvc := service.NewUserService(gdb)
	friendSvc := service.NewFriendService(gdb, tokenSvc)
	roomSvc := service.NewRoomService(gdb, tokenSvc)
	contentSvc := service.NewContentService(gdb)

	// handlers
	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(userSvc)
	friendH := handler.NewFriendHandler(friendSvc)
	roomH := handler.NewRoomHandler(roomSvc)
	contentH := handler.NewContentHandler(contentSvc)
	adapterH := handler.NewAdapterHandler(gdb, contentSvc, userSvc, tokenSvc)

	// gin engine
	engine := router.New(router.Deps{
		Cfg: cfg, TokenSvc: tokenSvc,
		AuthH: authH, UserH: userH, FriendH: friendH, RoomH: roomH, ContentH: contentH,
		AdapterH: adapterH,
	})

	// realtime (原生 WebSocket)
	var rtServer *realtime.Server
	if cfg.Realtime.Enabled {
		rtServer = realtime.New(tokenSvc)
		// 挂载到 /ws (前端 connectSocket 指向此路径, 见 README "前端切换")。
		engine.GET("/ws", ginHandler(rtServer))
		slog.Info("websocket mounted at /ws")
	}

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return &Server{httpServer: srv, rtServer: rtServer, cfg: cfg}, nil
}

// Run 启动 HTTP server (阻塞)。
func (s *Server) Run() error {
	slog.Info("listening", "addr", s.httpServer.Addr)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Shutdown 优雅关闭。
func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// WebSocket 连接会在 http server 关闭后由客户端断开重连失败而自然清理。
	return s.httpServer.Shutdown(ctx)
}

// ginHandler 将标准 http.Handler 适配为 gin.HandlerFunc。
// Socket.IO server 自身是完整 http.Handler, 这里直接把原始 Request/ResponseWriter 转发。
func ginHandler(h http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
