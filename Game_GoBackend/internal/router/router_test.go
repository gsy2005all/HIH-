package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/shturl/wa-gobackend/internal/config"
	"github.com/shturl/wa-gobackend/internal/handler"
	"github.com/shturl/wa-gobackend/internal/model"
	"github.com/shturl/wa-gobackend/internal/service"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestRouterBuilds 验证全部路由能成功注册(检测 Gin 路由树冲突, 如 /users/:id vs /users/me),
// 以及鉴权/公开端点的可达性。使用内存 SQLite 避免 nil-db 报错。
func TestRouterBuilds(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.UserProfile{}, &model.Friendship{}, &model.AuthToken{},
		&model.Task{}, &model.AchievementDef{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	cfg := &config.Config{}
	cfg.CORS.AllowOrigins = []string{"*"}
	cfg.Realtime.Enabled = false

	tokenSvc := service.NewTokenService(db, &cfg.Auth)
	authH := handler.NewAuthHandler(service.NewAuthService(db, tokenSvc))
	userH := handler.NewUserHandler(service.NewUserService(db))
	friendH := handler.NewFriendHandler(service.NewFriendService(db, tokenSvc))
	roomH := handler.NewRoomHandler(service.NewRoomService(db, tokenSvc))
	contentH := handler.NewContentHandler(service.NewContentService(db))
	adapterH := handler.NewAdapterHandler(db, service.NewContentService(db), service.NewUserService(db), tokenSvc)

	// 若存在路由冲突会 panic -> 测试失败。
	engine := New(Deps{
		Cfg: cfg, TokenSvc: tokenSvc,
		AuthH: authH, UserH: userH, FriendH: friendH, RoomH: roomH, ContentH: contentH,
		AdapterH: adapterH,
	})

	cases := []struct {
		name       string
		method     string
		path       string
		wantNot404 bool // 路由应被匹配(非 404)
	}{
		{"health", "GET", "/health", true},
		{"public tasks", "GET", "/api/tasks", true},
		{"public achievements", "GET", "/api/achievements", true},
		{"public customers", "GET", "/api/customers", true},
		{"public register", "POST", "/api/auth/register", true},
		{"authed friends no-token", "GET", "/api/friends", true},
		{"authed users profile", "GET", "/api/users/1/profile", true},
		{"authed users me profile", "PUT", "/api/users/me/profile", true},
		{"authed users stats", "GET", "/api/users/1/stats", true},
		{"authed achievements me", "GET", "/api/achievements/me", true},
		{"authed room invites", "POST", "/api/rooms/invites", true},
		// 前端适配端点
		{"public game cards", "GET", "/api/game/cards", true},
		{"public game config", "GET", "/api/game/config", true},
		{"public game departments", "GET", "/api/game/departments", true},
		{"public game result", "POST", "/api/game/result", true},
		{"public shop skins", "GET", "/api/shop/skins", true},
		{"public quests", "GET", "/api/quests", true},
		{"public leaderboard", "GET", "/api/leaderboard", true},
		{"authed user friends", "GET", "/api/user/friends", true},
		{"authed user points", "GET", "/api/user/points", true},
		{"authed user achievements", "GET", "/api/user/achievements", true},
		{"unknown path", "GET", "/api/nope", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(tc.method, tc.path, nil)
			engine.ServeHTTP(w, req)
			if tc.wantNot404 && w.Code == http.StatusNotFound {
				t.Errorf("%s %s returned 404 (route not registered)", tc.method, tc.path)
			}
			if !tc.wantNot404 && w.Code != http.StatusNotFound {
				t.Errorf("%s %s expected 404, got %d", tc.method, tc.path, w.Code)
			}
		})
	}

	// 鉴权端点无 token 应返回 200 + body 业务错误(对齐 Java: 不返回 HTTP 401)。
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/friends", nil)
	engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("authed endpoint without token: status=%d, want 200 (Java 行为)", w.Code)
	}
}

// TestNoRouteConflictUsersMeVsId 显式验证 /users/me 与 /users/:id 共存无冲突。
// Gin radix tree 在同 method 下不允许 static 与 param 同层, 但此处方法不同(PUT vs GET)应可共存。
func TestNoRouteConflictUsersMeVsId(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	db.AutoMigrate(&model.User{}, &model.UserProfile{}, &model.AuthToken{})

	cfg := &config.Config{}
	cfg.CORS.AllowOrigins = []string{"*"}
	cfg.Realtime.Enabled = false
	tokenSvc := service.NewTokenService(db, &cfg.Auth)
	engine := New(Deps{
		Cfg: cfg, TokenSvc: tokenSvc,
		AuthH:    handler.NewAuthHandler(service.NewAuthService(db, tokenSvc)),
		UserH:    handler.NewUserHandler(service.NewUserService(db)),
		FriendH:  handler.NewFriendHandler(service.NewFriendService(db, tokenSvc)),
		RoomH:    handler.NewRoomHandler(service.NewRoomService(db, tokenSvc)),
		ContentH: handler.NewContentHandler(service.NewContentService(db)),
	})

	// GET /users/1/profile 与 PUT /users/me/profile 都应匹配(非 404)
	for _, tc := range []struct{ m, p string }{
		{"GET", "/api/users/1/profile"},
		{"PUT", "/api/users/me/profile"},
		{"GET", "/api/users/1/stats"},
	} {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(tc.m, tc.p, nil)
		engine.ServeHTTP(w, req)
		if w.Code == http.StatusNotFound {
			t.Errorf("%s %s -> 404 (route conflict?)", tc.m, tc.p)
		}
	}
}
