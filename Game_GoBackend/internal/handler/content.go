package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/middleware"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/result"
)

// ContentHandler 对齐 Java TaskController / AchievementController / CustomerController。
type ContentHandler struct {
	content *service.ContentService
}

func NewContentHandler(content *service.ContentService) *ContentHandler {
	return &ContentHandler{content: content}
}

// RegisterPublicRoutes 无需鉴权的内容路由 (tasks / achievements 目录 / customers)。
func (h *ContentHandler) RegisterPublicRoutes(rg *gin.RouterGroup) {
	tasks := rg.Group("/tasks")
	tasks.GET("", h.listTasks)

	achievements := rg.Group("/achievements")
	achievements.GET("", h.listAchievements)

	customers := rg.Group("/customers")
	customers.GET("/current", h.getCurrentCustomer)
	customers.GET("", h.listCustomers)
}

// RegisterAuthedRoutes 需鉴权的内容路由 (/api/achievements/me)。
func (h *ContentHandler) RegisterAuthedRoutes(rg *gin.RouterGroup) {
	achievements := rg.Group("/achievements")
	achievements.GET("/me", h.listMyAchievements)
}

func (h *ContentHandler) listTasks(c *gin.Context) {
	taskType := c.Query("taskType")
	resp, err := h.content.ListTasks(taskType)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *ContentHandler) listAchievements(c *gin.Context) {
	category := c.Query("category")
	resp, err := h.content.ListAchievements(category)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *ContentHandler) listMyAchievements(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	resp, err := h.content.ListMyAchievements(userID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *ContentHandler) getCurrentCustomer(c *gin.Context) {
	resp, err := h.content.GetCurrentCustomer()
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *ContentHandler) listCustomers(c *gin.Context) {
	resp, err := h.content.ListCustomers()
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}
