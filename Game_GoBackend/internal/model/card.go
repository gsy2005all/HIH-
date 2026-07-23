package model

import "gorm.io/datatypes"

// CardDept 卡牌部门字典。对齐 SQL card_depts 表。
type CardDept struct {
	BaseModel
	DeptCode     string `gorm:"column:dept_code;size:20;not null;uniqueIndex:uk_dept_code" json:"deptCode"`
	DeptName     string `gorm:"column:dept_name;size:50;not null" json:"deptName"`
	DeptCategory string `gorm:"column:dept_category;size:20;not null" json:"deptCategory"` // sales/purchase/public/neutral
	SortNo       int    `gorm:"column:sort_no;not null;default:0" json:"sortNo"`
	Status       int8   `gorm:"column:status;not null;default:1" json:"status"`
}

func (CardDept) TableName() string { return "card_depts" }

// Card 卡牌基础信息。对齐 SQL cards 表。
type Card struct {
	BaseModel
	CardCode           string `gorm:"column:card_code;size:20;not null;uniqueIndex:uk_card_code" json:"cardCode"`
	CardName           string `gorm:"column:card_name;size:50;not null" json:"cardName"`
	DeptID             int64  `gorm:"column:dept_id;not null;index:idx_dept_type_cost,priority:1" json:"deptId"`
	DeptType           string `gorm:"column:dept_type;size:20;not null;index:idx_dept_type_cost,priority:2" json:"deptType"`
	Cost               int8   `gorm:"column:cost;not null;index:idx_dept_type_cost,priority:3" json:"cost"`
	CardType           string `gorm:"column:card_type;size:20;not null" json:"cardType"` // attack/defend/draw/consume
	ConfidenceChange   int    `gorm:"column:confidence_change;not null;default:0" json:"confidenceChange"`
	SatisfactionChange int    `gorm:"column:satisfaction_change;not null;default:0" json:"satisfactionChange"`
	RageChange         int    `gorm:"column:rage_change;not null;default:0" json:"rageChange"`
	ShieldChange       int    `gorm:"column:shield_change;not null;default:0" json:"shieldChange"`
	Description        string `gorm:"column:description;size:500;not null" json:"description"`
	ImageURL           string `gorm:"column:image_url;size:255" json:"imageUrl,omitempty"`
	ComboCardID        *int64 `gorm:"column:combo_card_id" json:"comboCardId,omitempty"`
	IsUnique           int8   `gorm:"column:is_unique;not null;default:0" json:"isUnique"`
	Status             int8   `gorm:"column:status;not null;default:1" json:"status"`
}

func (Card) TableName() string { return "cards" }

// CardEffect 卡牌复杂效果(1卡N效果)。对齐 SQL card_effects 表。
type CardEffect struct {
	BaseModel
	CardID         int64          `gorm:"column:card_id;not null;index:idx_card_id" json:"cardId"`
	EffectOrder    int            `gorm:"column:effect_order;not null;default:1" json:"effectOrder"`
	EffectScope    string         `gorm:"column:effect_scope;size:20;not null" json:"effectScope"` // self/ally/enemy/all
	EffectType     string         `gorm:"column:effect_type;size:30;not null" json:"effectType"`   // immediate/next_round/duration/passive
	DurationRounds int            `gorm:"column:duration_rounds;not null;default:0" json:"durationRounds"`
	Value          int            `gorm:"column:value;not null;default:0" json:"value"`
	TargetRule     string         `gorm:"column:target_rule;size:50" json:"targetRule,omitempty"`
	ExtraData      datatypes.JSON `gorm:"column:extra_data;type:text" json:"extraData,omitempty"`
}

func (CardEffect) TableName() string { return "card_effects" }

// CardComboRule 卡牌连携规则。对齐 SQL card_combo_rules 表。
type CardComboRule struct {
	BaseModel
	CardID      int64  `gorm:"column:card_id;not null;index:idx_card_combo,priority:1" json:"cardId"`
	ComboCardID int64  `gorm:"column:combo_card_id;not null;index:idx_card_combo,priority:2" json:"comboCardId"`
	ComboName   string `gorm:"column:combo_name;size:50;not null" json:"comboName"`
	EffectDesc  string `gorm:"column:effect_desc;size:500;not null" json:"effectDesc"`
	BonusType   string `gorm:"column:bonus_type;size:30;not null" json:"bonusType"` // double/shield_bonus/extra_draw
	BonusValue  int    `gorm:"column:bonus_value;not null;default:0" json:"bonusValue"`
	Status      int8   `gorm:"column:status;not null;default:1" json:"status"`
}

func (CardComboRule) TableName() string { return "card_combo_rules" }
