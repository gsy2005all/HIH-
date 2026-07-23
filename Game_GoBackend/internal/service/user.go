package service

import (
	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/model"
	"github.com/shturl/wa-gobackend/pkg/errs"
	"gorm.io/gorm"
)

// UserService 用户资料/统计 (对齐 Java UserServiceImpl)。
type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// GetProfile 查看用户公开资料 (对齐 Java getProfile)。
func (s *UserService) GetProfile(viewerID, targetID int64) (*dto.UserProfileResp, error) {
	var user model.User
	if err := s.db.First(&user, targetID).Error; err != nil {
		return nil, errs.NewNotFound("用户不存在")
	}
	var profile model.UserProfile
	if err := s.db.Where("user_id = ?", targetID).First(&profile).Error; err != nil {
		profile = model.UserProfile{UserID: targetID}
	}
	return &dto.UserProfileResp{
		UserID:      user.ID,
		Username:    user.Username,
		DisplayName: profile.DisplayName,
		Signature:   profile.Signature,
		Gender:      profile.Gender,
		AvatarURL:   derefStr(user.AvatarURL),
		Level:       profile.Level,
		Exp:         profile.Exp,
		WinCount:    profile.WinCount,
		LoseCount:   profile.LoseCount,
		DrawCount:   profile.DrawCount,
		Money:       profile.Money,
	}, nil
}

// UpdateMyProfile 更新当前用户资料 (对齐 Java updateMyProfile)。
func (s *UserService) UpdateMyProfile(userID int64, req dto.UpdateProfileReq) (*dto.UserProfileResp, error) {
	// 确保 profile 存在
	var profile model.UserProfile
	if err := s.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		profile = model.UserProfile{UserID: userID, Level: 1}
		if err := s.db.Create(&profile).Error; err != nil {
			return nil, err
		}
	}

	updates := map[string]interface{}{}
	if req.DisplayName != nil {
		updates["display_name"] = *req.DisplayName
	}
	if req.Signature != nil {
		updates["signature"] = *req.Signature
	}
	if req.Gender != nil {
		updates["gender"] = *req.Gender
	}
	if req.AvatarURL != nil {
		updates["avatar_url"] = *req.AvatarURL
	}
	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if len(updates) > 0 {
		if err := s.db.Model(&model.UserProfile{}).Where("user_id = ?", userID).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return s.GetProfile(userID, userID)
}

// GetStats 查看用户游戏统计 (对齐 Java getStats)。
func (s *UserService) GetStats(targetID int64) (*dto.UserStatsResp, error) {
	var user model.User
	if err := s.db.First(&user, targetID).Error; err != nil {
		return nil, errs.NewNotFound("用户不存在")
	}
	var profile model.UserProfile
	if err := s.db.Where("user_id = ?", targetID).First(&profile).Error; err != nil {
		profile = model.UserProfile{UserID: targetID}
	}
	total := profile.WinCount + profile.LoseCount + profile.DrawCount
	winRate := 0
	if total > 0 {
		winRate = profile.WinCount * 100 / total
	}
	return &dto.UserStatsResp{
		UserID:       user.ID,
		Username:     user.Username,
		Level:        profile.Level,
		Exp:          profile.Exp,
		WinCount:     profile.WinCount,
		LoseCount:    profile.LoseCount,
		DrawCount:    profile.DrawCount,
		TotalMatches: total,
		WinRate:      winRate,
	}, nil
}
