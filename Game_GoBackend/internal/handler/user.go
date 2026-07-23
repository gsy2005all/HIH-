package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/middleware"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/result"
)

// UserHandler 对齐 Java UserController (/api/users)。
type UserHandler struct {
	user *service.UserService
}

func NewUserHandler(user *service.UserService) *UserHandler {
	return &UserHandler{user: user}
}

func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	users.GET("/:id/profile", h.getProfile)
	users.PUT("/me/profile", h.updateMyProfile)
	users.GET("/:id/stats", h.getStats)
}

func (h *UserHandler) getProfile(c *gin.Context) {
	viewerID := middleware.CurrentUserID(c)
	targetID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.user.GetProfile(viewerID, targetID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *UserHandler) updateMyProfile(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	var req dto.UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.user.UpdateMyProfile(userID, req)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *UserHandler) getStats(c *gin.Context) {
	targetID, err := parseIDParam(c, "id")
	if err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.user.GetStats(targetID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}
