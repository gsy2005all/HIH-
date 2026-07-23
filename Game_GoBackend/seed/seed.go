// Package seed 初始化静态游戏数据(部门/卡牌/BOSS/任务/成就/顾客/系统配置)。
// 数据源自 xiaota_schema_commented.sql 的 INSERT 段落, 并修复了原 seed 中
// 卡牌引用未建立部门的问题: 统一归一化为 sales/purchase/public/neutral 四类。
package seed

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/shturl/wa-gobackend/internal/model"
	"golang.org/x/exp/slog"
	"gorm.io/gorm"
)

var log = slog.With("component", "seed")

// Run 幂等执行: 仅在各表为空时插入初始数据, 避免重复。
func Run(db *gorm.DB) error {
	if err := seedSystemConfigs(db); err != nil {
		return fmt.Errorf("system_configs: %w", err)
	}
	if err := seedCardDepts(db); err != nil {
		return fmt.Errorf("card_depts: %w", err)
	}
	if err := seedCards(db); err != nil {
		return fmt.Errorf("cards: %w", err)
	}
	if err := seedBossConfigs(db); err != nil {
		return fmt.Errorf("boss_configs: %w", err)
	}
	if err := seedCustomerTypes(db); err != nil {
		return fmt.Errorf("customer_types: %w", err)
	}
	if err := seedTasks(db); err != nil {
		return fmt.Errorf("tasks: %w", err)
	}
	if err := seedAchievements(db); err != nil {
		return fmt.Errorf("achievement_defs: %w", err)
	}
	log.Info("seed complete")
	return nil
}

// isEmpty 检查表是否为空(用于幂等判定)。
func isEmpty[T any](db *gorm.DB, model T) bool {
	var count int64
	db.Model(model).Count(&count)
	return count == 0
}

func seedSystemConfigs(db *gorm.DB) error {
	if !isEmpty(db, &model.SystemConfig{}) {
		return nil
	}
	rows := []model.SystemConfig{
		{ConfigKey: "boss.satisfaction.min", ConfigValue: "80", ConfigType: "number", Description: "BOSS胜利满意度下限"},
		{ConfigKey: "boss.satisfaction.max", ConfigValue: "150", ConfigType: "number", Description: "BOSS胜利满意度上限"},
		{ConfigKey: "player.fundsPerRound", ConfigValue: "3", ConfigType: "number", Description: "玩家每回合资金"},
	}
	return db.Create(&rows).Error
}

func seedCardDepts(db *gorm.DB) error {
	if !isEmpty(db, &model.CardDept{}) {
		return nil
	}
	// 归一化为设计文档 §11 的四大部门。
	rows := []model.CardDept{
		{DeptCode: "DEPT_SALES", DeptName: "销售部", DeptCategory: "sales", SortNo: 1},
		{DeptCode: "DEPT_PURCHASE", DeptName: "采购部", DeptCategory: "purchase", SortNo: 2},
		{DeptCode: "DEPT_PUBLIC", DeptName: "公共部", DeptCategory: "public", SortNo: 3},
		{DeptCode: "DEPT_NEUTRAL", DeptName: "路人/中立", DeptCategory: "neutral", SortNo: 4},
	}
	return db.Create(&rows).Error
}

