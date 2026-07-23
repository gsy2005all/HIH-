package service

import (
	"math/rand"
	"time"

	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/model"
	"github.com/shturl/wa-gobackend/pkg/errs"
	"gorm.io/gorm"
)

// RoomService 房间/邀请业务 (对齐 Java RoomServiceImpl, 含全部校验)。
type RoomService struct {
	db    *gorm.DB
	token *TokenService
}

func NewRoomService(db *gorm.DB, token *TokenService) *RoomService {
	return &RoomService{db: db, token: token}
}

// InviteFriend 发起房间邀请。
// 校验: 目标用户存在 / 双方是好友 / 被邀请方空闲(不在其它房间) / 3 分钟过期。
// 邀请会绑定邀请人当前所在的房间(若有), 接受时被邀请方加入该房间。
func (s *RoomService) InviteFriend(currentUserID int64, req dto.RoomInviteReq) (*model.RoomInvite, error) {
	friendID := req.FriendID
	if err := s.requireUser(friendID); err != nil {
		return nil, err
	}
	if err := s.requireFriend(currentUserID, friendID); err != nil {
		return nil, err
	}
	// 邀请人必须在自己创建的房间里(否则无处可邀请对方加入)
	myRoom := s.findActiveRoom(currentUserID)
	if myRoom == nil {
		return nil, errs.New("请先创建房间再邀请好友")
	}
	// 被邀请方须空闲(自动清理其残留房间)
	if err := s.requireOnlineAndIdle(friendID); err != nil {
		return nil, err
	}

	expiredAt := time.Now().Add(3 * time.Minute)
	invite := &model.RoomInvite{
		FromUserID: currentUserID,
		ToUserID:   friendID,
		RoomID:     &myRoom.ID,
		Status:     0,
		ExpiredAt:  &expiredAt,
	}
	if err := s.db.Create(invite).Error; err != nil {
		return nil, err
	}
	return invite, nil
}

// findActiveRoom 查找用户当前所在的活跃房间(left_at IS NULL)。无则 nil。
func (s *RoomService) findActiveRoom(userID int64) *model.GameRoom {
	var member model.RoomMember
	err := s.db.Where("user_id = ? AND left_at IS NULL", userID).First(&member).Error
	if err != nil {
		return nil
	}
	var room model.GameRoom
	if err := s.db.First(&room, member.RoomID).Error; err != nil {
		return nil
	}
	return &room
}

// ListReceivedInvites 查询当前用户收到的待处理房间邀请(status=0, 未过期)。
// 含邀请人用户名 + 房间号, 供前端展示通知。
func (s *RoomService) ListReceivedInvites(userID int64) ([]ReceivedInvite, error) {
	var invites []model.RoomInvite
	if err := s.db.Where("to_user_id = ? AND status = 0", userID).
		Order("created_at DESC").Find(&invites).Error; err != nil {
		return nil, err
	}
	result := make([]ReceivedInvite, 0, len(invites))
	for _, inv := range invites {
		// 过滤已过期的
		if inv.ExpiredAt != nil && time.Now().After(*inv.ExpiredAt) {
			continue
		}
		var fromUser model.User
		fromName := "未知用户"
		if err := s.db.First(&fromUser, inv.FromUserID).Error; err == nil {
			fromName = fromUser.Username
		}
		roomCode := ""
		if inv.RoomID != nil {
			var room model.GameRoom
			if err := s.db.First(&room, *inv.RoomID).Error; err == nil {
				roomCode = room.RoomCode
			}
		}
		result = append(result, ReceivedInvite{
			InviteID:     inv.ID,
			FromUserID:   inv.FromUserID,
			FromUsername: fromName,
			RoomID:       inv.RoomID,
			RoomCode:     roomCode,
			ExpiredAt:    inv.ExpiredAt,
		})
	}
	return result, nil
}

// ReceivedInvite 收到的房间邀请(前端展示用)。
type ReceivedInvite struct {
	InviteID     int64      `json:"inviteId"`
	FromUserID   int64      `json:"fromUserId"`
	FromUsername string     `json:"fromUsername"`
	RoomID       *int64     `json:"roomId,omitempty"`
	RoomCode     string     `json:"roomCode"`
	ExpiredAt    *time.Time `json:"expiredAt,omitempty"`
}

