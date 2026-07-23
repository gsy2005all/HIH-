package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/middleware"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/result"
)

// FriendHandler 对齐 Java FriendController (/api/friends)。
type FriendHandler struct {
	friend *service.FriendService
}

func NewFriendHandler(friend *service.FriendService) *FriendHandler {
	return &FriendHandler{friend: friend}
}

func (h *FriendHandler) RegisterRoutes(rg *gin.RouterGroup) {
	friends := rg.Group("/friends")
	friends.GET("", h.listMyFriends)
	friends.GET("/requests", h.listPendingRequests)
	friends.GET("/search", h.searchUser)
	friends.POST("/request", h.requestFriend)
	friends.PUT("/:id/accept", h.acceptFriend)
	friends.DELETE("/:id", h.deleteFriend)
}

func (h *FriendHandler) listMyFriends(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	resp, err := h.friend.ListMyFriends(userID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *FriendHandler) listPendingRequests(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	resp, err := h.friend.ListPendingRequests(userID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *FriendHandler) searchUser(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	keyword := c.Query("q")
	resp, err := h.friend.SearchUser(userID, keyword)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *FriendHandler) requestFriend(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	var req dto.FriendRequestReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.friend.RequestFriend(userID, req)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *FriendHandler) acceptFriend(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	friendshipID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	// body 可选(remarkName), 容忍空 body
	var req dto.FriendRemarkReq
	_ = c.ShouldBindJSON(&req)
	resp, err := h.friend.AcceptFriend(userID, friendshipID, req)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *FriendHandler) deleteFriend(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	friendshipID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	if err := h.friend.DeleteFriend(userID, friendshipID); err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, nil)
}
