package model

import (
	"time"

	"gorm.io/datatypes"
)

// SystemConfig 系统全局配置 key/value。对齐 SQL system_configs 表。
type SystemConfig struct {
	BaseModel
	ConfigKey   string `gorm:"column:config_key;size:100;not null;uniqueIndex:uk_config_key" json:"configKey"`
	ConfigValue string `gorm:"column:config_value;size:1000;not null" json:"configValue"`
	ConfigType  string `gorm:"column:config_type;size:20;not null" json:"configType"` // string/number/json/boolean
	Description string `gorm:"column:description;size:255" json:"description,omitempty"`
	Status      int8   `gorm:"column:status;not null;default:1" json:"status"`
}

func (SystemConfig) TableName() string { return "system_configs" }

// BossConfig BOSS 模板配置。对齐 SQL boss_configs 表。
type BossConfig struct {
	BaseModel
	BossCode                  string         `gorm:"column:boss_code;size:20;not null;uniqueIndex:uk_boss_code" json:"bossCode"`
	BossName                  string         `gorm:"column:boss_name;size:50;not null" json:"bossName"`
	Description               string         `gorm:"column:description;size:500" json:"description,omitempty"`
	BaseSatisfactionTargetMin int            `gorm:"column:base_satisfaction_target_min;not null;default:80" json:"baseSatisfactionTargetMin"`
	BaseSatisfactionTargetMax int            `gorm:"column:base_satisfaction_target_max;not null;default:150" json:"baseSatisfactionTargetMax"`
	InitialSatisfaction       int            `gorm:"column:initial_satisfaction;not null;default:0" json:"initialSatisfaction"`
	InitialRage               int            `gorm:"column:initial_rage;not null;default:0" json:"initialRage"`
	BossType                  string         `gorm:"column:boss_type;size:20;not null;default:normal" json:"bossType"` // normal/elite/final
	PortraitURL               string         `gorm:"column:portrait_url;size:255" json:"portraitUrl,omitempty"`
	EffectData                datatypes.JSON `gorm:"column:effect_data;type:text" json:"effectData,omitempty"`
	Status                    int8           `gorm:"column:status;not null;default:1" json:"status"`
}

func (BossConfig) TableName() string { return "boss_configs" }

// Bully 欺凌者/小怪配置。Java entity Bullies.java(SQL 中无对应表, 由实体补齐)。
type Bully struct {
	BaseModel
	BullyCode    string         `gorm:"column:bully_code;size:20;not null;uniqueIndex:uk_bully_code" json:"bullyCode"`
	BullyName    string         `gorm:"column:bully_name;size:50;not null" json:"bullyName"`
	Description  string         `gorm:"column:description;size:500" json:"description,omitempty"`
	HP           int            `gorm:"column:hp;not null;default:0" json:"hp"`
	AttackPower  int            `gorm:"column:attack_power;not null;default:0" json:"attackPower"`
	DefenseValue int            `gorm:"column:defense_value;not null;default:0" json:"defenseValue"`
	SpeedValue   int            `gorm:"column:speed_value;not null;default:0" json:"speedValue"`
	RageValue    int            `gorm:"column:rage_value;not null;default:0" json:"rageValue"`
	SkillData    datatypes.JSON `gorm:"column:skill_data;type:text" json:"skillData,omitempty"`
	Status       int8           `gorm:"column:status;not null;default:1" json:"status"`
}

func (Bully) TableName() string { return "bullies" }

// CustomerType 游戏内顾客(NPC)类型。Java entity CustomerTypes.java(实体补齐)。
// 对应 /api/customers 接口。
type CustomerType struct {
	BaseModel
	CustomerCode  string `gorm:"column:customer_code;size:30;not null;uniqueIndex:uk_customer_code" json:"customerCode"`
	CustomerName  string `gorm:"column:customer_name;size:50;not null" json:"customerName"`
	Description   string `gorm:"column:description;size:500" json:"description,omitempty"`
	EffectType    string `gorm:"column:effect_type;size:30" json:"effectType,omitempty"`
	EffectValue   int    `gorm:"column:effect_value;not null;default:0" json:"effectValue"`
	TriggerChance int    `gorm:"column:trigger_chance;not null;default:0" json:"triggerChance"`
	SortNo        int    `gorm:"column:sort_no;not null;default:0" json:"sortNo"`
	Status        int8   `gorm:"column:status;not null;default:1" json:"status"`
}