// AcceptInvite 接受邀请 -> 创建房间 + 2 成员 (对齐 Java acceptInvite)。
// AcceptInvite 接受房间邀请 -> 被邀请方加入邀请人的房间(invite.RoomID)。
// (改造: 不再新建房间, 而是加入邀请人已创建的房间。)
func (s *RoomService) AcceptInvite(currentUserID int64, inviteID int64) (*model.RoomInvite, error) {
	invite, err := s.requireInvite(inviteID)
	if err != nil {
		return nil, err
	}
	if invite.ToUserID != currentUserID {
		return nil, errs.New("无权处理该邀请")
	}
	if invite.Status != 0 {
		return nil, errs.New("邀请已处理")
	}
	// 已过期?
	if invite.ExpiredAt != nil && time.Now().After(*invite.ExpiredAt) {
		invite.Status = 3
		s.db.Model(invite).Updates(map[string]interface{}{"status": 3, "responded_at": time.Now()})
		return nil, errs.New("邀请已过期")
	}
	if invite.RoomID == nil {
		return nil, errs.New("邀请未关联房间")
	}
	// 校验目标房间仍存在且未满
	var room model.GameRoom
	if err := s.db.First(&room, *invite.RoomID).Error; err != nil {
		return nil, errs.New("房间不存在")
	}
	if room.Status != 0 {
		return nil, errs.New("房间已开始或已关闭")
	}
	// 清理被邀请方可能的残留房间, 再加入
	s.requireOnlineAndIdle(currentUserID)

	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 分配座位(房主是1, 被邀请方是2)
		if err := s.addRoomMember(tx, room.ID, currentUserID, 2); err != nil {
			return err
		}
		// 更新房间 player_count
		tx.Model(&room).Update("player_count", 2)

		now := time.Now()
		invite.Status = 1
		invite.RespondedAt = &now
		return tx.Model(invite).Updates(map[string]interface{}{
			"status":       1,
			"responded_at": now,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	// 重新加载
	s.db.First(invite, inviteID)
	return invite, nil
}

// RejectInvite 拒绝邀请 (对齐 Java rejectInvite)。
func (s *RoomService) RejectInvite(currentUserID int64, inviteID int64) (*model.RoomInvite, error) {
	invite, err := s.requireInvite(inviteID)
	if err != nil {
		return nil, err
	}
	if invite.ToUserID != currentUserID {
		return nil, errs.New("无权处理该邀请")
	}
	if invite.Status != 0 {
		return nil, errs.New("邀请已处理")
	}
	now := time.Now()
	invite.Status = 2
	invite.RespondedAt = &now
	if err := s.db.Model(invite).Updates(map[string]interface{}{"status": 2, "responded_at": now}).Error; err != nil {
		return nil, err
	}
	return invite, nil
}

// CreateRoom 当前用户主动创建一个房间, 返回房间信息。不强制邀请流程。
// (区别于 AcceptInvite 被动创建: 这里让玩家能先开房拿 roomCode 再分享。)
func (s *RoomService) CreateRoom(hostUserID int64) (*model.GameRoom, error) {
	if err := s.requireOnlineAndIdle(hostUserID); err != nil {
		return nil, err
	}
	room := s.createRoom(hostUserID)
	if err := s.db.Create(room).Error; err != nil {
		return nil, err
	}
	// 房主作为成员 1 加入
	if err := s.addRoomMember(s.db, room.ID, hostUserID, 1); err != nil {
		return nil, err
	}
	s.db.Model(room).Update("player_count", 1)
	room.PlayerCount = 1
	return room, nil
}

// JoinRoomByCode 按 roomCode 加入房间。
func (s *RoomService) JoinRoomByCode(userID int64, roomCode string) (*model.GameRoom, error) {
	if err := s.requireOnlineAndIdle(userID); err != nil {
		return nil, err
	}
	var room model.GameRoom
	if err := s.db.Where("room_code = ?", roomCode).First(&room).Error; err != nil {
		return nil, errs.NewNotFound("房间不存在")
	}
	if room.Status != 0 {
		return nil, errs.New("房间已开始或已关闭")
	}
	if room.PlayerCount >= room.MaxPlayers {
		return nil, errs.New("房间已满")
	}
	// 是否已在房内
	var existing model.RoomMember
	err := s.db.Where("room_id = ? AND user_id = ? AND left_at IS NULL", room.ID, userID).First(&existing).Error
	if err == nil {
		return &room, nil // 已在房内, 直接返回
	}
	// 分配座位(1 或 2)
	seatNo := int8(room.PlayerCount + 1)
	if err := s.addRoomMember(s.db, room.ID, userID, seatNo); err != nil {
		return nil, err
	}
	room.PlayerCount++
	s.db.Model(&room).Update("player_count", room.PlayerCount)
	return &room, nil
}

// GetRoom 查询房间详情(含成员)。
func (s *RoomService) GetRoom(roomID int64) (*RoomDetail, error) {
	var room model.GameRoom
	if err := s.db.First(&room, roomID).Error; err != nil {
		return nil, errs.NewNotFound("房间不存在")
	}
	var members []model.RoomMember
	s.db.Where("room_id = ? AND left_at IS NULL", roomID).Order("seat_no ASC").Find(&members)
	memberInfos := make([]RoomMemberInfo, 0, len(members))
	for _, m := range members {
		var u model.User
		name := "玩家" + intToStr(int(m.UserID))
		if s.db.First(&u, m.UserID).Error == nil {
			name = u.Username
		}
		memberInfos = append(memberInfos, RoomMemberInfo{
			UserID:       m.UserID,
			Username:     name,
			SeatNo:       m.SeatNo,
			DeptType:     m.DeptType,
			ReadyStatus:  m.ReadyStatus,
			OnlineStatus: m.OnlineStatus,
		})
	}
	return &RoomDetail{
		RoomID:      room.ID,
		RoomCode:    room.RoomCode,
		HostUserID:  room.HostUserID,
		Status:      room.Status,
		PlayerCount: room.PlayerCount,
		MaxPlayers:  room.MaxPlayers,
		Members:     memberInfos,
	}, nil
}

// ToggleReady 切换当前用户在房间内的准备状态。
func (s *RoomService) ToggleReady(userID int64, roomID int64) (*model.RoomMember, error) {
	var member model.RoomMember
	if err := s.db.Where("room_id = ? AND user_id = ? AND left_at IS NULL", roomID, userID).First(&member).Error; err != nil {
		return nil, errs.NewNotFound("你不在该房间内")
	}
	newReady := int8(1)
	if member.ReadyStatus == 1 {
		newReady = 0
	}
	if err := s.db.Model(&member).Update("ready_status", newReady).Error; err != nil {
		return nil, err
	}
	member.ReadyStatus = newReady
	// 两人都准备 -> 推进房间状态为"准备中"(1)
	var readyCount int64
	s.db.Model(&model.RoomMember{}).Where("room_id = ? AND ready_status = 1 AND left_at IS NULL", roomID).Count(&readyCount)
	var room model.GameRoom
	if s.db.First(&room, roomID).Error == nil && readyCount >= int64(room.MaxPlayers) && room.Status == 0 {
		s.db.Model(&room).Update("status", 1)
	}
	return &member, nil
}

// SelectDept 当前用户在房间内选择部门(sales/purchase)。
func (s *RoomService) SelectDept(userID int64, roomID int64, deptType string) (*model.RoomMember, error) {
	if deptType != "sales" && deptType != "purchase" {
		return nil, errs.New("部门只能为 sales 或 purchase")
	}
	var member model.RoomMember
	if err := s.db.Where("room_id = ? AND user_id = ? AND left_at IS NULL", roomID, userID).First(&member).Error; err != nil {
		return nil, errs.NewNotFound("你不在该房间内")
	}
	// 校验对方未选同部门(可选, 非强制)
	if err := s.db.Model(&member).Update("dept_type", deptType).Error; err != nil {
		return nil, err
	}
	member.DeptType = deptType
	return &member, nil
}

// LeaveRoom 当前用户离开房间。
func (s *RoomService) LeaveRoom(userID int64, roomID int64) error {
	now := time.Now()
	return s.db.Model(&model.RoomMember{}).
		Where("room_id = ? AND user_id = ? AND left_at IS NULL", roomID, userID).
		Update("left_at", now).Error
}

// --- DTO ---

// RoomDetail 房间详情(含成员)。
type RoomDetail struct {
	RoomID      int64            `json:"roomId"`
	RoomCode    string           `json:"roomCode"`
	HostUserID  int64            `json:"hostUserId"`
	Status      int8             `json:"status"`
	PlayerCount int              `json:"playerCount"`
	MaxPlayers  int              `json:"maxPlayers"`
	Members     []RoomMemberInfo `json:"members"`
}

// RoomMemberInfo 房间成员信息。
type RoomMemberInfo struct {
	UserID       int64  `json:"userId"`
	Username     string `json:"username"`
	SeatNo       int8   `json:"seatNo"`
	DeptType     string `json:"deptType"`
	ReadyStatus  int8   `json:"readyStatus"`
	OnlineStatus int8   `json:"onlineStatus"`
}

// --- 私有校验/工具 ---

func (s *RoomService) requireUser(userID int64) error {
	var count int64
	s.db.Model(&model.User{}).Where("id = ?", userID).Count(&count)
	if count == 0 {
		return errs.NewNotFound("用户不存在")
	}
	return nil
}

// requireFriend 校验双方是好友(status=1)。双向匹配。
func (s *RoomService) requireFriend(currentUserID, friendID int64) error {
	var count int64
	s.db.Model(&model.Friendship{}).
		Where("status = ? AND ((user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?))",
			1, currentUserID, friendID, friendID, currentUserID).
		Count(&count)
	if count == 0 {
		return errs.New("双方不是好友")
	}
	return nil
}

// requireOnlineAndIdle 空闲校验: 不在任何活跃房间中。
// 注: 原 Java 版要求"在线"(依赖 Redis 在线标记), 此处放宽 —— REST 客户端未必连接 WS,
// 仅校验"不在其它房间", 让纯 REST 也能开房/邀请。
// 另: 先清理该用户可能残留的"未离开"房间记录(如刷新页面未调 leaveRoom),
// 避免玩家被旧房间卡死无法开新房。
func (s *RoomService) requireOnlineAndIdle(userID int64) error {
	// 自动清理残留: 把该用户所有 left_at IS NULL 的成员记录标记为已离开
	now := time.Now()
	s.db.Model(&model.RoomMember{}).
		Where("user_id = ? AND left_at IS NULL", userID).
		Update("left_at", now)
	// 空闲校验: 不在任何活跃房间中(left_at IS NULL)
	var count int64
	s.db.Model(&model.RoomMember{}).
		Where("user_id = ? AND left_at IS NULL", userID).
		Count(&count)
	if count > 0 {
		return errs.New("用户正在其它房间中")
	}
	return nil
}

func (s *RoomService) requireInvite(inviteID int64) (*model.RoomInvite, error) {
	var invite model.RoomInvite
	if err := s.db.First(&invite, inviteID).Error; err != nil {
		return nil, errs.NewNotFound("邀请不存在")
	}
	return &invite, nil
}

func (s *RoomService) createRoom(hostUserID int64) *model.GameRoom {
	return &model.GameRoom{
		RoomCode:    generateRoomCode(),
		HostUserID:  hostUserID,
		Status:      0,
		PlayerCount: 0,
		MaxPlayers:  2,
	}
}

// generateRoomCode 6 位邀请码 (对齐 Java generateRoomCode)。
func generateRoomCode() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := r.Intn(900000) + 100000 // 100000..999999
	return intToStr(code)
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	negative := n < 0
	if negative {
		n = -n
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if negative {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func (s *RoomService) addRoomMember(tx *gorm.DB, roomID, userID int64, seatNo int8) error {
	member := &model.RoomMember{
		RoomID:       roomID,
		UserID:       userID,
		SeatNo:       seatNo,
		ReadyStatus:  0,
		OnlineStatus: 1,
		JoinedAt:     time.Now(),
	}
	return tx.Create(member).Error
}
