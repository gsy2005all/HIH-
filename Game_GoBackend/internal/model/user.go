package model

import "time"

// User 用户账号。对齐 Java entity/Users.java + SQL users 表。
type User struct {
	BaseModel
	Username     string     `gorm:"column:username;size:50;not null;uniqueIndex:uk_username" json:"username"`
	PasswordHash string     `gorm:"column:password_hash;size:255;not null" json:"-"`
	Email        *string    `gorm:"column:email;size:100;uniqueIndex:uk_email" json:"email,omitempty"`
	Phone        *string    `gorm:"column:phone;size:20;uniqueIndex:uk_phone" json:"phone,omitempty"`
	AvatarURL    *string    `gorm:"column:avatar_url;size:255" json:"avatarUrl,omitempty"`
	Status       int8       `gorm:"column:status;not null;default:1" json:"status"` // 1正常 0封禁
	LastLoginAt  *time.Time `gorm:"column:last_login_at" json:"lastLoginAt,omitempty"`
}

func (User) TableName() string { return "users" }

// UserProfile 用户扩展资料 1:1。对齐 SQL user_profiles 表。
type UserProfile struct {
	BaseModel
	UserID      int64  `gorm:"column:user_id;not null;uniqueIndex:uk_user_id" json:"userId"`
	DisplayName string `gorm:"column:display_name;size:50" json:"displayName"`
	Signature   string `gorm:"column:signature;size:200" json:"signature"`
	Gender      *int8  `gorm:"column:gender" json:"gender,omitempty"` // 1男 2女 0未知
	Level       int    `gorm:"column:level;not null;default:1" json:"level"`
	Exp         int    `gorm:"column:exp;not null;default:0" json:"exp"`
	WinCount    int    `gorm:"column:win_count;not null;default:0" json:"winCount"`
	LoseCount   int    `gorm:"column:lose_count;not null;default:0" json:"loseCount"`
	DrawCount   int    `gorm:"column:draw_count;not null;default:0" json:"drawCount"`
	Money       int64  `gorm:"column:money;not null;default:0" json:"money"`
}

func (UserProfile) TableName() string { return "user_profiles" }

// Friendship 好友关系。对齐 SQL friendships 表。
type Friendship struct {
	BaseModel
	UserID     int64  `gorm:"column:user_id;not null;uniqueIndex:uk_user_friend,priority:1" json:"userId"`
	FriendID   int64  `gorm:"column:friend_id;not null;uniqueIndex:uk_user_friend,priority:2" json:"friendId"`
	Status     int8   `gorm:"column:status;not null;default:1" json:"status"` // 1好友 0待同意 2拉黑
	RemarkName string `gorm:"column:remark_name;size:50" json:"remarkName,omitempty"`
}

func (Friendship) TableName() string { return "friendships" }
