package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/middleware"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/result"
)

// RoomHandler 对齐 Java RoomController (/api/rooms)。
type RoomHandler struct {
	room *service.RoomService
}

func NewRoomHandler(room *service.RoomService) *RoomHandler {
	return &RoomHandler{room: room}
}

func (h *RoomHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rooms := rg.Group("/rooms")
	// 房间生命周期(静态路径优先, 避免 :id 冲突)
	rooms.POST("", h.createRoom)    // 创建房间
	rooms.POST("/join", h.joinRoom) // 按 roomCode 加入
	// 邀请流程
	rooms.POST("/invites", h.inviteFriend)                // 发起邀请
	rooms.GET("/invites/received", h.listReceivedInvites) // 我收到的邀请(通知)
	rooms.POST("/invites/:id/accept", h.acceptInvite)     // 接受邀请(加入对方房间)
	rooms.POST("/invites/:id/reject", h.rejectInvite)     // 拒绝邀请
	// 房间内操作(参数 :id)
	rooms.GET("/:id", h.getRoom)           // 房间详情
	rooms.PUT("/:id/ready", h.toggleReady) // 切换准备
	rooms.PUT("/:id/dept", h.selectDept)   // 选部门
	rooms.POST("/:id/leave", h.leaveRoom)  // 离开房间
}

// createRoomReq 创建房间请求(可选初始配置)。
type createRoomReq struct {
	MaxPlayers *int `json:"maxPlayers"`
}

func (h *RoomHandler) createRoom(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	room, err := h.room.CreateRoom(userID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, room)
}

// joinRoomReq 按 roomCode 加入房间。
type joinRoomReq struct {
	RoomCode string `json:"roomCode" binding:"required"`
}

func (h *RoomHandler) joinRoom(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	var req joinRoomReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	room, err := h.room.JoinRoomByCode(userID, req.RoomCode)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, room)
}

func (h *RoomHandler) getRoom(c *gin.Context) {
	roomID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	detail, err := h.room.GetRoom(roomID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, detail)
}

// selectDeptReq 选部门请求。
type selectDeptReq struct {
	DeptType string `json:"deptType" binding:"required"`
}

func (h *RoomHandler) toggleReady(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	roomID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	member, err := h.room.ToggleReady(userID, roomID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, member)
}

func (h *RoomHandler) selectDept(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	roomID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	var req selectDeptReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	member, err := h.room.SelectDept(userID, roomID, req.DeptType)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, member)
}

func (h *RoomHandler) leaveRoom(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	roomID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	if err := h.room.LeaveRoom(userID, roomID); err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, nil)
}

func (h *RoomHandler) inviteFriend(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	var req dto.RoomInviteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.room.InviteFriend(userID, req)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

// listReceivedInvites 查询当前用户收到的待处理房间邀请(通知)。
func (h *RoomHandler) listReceivedInvites(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	resp, err := h.room.ListReceivedInvites(userID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *RoomHandler) acceptInvite(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	inviteID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.room.AcceptInvite(userID, inviteID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *RoomHandler) rejectInvite(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	inviteID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.room.RejectInvite(userID, inviteID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}
