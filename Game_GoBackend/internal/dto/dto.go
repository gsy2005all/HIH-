// Package dto 定义请求/响应结构体, 1:1 对齐 Java wa-demo-service 的 dto/req 与 dto/resp。
package dto

import "time"

// ============ Auth ============

// LoginReq 对齐 Java LoginReq record。
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterReq 对齐 Java RegisterReq record。username 正则 ^[A-Za-z0-9_]{4,50}$(允许下划线), password 8-64。
// "username_valid" 是在 router 中注册的自定义校验器(字母数字+下划线), 对齐 Java 原正则。
type RegisterReq struct {
	Username string `json:"username" binding:"required,min=4,max=50,username_valid"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

// RefreshTokenReq 对齐 Java RefreshTokenReq record。
type RefreshTokenReq struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// AuthResp 对齐 Java AuthResp record。
type AuthResp struct {
	Token        string      `json:"token"`
	RefreshToken string      `json:"refreshToken"`
	User         UserSummary `json:"user"`
}

// UserSummary 对齐 Java AuthResp.UserSummary。
type UserSummary struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
}

// UserMeResp 对齐 Java UserMeResp record。
type UserMeResp struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Level       int    `json:"level"`
	Exp         int    `json:"exp"`
	WinCount    int    `json:"winCount"`
	LoseCount   int    `json:"loseCount"`
	DrawCount   int    `json:"drawCount"`
	Money       int64  `json:"money"`
}

// ============ User ============

// UpdateProfileReq 对齐 Java UpdateProfileReq record。
type UpdateProfileReq struct {
	DisplayName *string `json:"displayName" binding:"omitempty,max=50"`
	Signature   *string `json:"signature" binding:"omitempty,max=200"`
	Gender      *int8   `json:"gender"`
	AvatarURL   *string `json:"avatarUrl" binding:"omitempty,max=255"`
	Email       *string `json:"email" binding:"omitempty,max=100"`
	Phone       *string `json:"phone" binding:"omitempty,max=20"`
}

// UserProfileResp 对齐 Java UserProfileResp record。
type UserProfileResp struct {
	UserID      int64  `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Signature   string `json:"signature"`
	Gender      *int8  `json:"gender"`
	AvatarURL   string `json:"avatarUrl"`
	Level       int    `json:"level"`
	Exp         int    `json:"exp"`
	WinCount    int    `json:"winCount"`
	LoseCount   int    `json:"loseCount"`
	DrawCount   int    `json:"drawCount"`
	Money       int64  `json:"money"`
}

// UserStatsResp 对齐 Java UserStatsResp record。
type UserStatsResp struct {
	UserID       int64  `json:"userId"`
	Username     string `json:"username"`
	Level        int    `json:"level"`
	Exp          int    `json:"exp"`
	WinCount     int    `json:"winCount"`
	LoseCount    int    `json:"loseCount"`
	DrawCount    int    `json:"drawCount"`
	TotalMatches int    `json:"totalMatches"`
	WinRate      int    `json:"winRate"` // 百分比 0-100
}

// ============ Friend ============

// FriendRequestReq 对齐 Java FriendRequestReq record。
type FriendRequestReq struct {
	FriendID int64 `json:"friendId" binding:"required"`
}

// FriendRemarkReq 对齐 Java FriendRemarkReq record (可选 body)。
type FriendRemarkReq struct {
	RemarkName *string `json:"remarkName" binding:"omitempty,max=50"`
}

// FriendResp 对齐 Java FriendResp record。
type FriendResp struct {
	ID           int64  `json:"id"`
	UserID       int64  `json:"userId"`
	FriendID     int64  `json:"friendId"`
	Status       int8   `json:"status"`
	RemarkName   string `json:"remarkName"`
	Username     string `json:"username"`
	DisplayName  string `json:"displayName"`
	AvatarURL    string `json:"avatarUrl"`
	OnlineStatus int8   `json:"onlineStatus"`
	// 友方用户(便于前端显示): 当前 user 的对端用户 id。
	FriendUserID int64     `json:"friendUserId,omitempty"`
	CreatedAt    time.Time `json:"createdAt,omitempty"`
}

// ============ Room ============

// RoomInviteReq 对齐 Java RoomInviteReq record。
type RoomInviteReq struct {
	FriendID int64 `json:"friendId" binding:"required"`
}

// ============ Task / Achievement ============

// TaskResp 对齐 Java TaskResp record。
type TaskResp struct {
	ID             int64  `json:"id"`
	TaskCode       string `json:"taskCode"`
	TaskName       string `json:"taskName"`
	TaskType       string `json:"taskType"`
	Description    string `json:"description"`
	ConditionType  string `json:"conditionType"`
	ConditionValue string `json:"conditionValue"`
	RewardType     string `json:"rewardType"`
	RewardValue    string `json:"rewardValue"`
	TargetCount    int    `json:"targetCount"`
	SortNo         int    `json:"sortNo"`
	Status         int8   `json:"status"`
}

// AchievementResp 对齐 Java AchievementResp record。
type AchievementResp struct {
	ID              int64  `json:"id"`
	AchievementCode string `json:"achievementCode"`
	AchievementName string `json:"achievementName"`
	Category        string `json:"category"`
	Description     string `json:"description"`
	ConditionType   string `json:"conditionType"`
	ConditionValue  string `json:"conditionValue"`
	RewardType      string `json:"rewardType"`
	RewardValue     string `json:"rewardValue"`
	SortNo          int    `json:"sortNo"`
	Status          int8   `json:"status"`
}

// UserAchievementResp 对齐 Java UserAchievementResp record。
type UserAchievementResp struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"userId"`
	AchievementID   int64      `json:"achievementId"`
	AchievementCode string     `json:"achievementCode"`
	AchievementName string     `json:"achievementName"`
	ProgressValue   int        `json:"progressValue"`
	UnlockStatus    int8       `json:"unlockStatus"`
	UnlockedAt      *time.Time `json:"unlockedAt,omitempty"`
	ClaimedStatus   int8       `json:"claimedStatus"`
	ClaimedAt       *time.Time `json:"claimedAt,omitempty"`
}

// ============ Customer ============

// CustomerInfoResp 对齐 Java CustomerInfoResp record。
type CustomerInfoResp struct {
	CustomerTypeID int64  `json:"customerTypeId"`
	CustomerCode   string `json:"customerCode"`
	CustomerName   string `json:"customerName"`
	Description    string `json:"description"`
	EffectType     string `json:"effectType"`
	EffectValue    int    `json:"effectValue"`
	TriggerChance  int    `json:"triggerChance"`
	Status         int8   `json:"status"`
}
