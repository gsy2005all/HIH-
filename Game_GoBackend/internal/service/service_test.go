package service

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/shturl/wa-gobackend/internal/config"
	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB 建立内存 SQLite + AutoMigrate, 供测试使用。
// 内存模式(":memory:")无需文件, 测试隔离且快速。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	db.Exec("PRAGMA foreign_keys = ON")
	if err := db.AutoMigrate(
		&model.User{}, &model.UserProfile{}, &model.Friendship{},
		&model.AuthToken{},
		&model.CardDept{}, &model.Card{},
		&model.SystemConfig{}, &model.BossConfig{}, &model.CustomerType{},
		&model.Task{}, &model.AchievementDef{}, &model.UserAchievement{},
		&model.GameRoom{}, &model.RoomMember{}, &model.RoomInvite{},
		&model.Match{}, &model.MatchPlayer{}, &model.MatchRound{}, &model.MatchAction{}, &model.MatchReplay{},
	); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	return db
}

func testAuthConfig() *config.AuthConfig {
	return &config.AuthConfig{
		AccessTokenTTL:  30 * time.Minute,
		RefreshTokenTTL: 168 * time.Hour,
	}
}

// TestRegisterAndLogin 验证注册 -> 登录 -> 鉴权解析 全链路。
func TestRegisterAndLogin(t *testing.T) {
	db := newTestDB(t)
	tokenSvc := NewTokenService(db, testAuthConfig())
	authSvc := NewAuthService(db, tokenSvc)

	// 注册
	resp, err := authSvc.Register(dto.RegisterReq{Username: "alice", Password: "password123"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if resp.User.Username != "alice" {
		t.Errorf("username = %q, want alice", resp.User.Username)
	}
	if resp.Token == "" || resp.RefreshToken == "" {
		t.Error("tokens should be non-empty")
	}
	if resp.User.ID == 0 {
		t.Error("user id should be set")
	}

	// access token 可解析
	uid, err := tokenSvc.ResolveUserID(resp.Token)
	if err != nil {
		t.Fatalf("resolve access token: %v", err)
	}
	if uid != resp.User.ID {
		t.Errorf("resolved uid = %d, want %d", uid, resp.User.ID)
	}

	// 登录
	loginResp, err := authSvc.Login(dto.LoginReq{Username: "alice", Password: "password123"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if loginResp.Token == "" {
		t.Error("login token empty")
	}

	// 错误密码
	_, err = authSvc.Login(dto.LoginReq{Username: "alice", Password: "wrong"})
	if err == nil {
		t.Error("expected error for wrong password")
	}

	// 重复注册
	_, err = authSvc.Register(dto.RegisterReq{Username: "alice", Password: "password123"})
	if err == nil {
		t.Error("expected error for duplicate username")
	}
}

// TestTokenRefresh 验证 refresh token 轮换后旧 token 失效。
func TestTokenRefresh(t *testing.T) {
	db := newTestDB(t)
	tokenSvc := NewTokenService(db, testAuthConfig())
	authSvc := NewAuthService(db, tokenSvc)

	resp, _ := authSvc.Register(dto.RegisterReq{Username: "bob", Password: "password123"})
	refreshReq := dto.RefreshTokenReq{RefreshToken: resp.RefreshToken}

	newPair, err := authSvc.Refresh(refreshReq)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if newPair.Token == resp.Token {
		t.Error("refreshed access token should differ from original")
	}

	// 旧 refresh token 应失效
	_, err = authSvc.Refresh(refreshReq)
	if err == nil {
		t.Error("old refresh token should be invalidated after rotation")
	}

	// 新 token 可解析
	if _, err := tokenSvc.ResolveUserID(newPair.Token); err != nil {
		t.Errorf("new access token should resolve: %v", err)
	}
}

// TestLogout 验证登出后 access token 立即失效。
func TestLogout(t *testing.T) {
	db := newTestDB(t)
	tokenSvc := NewTokenService(db, testAuthConfig())
	authSvc := NewAuthService(db, tokenSvc)

	resp, _ := authSvc.Register(dto.RegisterReq{Username: "carol", Password: "password123"})
	if err := authSvc.Logout(resp.Token, resp.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
	// access token 应已吊销
	if _, err := tokenSvc.ResolveUserID(resp.Token); err == nil {
		t.Error("access token should be revoked after logout")
	}
}

// TestFriendFlow 验证好友请求 -> 接受 -> 列表 流程。
func TestFriendFlow(t *testing.T) {
	db := newTestDB(t)
	tokenSvc := NewTokenService(db, testAuthConfig())
	friendSvc := NewFriendService(db, tokenSvc)
	authSvc := NewAuthService(db, tokenSvc)

	a, _ := authSvc.Register(dto.RegisterReq{Username: "dan", Password: "password123"})
	b, _ := authSvc.Register(dto.RegisterReq{Username: "eve", Password: "password123"})

	// a 向 b 发起好友请求
	req, err := friendSvc.RequestFriend(a.User.ID, dto.FriendRequestReq{FriendID: b.User.ID})
	if err != nil {
		t.Fatalf("request friend: %v", err)
	}
	if req.Status != 0 {
		t.Errorf("initial status = %d, want 0 (pending)", req.Status)
	}

	// b 接受
	accepted, err := friendSvc.AcceptFriend(b.User.ID, req.ID, dto.FriendRemarkReq{})
	if err != nil {
		t.Fatalf("accept friend: %v", err)
	}
	if accepted.Status != 1 {
		t.Errorf("status after accept = %d, want 1", accepted.Status)
	}

	// a 的好友列表应包含 b
	friends, err := friendSvc.ListMyFriends(a.User.ID)
	if err != nil {
		t.Fatalf("list friends: %v", err)
	}
	if len(friends) != 1 {
		t.Fatalf("friend count = %d, want 1", len(friends))
	}
	if friends[0].FriendUserID != b.User.ID {
		t.Errorf("friend user id = %d, want %d", friends[0].FriendUserID, b.User.ID)
	}

	// 删除好友
	if err := friendSvc.DeleteFriend(a.User.ID, req.ID); err != nil {
		t.Fatalf("delete friend: %v", err)
	}
	friends, _ = friendSvc.ListMyFriends(a.User.ID)
	if len(friends) != 0 {
		t.Errorf("after delete, friend count = %d, want 0", len(friends))
	}
}

// TestOnlineStatus 验证在线状态判定。
func TestOnlineStatus(t *testing.T) {
	db := newTestDB(t)
	tokenSvc := NewTokenService(db, testAuthConfig())
	authSvc := NewAuthService(db, tokenSvc)

	resp, _ := authSvc.Register(dto.RegisterReq{Username: "frank", Password: "password123"})
	// 注册时 MarkOnline 已调用 -> 应在线
	if status := tokenSvc.ResolveOnlineStatus(resp.User.ID); status != 1 {
		t.Errorf("online status = %d, want 1 (online)", status)
	}
	// 登出 -> 离线
	_ = authSvc.Logout(resp.Token, resp.RefreshToken)
	if status := tokenSvc.ResolveOnlineStatus(resp.User.ID); status != 0 {
		t.Errorf("online status after logout = %d, want 0 (offline)", status)
	}
}
