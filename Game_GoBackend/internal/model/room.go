package model

import (
	"time"

	"gorm.io/datatypes"
)

// GameRoom 组队房间。对齐 SQL game_rooms 表。
// 与 matches 存在循环外键: game_rooms.match_id -> matches.id, matches.room_id -> game_rooms.id。
type GameRoom struct {
	BaseModel
	RoomCode    string     `gorm:"column:room_code;size:10;not null;uniqueIndex:uk_room_code" json:"roomCode"`
	HostUserID  int64      `gorm:"column:host_user_id;not null" json:"hostUserId"`
	Status      int8       `gorm:"column:status;not null;default:0" json:"status"` // 0等待 1准备 2对战中 3结束
	PlayerCount int        `gorm:"column:player_count;not null;default:0" json:"playerCount"`
	MaxPlayers  int        `gorm:"column:max_players;not null;default:2" json:"maxPlayers"`
	MatchID     *int64     `gorm:"column:match_id" json:"matchId,omitempty"`
	ClosedAt    *time.Time `gorm:"column:closed_at" json:"closedAt,omitempty"`
}

func (GameRoom) TableName() string { return "game_rooms" }

// RoomMember 房间成员及准备状态。对齐 SQL room_members 表。
type RoomMember struct {
	BaseModel
	RoomID       int64      `gorm:"column:room_id;not null;uniqueIndex:uk_room_user,priority:1;uniqueIndex:uk_room_seat,priority:1" json:"roomId"`
	UserID       int64      `gorm:"column:user_id;not null;uniqueIndex:uk_room_user,priority:2" json:"userId"`
	SeatNo       int8       `gorm:"column:seat_no;not null;uniqueIndex:uk_room_seat,priority:2" json:"seatNo"` // 1或2
	DeptType     string     `gorm:"column:dept_type;size:20" json:"deptType,omitempty"`                        // sales/purchase
	ReadyStatus  int8       `gorm:"column:ready_status;not null;default:0" json:"readyStatus"`                 // 1已准备 0未准备
	OnlineStatus int8       `gorm:"column:online_status;not null;default:1" json:"onlineStatus"`
	JoinedAt     time.Time  `gorm:"column:joined_at;not null;default:CURRENT_TIMESTAMP" json:"joinedAt"`
	LeftAt       *time.Time `gorm:"column:left_at" json:"leftAt,omitempty"`
}

func (RoomMember) TableName() string { return "room_members" }

// RoomInvite 房间邀请。Java entity RoomInvites.java(实体补齐)。
type RoomInvite struct {
	BaseModel
	FromUserID  int64      `gorm:"column:from_user_id;not null" json:"fromUserId"`
	ToUserID    int64      `gorm:"column:to_user_id;not null" json:"toUserId"`
	RoomID      *int64     `gorm:"column:room_id" json:"roomId,omitempty"`
	Status      int8       `gorm:"column:status;not null;default:0" json:"status"` // 0待响应 1已接受 2已拒绝 3已超时
	RespondedAt *time.Time `gorm:"column:responded_at" json:"respondedAt,omitempty"`
	ExpiredAt   *time.Time `gorm:"column:expired_at" json:"expiredAt,omitempty"`
}

func (RoomInvite) TableName() string { return "room_invites" }

// Match 对局主记录。对齐 SQL matches 表。
type Match struct {
	BaseModel
	MatchCode               string     `gorm:"column:match_code;size:32;not null;uniqueIndex:uk_match_code" json:"matchCode"`
	RoomID                  *int64     `gorm:"column:room_id;index:idx_room_time,priority:1" json:"roomId,omitempty"`
	BossName                string     `gorm:"column:boss_name;size:50;not null" json:"bossName"`
	BossSatisfactionTarget  int        `gorm:"column:boss_satisfaction_target;not null" json:"bossSatisfactionTarget"`
	BossInitialSatisfaction int        `gorm:"column:boss_initial_satisfaction;not null;default:0" json:"bossInitialSatisfaction"`
	BossFinalSatisfaction   int        `gorm:"column:boss_final_satisfaction;not null;default:0" json:"bossFinalSatisfaction"`
	WinnerType              int8       `gorm:"column:winner_type;not null;default:0" json:"winnerType"` // 0未结束 1玩家胜 2玩家负 3异常中断
	DurationSeconds         int        `gorm:"column:duration_seconds;not null;default:0" json:"durationSeconds"`
	StartedAt               time.Time  `gorm:"column:started_at;not null;default:CURRENT_TIMESTAMP;index:idx_room_time,priority:2" json:"startedAt"`
	EndedAt                 *time.Time `gorm:"column:ended_at" json:"endedAt,omitempty"`
}

func (Match) TableName() string { return "matches" }

