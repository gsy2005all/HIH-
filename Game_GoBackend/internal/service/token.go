package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/shturl/wa-gobackend/internal/config"
	"github.com/shturl/wa-gobackend/internal/model"
	"gorm.io/gorm"
)

// TokenPair 一对 access + refresh token。
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// TokenService 管理不透明令牌(替代 Java RedisTokenService 的 Redis 存储)。
// token 存 SQLite auth_tokens 表, 支持服务端吊销/刷新轮换/在线状态。
type TokenService struct {
	db  *gorm.DB
	cfg *config.AuthConfig
}

func NewTokenService(db *gorm.DB, cfg *config.AuthConfig) *TokenService {
	return &TokenService{db: db, cfg: cfg}
}

// Issue 为用户签发新的一对 token, 并标记在线。
func (s *TokenService) Issue(userID int64) (*TokenPair, error) {
	access, err := randomToken()
	if err != nil {
		return nil, err
	}
	refresh, err := randomToken()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	rec := &model.AuthToken{
		AccessToken:      access,
		RefreshToken:     refresh,
		UserID:           userID,
		AccessExpiresAt:  now.Add(s.cfg.AccessTokenTTL),
		RefreshExpiresAt: now.Add(s.cfg.RefreshTokenTTL),
		LastHeartbeatAt:  now,
		Revoked:          false,
	}
	if err := s.db.Create(rec).Error; err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

// ResolveUserID 通过 access token 解析用户 id。
// 失败原因: 不存在 / 已吊销 / 已过期 -> 返回 error。
func (s *TokenService) ResolveUserID(accessToken string) (int64, error) {
	var rec model.AuthToken
	err := s.db.Where("access_token = ?", accessToken).First(&rec).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errors.New("登录态已失效")
		}
		return 0, err
	}
	if rec.Revoked {
		return 0, errors.New("登录态已失效")
	}
	if time.Now().After(rec.AccessExpiresAt) {
		return 0, errors.New("登录态已失效")
	}
	return rec.UserID, nil
}

// ResolveUserIDByRefresh 通过 refresh token 解析用户 id (刷新场景)。
func (s *TokenService) ResolveUserIDByRefresh(refreshToken string) (int64, error) {
	var rec model.AuthToken
	err := s.db.Where("refresh_token = ?", refreshToken).First(&rec).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errors.New("refresh token 无效")
		}
		return 0, err
	}
	if rec.Revoked {
		return 0, errors.New("refresh token 无效")
	}
	if time.Now().After(rec.RefreshExpiresAt) {
		return 0, errors.New("refresh token 已过期")
	}
	return rec.UserID, nil
}

// RotateRefreshToken 吊销旧令牌对并签发新令牌对 (对齐 Java rotateRefreshToken)。
func (s *TokenService) RotateRefreshToken(refreshToken string) (*TokenPair, error) {
	userID, err := s.ResolveUserIDByRefresh(refreshToken)
	if err != nil {
		return nil, err
	}
	// 吊销旧令牌
	if err := s.db.Model(&model.AuthToken{}).
		Where("refresh_token = ?", refreshToken).
		Update("revoked", true).Error; err != nil {
		return nil, err
	}
	return s.Issue(userID)
}

// RevokeAccessToken 吊销 access token。
func (s *TokenService) RevokeAccessToken(accessToken string) error {
	return s.db.Model(&model.AuthToken{}).
		Where("access_token = ?", accessToken).
		Update("revoked", true).Error
}

// RevokeRefreshToken 吊销 refresh token。
func (s *TokenService) RevokeRefreshToken(refreshToken string) error {
	return s.db.Model(&model.AuthToken{}).
		Where("refresh_token = ?", refreshToken).
		Update("revoked", true).Error
}

// MarkOnline 更新心跳时间(对齐 Java markOnline -> online:user:<id> = 1)。
func (s *TokenService) MarkOnline(userID int64) error {
	return s.db.Model(&model.AuthToken{}).
		Where("user_id = ? AND revoked = ?", userID, false).
		Update("last_heartbeat_at", time.Now()).Error
}

// MarkOffline 吊销该用户所有令牌 (对齐 Java markOffline)。
func (s *TokenService) MarkOffline(userID int64) error {
	return s.db.Model(&model.AuthToken{}).
		Where("user_id = ? AND revoked = ?", userID, false).
		Update("revoked", true).Error
}

// ResolveOnlineStatus 返回用户在线状态: 1在线 0离线 (对齐 Java resolveOnlineStatus)。
// 判定: 存在未吊销且 access 未过期、心跳在 5 分钟内的令牌。
func (s *TokenService) ResolveOnlineStatus(userID int64) int8 {
	var count int64
	heartbeatThreshold := time.Now().Add(-5 * time.Minute)
	s.db.Model(&model.AuthToken{}).
		Where("user_id = ? AND revoked = ? AND access_expires_at > ? AND last_heartbeat_at > ?",
			userID, false, time.Now(), heartbeatThreshold).
		Count(&count)
	if count > 0 {
		return 1
	}
	return 0
}

// Heartbeat 更新指定 access token 对应令牌的心跳时间。
func (s *TokenService) Heartbeat(accessToken string) error {
	return s.db.Model(&model.AuthToken{}).
		Where("access_token = ? AND revoked = ?", accessToken, false).
		Update("last_heartbeat_at", time.Now()).Error
}

// randomToken 生成 32 字节(64 hex 字符)的随机不透明 token。
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