func seedCards(db *gorm.DB) error {
	if !isEmpty(db, &model.Card{}) {
		return nil
	}
	// 先取出部门 id 映射。
	deptID, err := loadDeptIDByCode(db)
	if err != nil {
		return err
	}
	// 卡牌样本(节选自 Game_Rules_Adjusted-v2.md 销售部/采购部 + 部分公共卡)。
	// deptType 归一化到 sales/purchase/public/neutral, dept_id 取对应部门。
	rows := []cardSeed{
		// 销售部 S-01..S-06
		{Code: "S-01", Name: "产品推介", Dept: "sales", Cost: 1, Type: "attack", Sat: 5, Desc: "对BOSS造成5点满意度"},
		{Code: "S-02", Name: "客户回访", Dept: "sales", Cost: 1, Type: "attack", Sat: 6, Desc: "对BOSS造成6点满意度"},
		{Code: "S-03", Name: "促销活动", Dept: "sales", Cost: 2, Type: "attack", Sat: 12, Desc: "对BOSS造成12点满意度"},
		{Code: "S-04", Name: "市场调研", Dept: "sales", Cost: 1, Type: "draw", Desc: "抽1张牌"},
		{Code: "S-05", Name: "品牌建设", Dept: "sales", Cost: 2, Type: "defend", Conf: 3, Desc: "自身+3信心"},
		{Code: "S-06", Name: "大客户签约", Dept: "sales", Cost: 3, Type: "attack", Sat: 20, Desc: "对BOSS造成20点满意度"},
		// 采购部 P-01..P-04
		{Code: "P-01", Name: "供应商谈判", Dept: "purchase", Cost: 1, Type: "consume", Rage: -4, Desc: "BOSS怒气-4"},
		{Code: "P-02", Name: "成本控制", Dept: "purchase", Cost: 1, Type: "defend", Shield: 3, Desc: "获得3点护盾"},
		{Code: "P-03", Name: "质量检验", Dept: "purchase", Cost: 2, Type: "consume", Rage: -8, Desc: "BOSS怒气-8"},
		{Code: "P-04", Name: "战略采购", Dept: "purchase", Cost: 3, Type: "consume", Rage: -15, Desc: "BOSS怒气-15"},
		// 公共部 O-01..O-03
		{Code: "O-01", Name: "团队协作", Dept: "public", Cost: 1, Type: "draw", Desc: "双方各抽1张牌"},
		{Code: "O-02", Name: "资源调度", Dept: "public", Cost: 2, Type: "defend", Shield: 2, Desc: "友方+2护盾"},
		{Code: "O-03", Name: "信息共享", Dept: "public", Cost: 0, Type: "draw", Desc: "查看BOSS下回合意图"},
		// 中立 L-01..L-02
		{Code: "L-01", Name: "路人帮忙", Dept: "neutral", Cost: 1, Type: "attack", Sat: 3, Desc: "对BOSS造成3点满意度"},
		{Code: "L-02", Name: "临时工", Dept: "neutral", Cost: 0, Type: "defend", Shield: 1, Desc: "获得1点护盾"},
	}
	cards := make([]model.Card, 0, len(rows))
	for _, r := range rows {
		id, ok := deptID[r.Dept]
		if !ok {
			return fmt.Errorf("dept not found for category %q", r.Dept)
		}
		cards = append(cards, model.Card{
			CardCode: r.Code, CardName: r.Name, DeptID: id, DeptType: r.Dept,
			Cost: int8(r.Cost), CardType: r.Type,
			ConfidenceChange: r.Conf, SatisfactionChange: r.Sat, RageChange: r.Rage, ShieldChange: r.Shield,
			Description: r.Desc, Status: 1,
		})
	}
	return db.Create(&cards).Error
}

type cardSeed struct {
	Code   string
	Name   string
	Dept   string
	Cost   int
	Type   string
	Conf   int
	Sat    int
	Rage   int
	Shield int
	Desc   string
}

func loadDeptIDByCode(db *gorm.DB) (map[string]int64, error) {
	var depts []model.CardDept
	if err := db.Find(&depts).Error; err != nil {
		return nil, err
	}
	m := make(map[string]int64, len(depts))
	for _, d := range depts {
		m[d.DeptCategory] = d.ID
	}
	return m, nil
}

func seedBossConfigs(db *gorm.DB) error {
	if !isEmpty(db, &model.BossConfig{}) {
		return nil
	}
	effect, _ := json.Marshal(map[string]any{"ragePerRound": []int{5, 5, 6, 7, 8}})
	rows := []model.BossConfig{
		{BossCode: "BOSS_01", BossName: "刁钻客户", Description: "普通难度的外贸客户", BossType: "normal", BaseSatisfactionTargetMin: 80, BaseSatisfactionTargetMax: 100, InitialSatisfaction: 0, InitialRage: 0, EffectData: effect},
		{BossCode: "BOSS_02", BossName: "严苛采购商", Description: "精英难度的采购商", BossType: "elite", BaseSatisfactionTargetMin: 100, BaseSatisfactionTargetMax: 130, InitialSatisfaction: 0, InitialRage: 0, EffectData: effect},
		{BossCode: "BOSS_03", BossName: "外贸大鳄", Description: "最终BOSS", BossType: "final", BaseSatisfactionTargetMin: 120, BaseSatisfactionTargetMax: 150, InitialSatisfaction: 0, InitialRage: 5, EffectData: effect},
	}
	return db.Create(&rows).Error
}

