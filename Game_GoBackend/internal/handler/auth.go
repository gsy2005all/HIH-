package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/dto"
	"github.com/shturl/wa-gobackend/internal/middleware"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/result"
)

// AuthHandler 对齐 Java AuthController (/api/auth)。
type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// RegisterRoutes 注册路由。public 标记的端点无需鉴权。
func (h *AuthHandler) RegisterRoutes(rg *gin.RouterGroup) {
	auth := rg.Group("/auth")
	auth.POST("/register", h.register)
	auth.POST("/login", h.login)
	auth.POST("/refresh", h.refresh)
	// logout / me 需要 token(从 header/body 提取)
	auth.POST("/logout", h.logout)
	auth.GET("/me", h.me)
}

func (h *AuthHandler) register(c *gin.Context) {
	var req dto.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.auth.Register(req)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *AuthHandler) login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.auth.Login(req)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *AuthHandler) refresh(c *gin.Context) {
	var req dto.RefreshTokenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		result.JSONError(c, err)
		return
	}
	resp, err := h.auth.Refresh(req)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}

func (h *AuthHandler) logout(c *gin.Context) {
	var req dto.RefreshTokenReq
	// body 可选: 对齐 Java @RequestBody(required=false) 行为, 容忍空 body
	_ = c.ShouldBindJSON(&req)
	accessToken := middleware.ExtractBearerToken(c)
	// logout 即使 token 失效也返回成功 (对齐 Java 行为)
	_ = h.auth.Logout(accessToken, req.RefreshToken)
	result.JSON(c, nil)
}

func (h *AuthHandler) me(c *gin.Context) {
	// me 使用轻量 extract: 直接从 token service 解析
	token := middleware.ExtractBearerToken(c)
	if token == "" {
		c.JSON(http.StatusOK, result.Fail(401, "登录态已失效"))
		return
	}
	userID, err := h.auth.ResolveUserIDByToken(token)
	if err != nil {
		c.JSON(http.StatusOK, result.Fail(401, "登录态已失效"))
		return
	}
	resp, err := h.auth.Me(userID)
	if err != nil {
		result.JSONError(c, err)
		return
	}
	result.JSON(c, resp)
}
