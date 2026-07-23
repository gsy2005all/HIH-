package service

import (
	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/model"
	"github.com/shturl/wa-gobackend/pkg/errs"
	"gorm.io/gorm"
)

// FriendService 好友业务 (对齐 Java FriendServiceImpl)。
type FriendService struct {
	db    *gorm.DB
	token *TokenService
}

func NewFriendService(db *gorm.DB, token *TokenService) *FriendService {
	return &FriendService{db: db, token: token}
}

// ListMyFriends 我的好友列表 (对齐 Java listMyFriends)。
func (s *FriendService) ListMyFriends(userID int64) ([]dto.FriendResp, error) {
	var friendships []model.Friendship
	// 双向: 作为发起方或目标方, 且 status=1(已为好友)
	if err := s.db.Where("status = ? AND (user_id = ? OR friend_id = ?)", 1, userID, userID).
		Find(&friendships).Error; err != nil {
		return nil, err
	}

	result := make([]dto.FriendResp, 0, len(friendships))
	for _, f := range friendships {
		friendUID := f.FriendID
		if f.FriendID == userID {
			friendUID = f.UserID
		}
		friend, err := s.loadUserLite(friendUID)
		if err != nil {
			continue
		}
		result = append(result, dto.FriendResp{
			ID:           f.ID,
			UserID:       f.UserID,
			FriendID:     f.FriendID,
			Status:       f.Status,
			RemarkName:   f.RemarkName,
			Username:     friend.username,
			DisplayName:  friend.displayName,
			AvatarURL:    friend.avatarURL,
			OnlineStatus: s.token.ResolveOnlineStatus(friendUID),
			FriendUserID: friendUID,
		})
	}
	return result, nil
}

// ListPendingRequests 列出发给当前用户的待处理好友请求(status=0)。
// 这些是"别人加我、我尚未处理"的请求。
func (s *FriendService) ListPendingRequests(userID int64) ([]dto.FriendResp, error) {
	var friendships []model.Friendship
	// status=0(待同意) 且 我是目标方(friend_id = userID)
	// 注: 由于方向被规范化为(小id,大id), 我既可能是 user_id 也可能是 friend_id,
	// 但"对方主动加我"语义下, 当前用户是被加方。这里返回所有 status=0 且涉及我的记录。
	if err := s.db.Where("status = ? AND (user_id = ? OR friend_id = ?)", 0, userID, userID).
		Find(&friendships).Error; err != nil {
		return nil, err
	}
	result := make([]dto.FriendResp, 0, len(friendships))
	for _, f := range friendships {
		// 对端 = 不是当前用户的另一方
		otherUID := f.FriendID
		if f.FriendID == userID {
			otherUID = f.UserID
		}
		friend, err := s.loadUserLite(otherUID)
		if err != nil {
			continue
		}
		result = append(result, dto.FriendResp{
			ID:           f.ID,
			UserID:       f.UserID,
			FriendID:     f.FriendID,
			Status:       f.Status,
			RemarkName:   f.RemarkName,
			Username:     friend.username,
			DisplayName:  friend.displayName,
			AvatarURL:    friend.avatarURL,
			OnlineStatus: s.token.ResolveOnlineStatus(otherUID),
			FriendUserID: otherUID,
		})
	}
	return result, nil
}

// SearchUser 按用户名模糊搜索用户(用于添加好友时找 friendId)。
// 排除自己, 最多返回 20 条。
func (s *FriendService) SearchUser(currentUserID int64, keyword string) ([]dto.UserSummary, error) {
	if keyword == "" {
		return []dto.UserSummary{}, nil
	}
	var users []model.User
	if err := s.db.Where("username LIKE ? AND id != ?", "%"+keyword+"%", currentUserID).
		Limit(20).Find(&users).Error; err != nil {
		return nil, err
	}
	result := make([]dto.UserSummary, 0, len(users))
	for _, u := range users {
		var profile model.UserProfile
		displayName := u.Username
		if s.db.Where("user_id = ?", u.ID).First(&profile).Error == nil && profile.DisplayName != "" {
			displayName = profile.DisplayName
		}
		result = append(result, dto.UserSummary{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: displayName,
			AvatarURL:   derefStr(u.AvatarURL),
		})
	}
	return result, nil
}

