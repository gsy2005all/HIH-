package service

import (
	"encoding/json"
	"math/rand"
	"time"

	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/model"
	"gorm.io/gorm"
)

// ContentService 任务/成就/顾客查询 (对齐 Java TaskServiceImpl/AchievementServiceImpl/CustomerServiceImpl)。
type ContentService struct {
	db *gorm.DB
}

func NewContentService(db *gorm.DB) *ContentService {
	return &ContentService{db: db}
}

// ListTasks 列出任务, 可按 taskType 过滤 (对齐 Java listTasks)。
func (s *ContentService) ListTasks(taskType string) ([]dto.TaskResp, error) {
	var tasks []model.Task
	q := s.db.Model(&model.Task{}).Where("status = ?", 1).Order("sort_no ASC")
	if taskType != "" {
		q = q.Where("task_type = ?", taskType)
	}
	if err := q.Find(&tasks).Error; err != nil {
		return nil, err
	}
	result := make([]dto.TaskResp, 0, len(tasks))
	for _, t := range tasks {
		result = append(result, dto.TaskResp{
			ID: t.ID, TaskCode: t.TaskCode, TaskName: t.TaskName, TaskType: t.TaskType,
			Description: t.Description, ConditionType: t.ConditionType, ConditionValue: t.ConditionValue,
			RewardType: t.RewardType, RewardValue: t.RewardValue, TargetCount: t.TargetCount,
			SortNo: t.SortNo, Status: t.Status,
		})
	}
	return result, nil
}

// ListAchievements 列出成就定义, 可按 category 过滤 (对齐 Java listAchievements)。
func (s *ContentService) ListAchievements(category string) ([]dto.AchievementResp, error) {
	var defs []model.AchievementDef
	q := s.db.Model(&model.AchievementDef{}).Where("status = ?", 1).Order("sort_no ASC")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if err := q.Find(&defs).Error; err != nil {
		return nil, err
	}
	result := make([]dto.AchievementResp, 0, len(defs))
	for _, a := range defs {
		result = append(result, dto.AchievementResp{
			ID: a.ID, AchievementCode: a.AchievementCode, AchievementName: a.AchievementName,
			Category: a.Category, Description: a.Description, ConditionType: a.ConditionType,
			ConditionValue: jsonToString(a.ConditionValue), RewardType: a.RewardType,
			RewardValue: jsonToString(a.RewardValue), SortNo: a.SortNo, Status: a.Status,
		})
	}
	return result, nil
}

// ListMyAchievements 当前用户成就进度 (对齐 Java listMyAchievements)。
func (s *ContentService) ListMyAchievements(userID int64) ([]dto.UserAchievementResp, error) {
	var rows []model.UserAchievement
	if err := s.db.Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	// 预加载成就定义 map
	defs := make(map[int64]model.AchievementDef)
	if len(rows) > 0 {
		ids := make([]int64, 0, len(rows))
		for _, r := range rows {
			ids = append(ids, r.AchievementID)
		}
		var defList []model.AchievementDef
		s.db.Where("id IN ?", ids).Find(&defList)
		for _, d := range defList {
			defs[d.ID] = d
		}
	}
	result := make([]dto.UserAchievementResp, 0, len(rows))
	for _, r := range rows {
		resp := dto.UserAchievementResp{
			ID: r.ID, UserID: r.UserID, AchievementID: r.AchievementID,
			ProgressValue: r.ProgressValue, UnlockStatus: r.UnlockStatus,
			UnlockedAt: r.UnlockedAt, ClaimedStatus: r.ClaimedStatus, ClaimedAt: r.ClaimedAt,
		}
		if d, ok := defs[r.AchievementID]; ok {
			resp.AchievementCode = d.AchievementCode
			resp.AchievementName = d.AchievementName
		}
		result = append(result, resp)
	}
	return result, nil
}

// GetCurrentCustomer 加权随机挑选当前顾客 (对齐 Java getCurrentCustomer / pickWeightedCustomer)。
func (s *ContentService) GetCurrentCustomer() (*dto.CustomerInfoResp, error) {
	var customers []model.CustomerType
	if err := s.db.Where("status = ?", 1).Order("sort_no ASC").Find(&customers).Error; err != nil {
		return nil, err
	}
	if len(customers) == 0 {
		return nil, nil
	}
	// 加权随机
	totalWeight := 0
	for _, c := range customers {
		w := c.TriggerChance
		if w <= 0 {
			w = 1
		}
		totalWeight += w
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	pick := r.Intn(totalWeight)
	cum := 0
	chosen := customers[0]
	for _, c := range customers {
		w := c.TriggerChance
		if w <= 0 {
			w = 1
		}
		cum += w
		if pick < cum {
			chosen = c
			break
		}
	}
	return toCustomerResp(&chosen), nil
}

// ListCustomers 列出所有顾客 (对齐 Java listCustomers)。
func (s *ContentService) ListCustomers() ([]dto.CustomerInfoResp, error) {
	var customers []model.CustomerType
	if err := s.db.Where("status = ?", 1).Order("sort_no ASC").Find(&customers).Error; err != nil {
		return nil, err
	}
	result := make([]dto.CustomerInfoResp, 0, len(customers))
	for i := range customers {
		result = append(result, *toCustomerResp(&customers[i]))
	}
	return result, nil
}

func toCustomerResp(c *model.CustomerType) *dto.CustomerInfoResp {
	return &dto.CustomerInfoResp{
		CustomerTypeID: c.ID, CustomerCode: c.CustomerCode, CustomerName: c.CustomerName,
		Description: c.Description, EffectType: c.EffectType, EffectValue: c.EffectValue,
		TriggerChance: c.TriggerChance, Status: c.Status,
	}
}

// jsonToString 将 datatypes.JSON 序列化为字符串(对齐 Java 的 JSON-as-String 行为)。
func jsonToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	// 验证并紧凑化
	var v interface{}
	if err := json.Unmarshal(b, &v); err != nil {
		return string(b)
	}
	out, err := json.Marshal(v)
	if err != nil {
		return string(b)
	}
	return string(out)
}
