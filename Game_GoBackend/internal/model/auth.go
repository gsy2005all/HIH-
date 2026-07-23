package model

import "time"

// AuthToken 不透明访问/刷新令牌存储。替代 Java RedisTokenService 的 Redis 键空间。
// 一个用户可能有多条记录(多设备登录), 通过 access_token / refresh_token 唯一索引快速查找。
type AuthToken struct {
	BaseModel
	AccessToken      string    `gorm:"column:access_token;size:64;not null;uniqueIndex:uk_access_token" json:"-"`
	RefreshToken     string    `gorm:"column:refresh_token;size:64;not null;uniqueIndex:uk_refresh_token" json:"-"`
	UserID           int64     `gorm:"column:user_id;not null;index:idx_token_user" json:"userId"`
	AccessExpiresAt  time.Time `gorm:"column:access_expires_at;not null" json:"accessExpiresAt"`
	RefreshExpiresAt time.Time `gorm:"column:refresh_expires_at;not null" json:"refreshExpiresAt"`
	LastHeartbeatAt  time.Time `gorm:"column:last_heartbeat_at;not null;default:CURRENT_TIMESTAMP" json:"lastHeartbeatAt"`
	Revoked          bool      `gorm:"column:revoked;not null;default:false" json:"revoked"`
}

func (AuthToken) TableName() string { return "auth_tokens" }