// RequestFriend 发送好友请求 (对齐 Java requestFriend)。
// 设计: 直接建立 status=0(待同意) 记录, 由对方 accept 后变 status=1。
// 为避免唯一约束冲突(uk_user_friend), 以 (小id, 大id) 规范化方向。
func (s *FriendService) RequestFriend(userID int64, req dto.FriendRequestReq) (*dto.FriendResp, error) {
	if req.FriendID == userID {
		return nil, errs.New("不能添加自己为好友")
	}
	// 目标用户存在性
	var target model.User
	if err := s.db.First(&target, req.FriendID).Error; err != nil {
		return nil, errs.NewNotFound("用户不存在")
	}
	// 已是好友?
	var existing model.Friendship
	err := s.db.Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)",
		userID, req.FriendID, req.FriendID, userID).First(&existing).Error
	if err == nil {
		if existing.Status == 1 {
			return nil, errs.New("已经是好友")
		}
		// 已有待同意记录 -> 自动接受
		s.db.Model(&existing).Update("status", 1)
		existing.Status = 1
		return s.toFriendResp(&existing, userID), nil
	}

	// 规范化方向: 小 id 为 user_id, 大 id 为 friend_id
	fromID, toID := userID, req.FriendID
	if fromID > toID {
		fromID, toID = toID, fromID
	}
	friendship := &model.Friendship{
		UserID:   fromID,
		FriendID: toID,
		Status:   0, // 待同意
	}
	// 注意: Friendship.Status 的 DB 默认值为 1(好友), 但新请求应为 0(待同意)。
	// GORM 对零值 int 字段会回退到 DB 默认值(1), 导致新请求被错误地标为"已好友"。
	// 用 map 显式写入 status=0, 绕开 GORM 的零值/默认值回退行为。
	if err := s.db.Model(&model.Friendship{}).Create(map[string]interface{}{
		"user_id":   fromID,
		"friend_id": toID,
		"status":    0,
	}).Error; err != nil {
		return nil, err
	}
	// 读回(获取自增 id + 时间戳)
	s.db.Where("user_id = ? AND friend_id = ?", fromID, toID).First(friendship)
	// 返回时按发起方视角填充
	return s.toFriendResp(friendship, userID), nil
}

// AcceptFriend 接受好友请求 (对齐 Java acceptFriend)。
func (s *FriendService) AcceptFriend(userID int64, friendshipID int64, req dto.FriendRemarkReq) (*dto.FriendResp, error) {
	var f model.Friendship
	if err := s.db.First(&f, friendshipID).Error; err != nil {
		return nil, errs.NewNotFound("好友请求不存在")
	}
	// 校验: 当前用户是该关系的一方
	if f.UserID != userID && f.FriendID != userID {
		return nil, errs.NewForbidden("无权处理该请求")
	}
	if f.Status == 1 {
		return nil, errs.New("已经是好友")
	}
	if f.Status == 2 {
		return nil, errs.New("该请求已被拒绝")
	}

	updates := map[string]interface{}{"status": 1}
	if req.RemarkName != nil && *req.RemarkName != "" {
		updates["remark_name"] = *req.RemarkName
	}
	if err := s.db.Model(&f).Updates(updates).Error; err != nil {
		return nil, err
	}
	// 重新加载
	s.db.First(&f, friendshipID)
	return s.toFriendResp(&f, userID), nil
}

// DeleteFriend 删除好友 (对齐 Java deleteFriend, 物理删除)。
func (s *FriendService) DeleteFriend(userID int64, friendshipID int64) error {
	var f model.Friendship
	if err := s.db.First(&f, friendshipID).Error; err != nil {
		return errs.NewNotFound("好友关系不存在")
	}
	if f.UserID != userID && f.FriendID != userID {
		return errs.NewForbidden("无权删除该好友关系")
	}
	return s.db.Delete(&f).Error
}

type userLite struct {
	username    string
	displayName string
	avatarURL   string
}

func (s *FriendService) loadUserLite(userID int64) (*userLite, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	var profile model.UserProfile
	displayName := user.Username
	if err := s.db.Where("user_id = ?", userID).First(&profile).Error; err == nil && profile.DisplayName != "" {
		displayName = profile.DisplayName
	}
	return &userLite{
		username:    user.Username,
		displayName: displayName,
		avatarURL:   derefStr(user.AvatarURL),
	}, nil
}

func (s *FriendService) toFriendResp(f *model.Friendship, viewerID int64) *dto.FriendResp {
	friendUID := f.FriendID
	if f.FriendID == viewerID {
		friendUID = f.UserID
	}
	friend, _ := s.loadUserLite(friendUID)
	resp := dto.FriendResp{
		ID:         f.ID,
		UserID:     f.UserID,
		FriendID:   f.FriendID,
		Status:     f.Status,
		RemarkName: f.RemarkName,
	}
	if friend != nil {
		resp.Username = friend.username
		resp.DisplayName = friend.displayName
		resp.AvatarURL = friend.avatarURL
		resp.OnlineStatus = s.token.ResolveOnlineStatus(friendUID)
	}
	resp.FriendUserID = friendUID
	return &resp
}