func seedCustomerTypes(db *gorm.DB) error {
	if !isEmpty(db, &model.CustomerType{}) {
		return nil
	}
	rows := []model.CustomerType{
		{CustomerCode: "CUS_NORMAL", CustomerName: "普通顾客", EffectType: "funds", EffectValue: 1, TriggerChance: 30, SortNo: 1, Description: "提供额外资金"},
		{CustomerCode: "CUS_VIP", CustomerName: "VIP顾客", EffectType: "satisfaction", EffectValue: 10, TriggerChance: 10, SortNo: 2, Description: "直接增加BOSS满意度"},
		{CustomerCode: "CUS_ANGRY", CustomerName: "愤怒顾客", EffectType: "rage", EffectValue: 5, TriggerChance: 20, SortNo: 3, Description: "增加BOSS怒气(负面)"},
		{CustomerCode: "CUS_INFORMANT", CustomerName: "线人", EffectType: "info", EffectValue: 1, TriggerChance: 15, SortNo: 4, Description: "揭示BOSS意图"},
	}
	return db.Create(&rows).Error
}

func seedTasks(db *gorm.DB) error {
	if !isEmpty(db, &model.Task{}) {
		return nil
	}
	rows := []model.Task{
		{TaskCode: "DAILY_LOGIN", TaskName: "每日登录", TaskType: "daily", Description: "每天登录游戏", ConditionType: "login_count", ConditionValue: "1", RewardType: "money", RewardValue: "100", TargetCount: 1, SortNo: 1},
		{TaskCode: "DAILY_WIN", TaskName: "每日获胜", TaskType: "daily", Description: "每天赢得1场对局", ConditionType: "win_count", ConditionValue: "1", RewardType: "money", RewardValue: "500", TargetCount: 1, SortNo: 2},
		{TaskCode: "MAIN_FIRST_BLOOD", TaskName: "初战告捷", TaskType: "main", Description: "完成第一场胜利", ConditionType: "total_win", ConditionValue: "1", RewardType: "exp", RewardValue: "100", TargetCount: 1, SortNo: 3},
		{TaskCode: "WEEKLY_PLAY", TaskName: "周常对战", TaskType: "weekly", Description: "本周进行5场对局", ConditionType: "total_match", ConditionValue: "5", RewardType: "money", RewardValue: "1000", TargetCount: 5, SortNo: 4},
	}
	return db.Create(&rows).Error
}

func seedAchievements(db *gorm.DB) error {
	if !isEmpty(db, &model.AchievementDef{}) {
		return nil
	}
	mkJSON := func(v any) []byte { b, _ := json.Marshal(v); return b }
	rows := []model.AchievementDef{
		{AchievementCode: "ACH_FIRST_WIN", AchievementName: "首胜达成", Category: "battle", Description: "赢得第一场对局", ConditionType: "total_win", ConditionValue: mkJSON(map[string]int{"threshold": 1}), RewardType: "exp", RewardValue: mkJSON(map[string]int{"value": 50}), SortNo: 1},
		{AchievementCode: "ACH_10_WINS", AchievementName: "常胜将军", Category: "battle", Description: "累计获胜10场", ConditionType: "total_win", ConditionValue: mkJSON(map[string]int{"threshold": 10}), RewardType: "money", RewardValue: mkJSON(map[string]int{"value": 1000}), SortNo: 2},
		{AchievementCode: "ACH_SOCIAL_5", AchievementName: "广交好友", Category: "social", Description: "添加5名好友", ConditionType: "friend_count", ConditionValue: mkJSON(map[string]int{"threshold": 5}), RewardType: "money", RewardValue: mkJSON(map[string]int{"value": 500}), SortNo: 3},
		{AchievementCode: "ACH_LEVEL_10", AchievementName: "初露锋芒", Category: "growth", Description: "等级达到10级", ConditionType: "level", ConditionValue: mkJSON(map[string]int{"threshold": 10}), RewardType: "exp", RewardValue: mkJSON(map[string]int{"value": 200}), SortNo: 4},
	}
	return db.Create(&rows).Error
}

// EnsureImport 在编译期保证 errors 被引用(保留给未来 seed 校验扩展)。
var _ = errors.Is