// MatchPlayer 每个玩家对局结果。对齐 SQL match_players 表。
type MatchPlayer struct {
	BaseModel
	MatchID           int64  `gorm:"column:match_id;not null;index:idx_match_user,priority:1" json:"matchId"`
	UserID            int64  `gorm:"column:user_id;not null;index:idx_match_user,priority:2" json:"userId"`
	SeatNo            int8   `gorm:"column:seat_no;not null" json:"seatNo"`
	DeptType          string `gorm:"column:dept_type;size:20;not null" json:"deptType"`
	InitialConfidence int    `gorm:"column:initial_confidence;not null" json:"initialConfidence"`
	FinalConfidence   int    `gorm:"column:final_confidence;not null" json:"finalConfidence"`
	InitialFunds      int    `gorm:"column:initial_funds;not null;default:3" json:"initialFunds"`
	TotalFundsUsed    int    `gorm:"column:total_funds_used;not null;default:0" json:"totalFundsUsed"`
	CardsPlayedCount  int    `gorm:"column:cards_played_count;not null;default:0" json:"cardsPlayedCount"`
	DamageDealt       int    `gorm:"column:damage_dealt;not null;default:0" json:"damageDealt"`
	DamageTaken       int    `gorm:"column:damage_taken;not null;default:0" json:"damageTaken"`
	ResultType        int8   `gorm:"column:result_type;not null;default:0" json:"resultType"` // 0未结算 1胜 2负 3逃跑
}

func (MatchPlayer) TableName() string { return "match_players" }

// MatchRound 每回合进度。对齐 SQL match_rounds 表。
type MatchRound struct {
	BaseModel
	MatchID           int64      `gorm:"column:match_id;not null;index:idx_match_round,priority:1" json:"matchId"`
	RoundNo           int        `gorm:"column:round_no;not null;index:idx_match_round,priority:2" json:"roundNo"`
	RoundStatus       int8       `gorm:"column:round_status;not null;default:0" json:"roundStatus"` // 0进行中 1已结束
	BossRageValue     int        `gorm:"column:boss_rage_value;not null;default:0" json:"bossRageValue"`
	SatisfactionDelta int        `gorm:"column:satisfaction_delta;not null;default:0" json:"satisfactionDelta"`
	FundsPerPlayer    int        `gorm:"column:funds_per_player;not null;default:3" json:"fundsPerPlayer"`
	StartedAt         time.Time  `gorm:"column:started_at;not null;default:CURRENT_TIMESTAMP" json:"startedAt"`
	EndedAt           *time.Time `gorm:"column:ended_at" json:"endedAt,omitempty"`
}

func (MatchRound) TableName() string { return "match_rounds" }

// MatchAction 每个动作日志(play-by-play)。对齐 SQL match_actions 表。
type MatchAction struct {
	ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	MatchID      int64          `gorm:"column:match_id;not null;index:idx_match_round_actor,priority:1" json:"matchId"`
	RoundID      *int64         `gorm:"column:round_id;index:idx_match_round_actor,priority:2" json:"roundId,omitempty"`
	ActorType    string         `gorm:"column:actor_type;size:20;not null" json:"actorType"` // player/boss/system
	ActorUserID  *int64         `gorm:"column:actor_user_id;index:idx_match_round_actor,priority:3" json:"actorUserId,omitempty"`
	ActionType   string         `gorm:"column:action_type;size:30;not null" json:"actionType"` // play_card/discard/boss_attack
	CardID       *int64         `gorm:"column:card_id" json:"cardId,omitempty"`
	TargetUserID *int64         `gorm:"column:target_user_id" json:"targetUserId,omitempty"`
	BeforeValue  *int           `gorm:"column:before_value" json:"beforeValue,omitempty"`
	AfterValue   *int           `gorm:"column:after_value" json:"afterValue,omitempty"`
	DeltaValue   *int           `gorm:"column:delta_value" json:"deltaValue,omitempty"`
	ExtraData    datatypes.JSON `gorm:"column:extra_data;type:text" json:"extraData,omitempty"`
	CreatedAt    time.Time      `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP" json:"createdAt"`
}

func (MatchAction) TableName() string { return "match_actions" }

// MatchReplay 回放索引。对齐 SQL match_replays 表。
type MatchReplay struct {
	BaseModel
	MatchID    int64  `gorm:"column:match_id;not null;uniqueIndex:uk_match_replay" json:"matchId"`
	ReplayType string `gorm:"column:replay_type;size:20;not null" json:"replayType"` // local/cloud
	ReplayURL  string `gorm:"column:replay_url;size:255" json:"replayUrl,omitempty"`
	ReplayHash string `gorm:"column:replay_hash;size:64" json:"replayHash,omitempty"`
	DataSize   int    `gorm:"column:data_size;not null;default:0" json:"dataSize"`
	Version    string `gorm:"column:version;size:20;not null;default:1.0" json:"version"`
}

func (MatchReplay) TableName() string { return "match_replays" }
