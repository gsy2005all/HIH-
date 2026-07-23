package service

import (
	"errors"
	"strings"
	"time"

	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/model"
	"github.com/shturl/wa-gobackend/pkg/errs"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthService 认证业务 (对齐 Java AuthServiceImpl)。
type AuthService struct {
	db    *gorm.DB
	token *TokenService
}

func NewAuthService(db *gorm.DB, token *TokenService) *AuthService {
	return &AuthService{db: db, token: token}
}

// Register 注册新账号 (对齐 Java register)。
func (s *AuthService) Register(req dto.RegisterReq) (*dto.AuthResp, error) {
	// 检查用户名是否已存在
	var existing model.User
	err := s.db.Where("username = ?", req.Username).First(&existing).Error
	if err == nil {
		return nil, errs.New("用户名已存在")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// bcrypt 哈希 (对齐 Java BCryptPasswordEncoder)
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		Status:       1,
	}
	// 事务: 创建 user + profile
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		profile := &model.UserProfile{
			UserID:      user.ID,
			DisplayName: req.Username,
			Level:       1,
			Money:       0,
		}
		return tx.Create(profile).Error
	})
	if err != nil {
		// 唯一约束冲突
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, errs.New("用户名已存在")
		}
		return nil, err
	}

	pair, err := s.token.Issue(user.ID)
	if err != nil {
		return nil, err
	}
	_ = s.token.MarkOnline(user.ID)

	return &dto.AuthResp{
		Token:        pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		User:         s.toUserSummary(user),
	}, nil
}

// Login 登录 (对齐 Java login)。
func (s *AuthService) Login(req dto.LoginReq) (*dto.AuthResp, error) {
	var user model.User
	err := s.db.Where("username = ?", req.Username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.New("用户名或密码错误")
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errs.New("用户名或密码错误")
	}
	if user.Status != 1 {
		return nil, errs.New("账号已被封禁")
	}

	now := time.Now()
	s.db.Model(&user).Update("last_login_at", now)

	pair, err := s.token.Issue(user.ID)
	if err != nil {
		return nil, err
	}
	_ = s.token.MarkOnline(user.ID)

	return &dto.AuthResp{
		Token:        pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		User:         s.toUserSummary(&user),
	}, nil
}

// Refresh 刷新令牌 (对齐 Java refresh)。
func (s *AuthService) Refresh(req dto.RefreshTokenReq) (*dto.AuthResp, error) {
	pair, err := s.token.RotateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, errs.NewUnauthorized(err.Error())
	}
	userID, err := s.token.ResolveUserID(pair.AccessToken)
	if err != nil {
		return nil, errs.NewUnauthorized("登录态已失效")
	}
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errs.NewNotFound("用户不存在")
	}
	return &dto.AuthResp{
		Token:        pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		User:         s.toUserSummary(&user),
	}, nil
}

// Logout 登出 (对齐 Java logout)。
func (s *AuthService) Logout(accessToken, refreshToken string) error {
	if accessToken != "" {
		_ = s.token.RevokeAccessToken(accessToken)
	}
	if refreshToken != "" {
		_ = s.token.RevokeRefreshToken(refreshToken)
	}
	// 简化: 不在此 markOffline 全部令牌(其它设备仍可保持登录),
	// 只吊销当前令牌对, 与 Java logout 行为一致(它仅 revoke 当前 access+refresh)。
	return nil
}

// Me 当前用户信息 (对齐 Java me)。
func (s *AuthService) Me(userID int64) (*dto.UserMeResp, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errs.NewNotFound("用户不存在")
	}
	var profile model.UserProfile
	if err := s.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		// 兼容: profile 不存在时用默认值
		profile = model.UserProfile{UserID: userID}
	}
	return &dto.UserMeResp{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: profile.DisplayName,
		AvatarURL:   derefStr(user.AvatarURL),
		Email:       derefStr(user.Email),
		Phone:       derefStr(user.Phone),
		Level:       profile.Level,
		Exp:         profile.Exp,
		WinCount:    profile.WinCount,
		LoseCount:   profile.LoseCount,
		DrawCount:   profile.DrawCount,
		Money:       profile.Money,
	}, nil
}

// ResolveUserIDByToken 透传给 token service, 供 handler 轻量解析。
func (s *AuthService) ResolveUserIDByToken(accessToken string) (int64, error) {
	return s.token.ResolveUserID(accessToken)
}

func (s *AuthService) toUserSummary(user *model.User) dto.UserSummary {
	return dto.UserSummary{
		ID:          user.ID,
		Username:    user.Username,
		DisplayName: user.Username, // 注册时 displayName = username; 真实值在 profile
		AvatarURL:   derefStr(user.AvatarURL),
	}
}

// derefStr 安全解引用 *string。
func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
