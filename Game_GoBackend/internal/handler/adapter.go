package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/middleware"
	"github.com/shturl/wa-gobackend/internal/model"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/result"
	"gorm.io/gorm"
)

// AdapterHandler 暴露前端 (Game_Frontend/src/api/*) 期望的端点。
//
// 背景: 前端 API 层使用的路径与数据结构, 与对齐 Java 原版的后端不完全一致
// (例如 /user/friends vs /api/friends; Card.damage vs cards.satisfaction_change)。
// 本 handler 提供"前端友好"的端点, 并在需要时做字段转换, 使前端能直接对接真实后端。
// 主要服务于前端联调, 数据仍来自同一套 SQLite 表。
type AdapterHandler struct {
	db       *gorm.DB
	content  *service.ContentService
	userSvc  *service.UserService
	tokenSvc *service.TokenService
}

// NewAdapterHandler 创建 adapter handler。
func NewAdapterHandler(db *gorm.DB, content *service.ContentService, userSvc *service.UserService, tokenSvc *service.TokenService) *AdapterHandler {
	return &AdapterHandler{db: db, content: content, userSvc: userSvc, tokenSvc: tokenSvc}
}

// RegisterPublicRoutes 公开端点(无鉴权): /api/game/*, /api/shop/skins, /api/quests, /api/leaderboard。
func (h *AdapterHandler) RegisterPublicRoutes(rg *gin.RouterGroup) {
	game := rg.Group("/game")
	game.GET("/cards", h.getAllCards)
	game.GET("/config", h.getGameConfig)
	game.GET("/departments", h.getDepartments)
	game.POST("/result", h.submitGameResult)

	shop := rg.Group("/shop")
	shop.GET("/skins", h.getSkins)
	shop.POST("/skins/:id/purchase", h.purchaseSkin)

	rg.GET("/quests", h.getQuests)
	rg.POST("/quests/:id/claim", h.claimQuestReward)
	rg.GET("/leaderboard", h.getLeaderboard)
}

// RegisterAuthedRoutes 需鉴权端点: /api/user/{friends,points,achievements}。
func (h *AdapterHandler) RegisterAuthedRoutes(rg *gin.RouterGroup) {
	user := rg.Group("/user")
	user.GET("/friends", h.getUserFriends)
	user.POST("/friends", h.addUserFriend)
	user.GET("/points", h.getPoints)
	user.POST("/points", h.addPoints)
	user.GET("/achievements", h.getUserAchievements)
	user.POST("/achievements/:id/unlock", h.unlockAchievement)
}

// ===== Game / Cards =====

// CardClientResp 前端 Card 结构(id/name/dept/cost/type/damage/shield/description/comboCardId)。
type CardClientResp struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Dept        string `json:"dept"`
	Cost        int    `json:"cost"`
	Type        string `json:"type"`
	Damage      int    `json:"damage"`
	Shield      int    `json:"shield"`
	Description string `json:"description"`
	ComboCardID any    `json:"comboCardId"`
}

func (h *AdapterHandler) getAllCards(c *gin.Context) {
	deptFilter := c.Query("dept")
	var cards []model.Card
	q := h.db.Where("status = ?", 1)
	if cnName, ok := deptCodeToName(deptFilter); ok {
		q = q.Where("dept_type = ?", cnName)
	}
	if err := q.Order("id ASC").Find(&cards).Error; err != nil {
		result.JSONError(c, err)
		return
	}
	deptCache := h.loadDeptNameCache()
	resp := make([]CardClientResp, 0, len(cards))
	for _, card := range cards {
		resp = append(resp, toCardClientResp(&card, deptCache))
	}
	result.JSON(c, resp)
}

// getGameConfig 返回前端 GameConfig(turnFunds/initialStamina/maxBullyHP/handSize/bossDamage 等)。
// 从 system_configs 表读取可配置项, 缺省用游戏规则默认值。
func (h *AdapterHandler) getGameConfig(c *gin.Context) {
	cfg := map[string]any{
		"turnFunds":      h.configInt("player.fundsPerRound", 3),
		"initialStamina": 100,
		"maxBullyHP":     200,
		"handSize":       5,
		"bossMinDamage":  5,
		"bossMaxDamage":  14,
		"bullyMinDamage": 5,
		"bullyMaxDamage": 14,
	}
	result.JSON(c, cfg)
}