func (CustomerType) TableName() string { return "customer_types" }

// Task 任务/日常。Java entity Tasks.java(实体补齐)。
type Task struct {
	BaseModel
	TaskCode       string `gorm:"column:task_code;size:30;not null;uniqueIndex:uk_task_code" json:"taskCode"`
	TaskName       string `gorm:"column:task_name;size:50;not null" json:"taskName"`
	TaskType       string `gorm:"column:task_type;size:20;not null" json:"taskType"`
	Description    string `gorm:"column:description;size:500;not null" json:"description"`
	ConditionType  string `gorm:"column:condition_type;size:30;not null" json:"conditionType"`
	ConditionValue string `gorm:"column:condition_value;type:text;not null" json:"conditionValue"`
	RewardType     string `gorm:"column:reward_type;size:30" json:"rewardType,omitempty"`
	RewardValue    string `gorm:"column:reward_value;type:text" json:"rewardValue,omitempty"`
	TargetCount    int    `gorm:"column:target_count;not null;default:1" json:"targetCount"`
	SortNo         int    `gorm:"column:sort_no;not null;default:0" json:"sortNo"`
	Status         int8   `gorm:"column:status;not null;default:1" json:"status"`
}

func (Task) TableName() string { return "tasks" }

// AchievementDef 成就定义。对齐 SQL achievement_defs 表。
type AchievementDef struct {
	BaseModel
	AchievementCode string         `gorm:"column:achievement_code;size:30;not null;uniqueIndex:uk_achievement_code" json:"achievementCode"`
	AchievementName string         `gorm:"column:achievement_name;size:50;not null" json:"achievementName"`
	Category        string         `gorm:"column:category;size:20;not null" json:"category"` // battle/growth/social/hidden
	Description     string         `gorm:"column:description;size:500;not null" json:"description"`
	ConditionType   string         `gorm:"column:condition_type;size:30;not null" json:"conditionType"`
	ConditionValue  datatypes.JSON `gorm:"column:condition_value;type:text;not null" json:"conditionValue"`
	RewardType      string         `gorm:"column:reward_type;size:30" json:"rewardType,omitempty"`
	RewardValue     datatypes.JSON `gorm:"column:reward_value;type:text" json:"rewardValue,omitempty"`
	SortNo          int            `gorm:"column:sort_no;not null;default:0" json:"sortNo"`
	Status          int8           `gorm:"column:status;not null;default:1" json:"status"`
}

func (AchievementDef) TableName() string { return "achievement_defs" }

// UserAchievement 用户成就进度。对齐 SQL user_achievements 表。
type UserAchievement struct {
	BaseModel
	UserID        int64      `gorm:"column:user_id;not null;uniqueIndex:uk_user_achievement,priority:1" json:"userId"`
	AchievementID int64      `gorm:"column:achievement_id;not null;uniqueIndex:uk_user_achievement,priority:2" json:"achievementId"`
	ProgressValue int        `gorm:"column:progress_value;not null;default:0" json:"progressValue"`
	UnlockStatus  int8       `gorm:"column:unlock_status;not null;default:0" json:"unlockStatus"` // 1已解锁 0未解锁
	UnlockedAt    *time.Time `gorm:"column:unlocked_at" json:"unlockedAt,omitempty"`
	ClaimedStatus int8       `gorm:"column:claimed_status;not null;default:0" json:"claimedStatus"`
	ClaimedAt     *time.Time `gorm:"column:claimed_at" json:"claimedAt,omitempty"`
}

func (UserAchievement) TableName() string { return "user_achievements" }

// UserCardPool 用户拥有/解锁卡牌。对齐 SQL user_card_pools 表。
type UserCardPool struct {
	BaseModel
	UserID         int64 `gorm:"column:user_id;not null;uniqueIndex:uk_user_card,priority:1" json:"userId"`
	CardID         int64 `gorm:"column:card_id;not null;uniqueIndex:uk_user_card,priority:2" json:"cardId"`
	OwnedCount     int   `gorm:"column:owned_count;not null;default:0" json:"ownedCount"`
	UnlockedStatus int8  `gorm:"column:unlocked_status;not null;default:1" json:"unlockedStatus"`
	Level          int   `gorm:"column:level;not null;default:1" json:"level"`
}

func (UserCardPool) TableName() string { return "user_card_pools" }