// getDepartments 返回前端期望的中文部门名列表。
func (h *AdapterHandler) getDepartments(c *gin.Context) {
	var depts []model.CardDept
	if err := h.db.Where("status = ?", 1).Order("sort_no ASC").Find(&depts).Error; err != nil {
		result.JSONError(c, err)
		return
	}
	names := make([]string, 0, len(depts))
	for _, d := range depts {
		names = append(names, d.DeptName)
	}
	result.JSON(c, names)
}

// submitGameResult 对局结算(前端 POST /game/result)。返回积分。
// 当前为脚手架: 按胜利/总伤害计算积分; 未持久化到 match 表(对局引擎本次不做)。
func (h *AdapterHandler) submitGameResult(c *gin.Context) {
	var payload struct {
		TotalDamage    int  `json:"totalDamage"`
		Player1Stamina int  `json:"player1Stamina"`
		Player2Stamina int  `json:"player2Stamina"`
		Rounds         int  `json:"rounds"`
		IsVictory      bool `json:"isVictory"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		result.JSONError(c, err)
		return
	}
	points := 0
	if payload.IsVictory {
		points = payload.TotalDamage + 100
	}
	result.JSON(c, gin.H{"pointsEarned": points})
}

// ===== Shop / Skins =====

// 皮肤数据(后端无对应表, 提供静态默认集, 与前端 mock 一致)。
var defaultSkins = []gin.H{
	{"id": "skin_1", "name": "经典卡背", "price": 0, "locked": false, "preview": "tickets"},
	{"id": "skin_2", "name": "金色卡背", "price": 100, "locked": true, "preview": "tickets"},
	{"id": "skin_3", "name": "暗夜卡背", "price": 200, "locked": true, "preview": "tickets"},
	{"id": "skin_4", "name": "海洋卡背", "price": 150, "locked": true, "preview": "tickets"},
	{"id": "skin_5", "name": "烈焰主题", "price": 300, "locked": true, "preview": "promotion"},
	{"id": "skin_6", "name": "星空主题", "price": 250, "locked": true, "preview": "magic"},
}

func (h *AdapterHandler) getSkins(c *gin.Context) {
	result.JSON(c, defaultSkins)
}

func (h *AdapterHandler) purchaseSkin(c *gin.Context) {
	// 脚手架: 返回 null(前端本地更新)
	result.JSON(c, nil)
}

// ===== Quests =====

// QuestClientResp 前端 Quest 结构。
type QuestClientResp struct {
	ID          string `json:"id"`
	Icon        string `json:"icon"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Progress    int    `json:"progress"`
	Target      int    `json:"target"`
	Reward      int    `json:"reward"`
	Type        string `json:"type"`
}

func (h *AdapterHandler) getQuests(c *gin.Context) {
	var tasks []model.Task
	if err := h.db.Where("status = ?", 1).Order("sort_no ASC").Find(&tasks).Error; err != nil {
		result.JSONError(c, err)
		return
	}
	resp := make([]QuestClientResp, 0, len(tasks))
	for _, t := range tasks {
		resp = append(resp, QuestClientResp{
			ID:          strconv.FormatInt(t.ID, 10),
			Icon:        questIcon(t.TaskType),
			Name:        t.TaskName,
			Description: t.Description,
			Progress:    0, // 进度推进本次不做, 默认 0
			Target:      t.TargetCount,
			Reward:      parseRewardValue(t.RewardValue),
			Type:        t.TaskType, // daily/weekly/main
		})
	}
	result.JSON(c, resp)
}

func (h *AdapterHandler) claimQuestReward(c *gin.Context) {
	// 脚手架: 奖励由前端本地计算
	result.JSON(c, 0)
}

// ===== User (friends / points / achievements) =====

// FriendClientResp 前端 Friend 结构(id/username/dept/online/lastOnline)。
// UserId = 对端用户的数字 id, 用于房间邀请等需要 user id 的场景。
type FriendClientResp struct {
	ID         string `json:"id"`
	UserId     int64  `json:"userId"`
	Username   string `json:"username"`
	Dept       string `json:"dept"`
	Online     bool   `json:"online"`
	LastOnline string `json:"lastOnline"`
}

func (h *AdapterHandler) getUserFriends(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	// 复用 ContentService 不含好友; 直接查 friendships
	var friendships []model.Friendship
	if err := h.db.Where("status = ? AND (user_id = ? OR friend_id = ?)", 1, userID, userID).
		Find(&friendships).Error; err != nil {
		result.JSONError(c, err)
		return
	}
	resp := make([]FriendClientResp, 0, len(friendships))
	for _, f := range friendships {
		friendUID := f.FriendID
		if f.FriendID == userID {
			friendUID = f.UserID
		}
		var friend model.User
		if err := h.db.First(&friend, friendUID).Error; err != nil {
			continue
		}
		var profile model.UserProfile
		displayName := friend.Username
		if err := h.db.Where("user_id = ?", friendUID).First(&profile).Error; err == nil && profile.DisplayName != "" {
			displayName = profile.DisplayName
		}
		// 真实在线状态: 基于 token 心跳(5 分钟内有活跃 token)
		isOnline := false
		if h.tokenSvc != nil {
			isOnline = h.tokenSvc.ResolveOnlineStatus(friendUID) == 1
		}
		resp = append(resp, FriendClientResp{
			ID:         strconv.FormatInt(f.ID, 10),
			UserId:     friendUID,
			Username:   displayName,
			Dept:       "销售部", // 默认部门(部门选择本次未接入)
			Online:     isOnline,
			LastOnline: "",
		})
	}
	result.JSON(c, resp)
}

func (h *AdapterHandler) addUserFriend(c *gin.Context) {
	// 脚手架: 前端 addFriend 传 Friend 对象; 后端简化返回该对象
	var friend FriendClientResp
	if err := c.ShouldBindJSON(&friend); err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, friend)
}

// getPoints 返回用户积分(= user_profiles.money, 或单独积分概念)。
// 前端用 localStorage 累加; 这里返回后端记录的 money 作为积分。
func (h *AdapterHandler) getPoints(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	var profile model.UserProfile
	money := int64(0)
	if err := h.db.Where("user_id = ?", userID).First(&profile).Error; err == nil {
		money = profile.Money
	}
	result.JSON(c, money)
}

func (h *AdapterHandler) addPoints(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	var payload struct {
		Amount int `json:"amount"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		result.JSONError(c, err)
		return
	}
	// 累加到 money
	var profile model.UserProfile
	if err := h.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		profile = model.UserProfile{UserID: userID}
		h.db.Create(&profile)
	}
	newMoney := profile.Money + int64(payload.Amount)
	h.db.Model(&model.UserProfile{}).Where("user_id = ?", userID).Update("money", newMoney)
	result.JSON(c, newMoney)
}

// AchievementClientResp 前端 Achievement 结构。
type AchievementClientResp struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	UnlockedAt  *string `json:"unlockedAt"`
	Icon        string  `json:"icon"`
}

func (h *AdapterHandler) getUserAchievements(c *gin.Context) {
	var defs []model.AchievementDef
	if err := h.db.Where("status = ?", 1).Order("sort_no ASC").Find(&defs).Error; err != nil {
		result.JSONError(c, err)
		return
	}
	resp := make([]AchievementClientResp, 0, len(defs))
	for _, a := range defs {
		resp = append(resp, AchievementClientResp{
			ID:          strconv.FormatInt(a.ID, 10),
			Name:        a.AchievementName,
			Description: a.Description,
			UnlockedAt:  nil, // 进度推进本次不做, 默认未解锁
			Icon:        achievementIcon(a.Category),
		})
	}
	result.JSON(c, resp)
}

func (h *AdapterHandler) unlockAchievement(c *gin.Context) {
	result.JSON(c, nil)
}

// ===== Leaderboard =====

// LeaderboardEntryClientResp 前端 LeaderboardEntry 结构。
type LeaderboardEntryClientResp struct {
	Username string `json:"username"`
	Points   int    `json:"points"`
	Dept     string `json:"dept"`
}

func (h *AdapterHandler) getLeaderboard(c *gin.Context) {
	lbType := c.DefaultQuery("type", "total")
	// 基于 user_profiles 的胜场/积分排序(top 10)
	var profiles []model.UserProfile
	if err := h.db.Order("money DESC, win_count DESC").Limit(10).Find(&profiles).Error; err != nil {
		result.JSONError(c, err)
		return
	}
	resp := make([]LeaderboardEntryClientResp, 0, len(profiles))
	for _, p := range profiles {
		var user model.User
		name := "玩家" + strconv.FormatInt(p.UserID, 10)
		if err := h.db.First(&user, p.UserID).Error; err == nil {
			name = user.Username
		}
		// weekly: 折半模拟; total: 完整 money
		points := int(p.Money)
		if lbType == "weekly" {
			points = int(p.WinCount) * 10
		}
		resp = append(resp, LeaderboardEntryClientResp{
			Username: name,
			Points:   points,
			Dept:     "销售部",
		})
	}
	result.JSON(c, resp)
}

// ===== 辅助函数 =====

// loadDeptNameCache 加载 dept_type -> 中文名 映射。
func (h *AdapterHandler) loadDeptNameCache() map[string]string {
	var depts []model.CardDept
	h.db.Find(&depts)
	m := make(map[string]string, len(depts))
	for _, d := range depts {
		m[d.DeptCategory] = d.DeptName
	}
	return m
}

// toCardClientResp 将后端 Card 转为前端 Card 结构。
func toCardClientResp(card *model.Card, deptCache map[string]string) CardClientResp {
	deptName := card.DeptType
	if name, ok := deptCache[card.DeptType]; ok {
		deptName = name
	}
	// 后端 satisfaction_change/rage_change 统一映射为 damage(攻击型) 或 shield(防御型)
	damage := card.SatisfactionChange
	shield := card.ShieldChange
	if card.CardType == "defend" {
		damage = card.ShieldChange
	}
	var comboID any
	if card.ComboCardID != nil {
		comboID = strconv.FormatInt(*card.ComboCardID, 10)
	}
	return CardClientResp{
		ID:          "c_" + strconv.FormatInt(card.ID, 10),
		Name:        card.CardName,
		Dept:        deptName,
		Cost:        int(card.Cost),
		Type:        card.CardType,
		Damage:      damage,
		Shield:      shield,
		Description: card.Description,
		ComboCardID: comboID,
	}
}

// configInt 从 system_configs 读取整数配置, 缺省返回 def。
func (h *AdapterHandler) configInt(key string, def int) int {
	var cfg model.SystemConfig
	if err := h.db.Where("config_key = ?", key).First(&cfg).Error; err != nil {
		return def
	}
	if v, err := strconv.Atoi(cfg.ConfigValue); err == nil {
		return v
	}
	return def
}

// deptCodeToName 前端可能传中文部门名或 dept_type, 这里做兼容(返回 dept_type)。
func deptCodeToName(query string) (string, bool) {
	if query == "" {
		return "", false
	}
	// 简单映射表
	m := map[string]string{
		"sales": "sales", "purchase": "purchase", "public": "public", "neutral": "neutral",
		"销售部": "sales", "采购部": "purchase", "公共部": "public", "路人/中立": "neutral",
	}
	v, ok := m[query]
	return v, ok
}

// questIcon 按 task_type 推断图标。
func questIcon(taskType string) string {
	switch taskType {
	case "daily":
		return "attack"
	case "weekly":
		return "trophy"
	default:
		return "star"
	}
}

// achievementIcon 按 category 推断图标。
func achievementIcon(category string) string {
	switch category {
	case "battle":
		return "trophy"
	case "growth":
		return "magic"
	case "social":
		return "star"
	default:
		return "medal"
	}
}

// parseRewardValue 从 task.reward_value(JSON 字符串) 提取奖励数值。
func parseRewardValue(raw string) int {
	if raw == "" {
		return 0
	}
	// 尝试纯数字
	if v, err := strconv.Atoi(raw); err == nil {
		return v
	}
	return 0
}
