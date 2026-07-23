package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/errs"
	"github.com/shturl/wa-gobackend/pkg/result"
)

const (
	// CtxUserID 已认证用户 id 的 context key。
	CtxUserID = "currentUserID"
	// CtxAccessToken 当前请求的 access token。
	CtxAccessToken = "currentAccessToken"
)

// ExtractBearerToken 从 Authorization 头提取 Bearer token (对齐 Java extractBearerToken)。
func ExtractBearerToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return ""
	}
	if !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(auth, "Bearer ")
}

// RequireAuth 强制鉴权中间件: 解析 token -> 注入 userID。
// 失败返回 401 (对齐 Java requireUserIdFromAccessToken 抛 BusinessException)。
func RequireAuth(tokenSvc *service.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ExtractBearerToken(c)
		if token == "" {
			result.JSONError(c, errs.NewUnauthorized("登录态已失效"))
			c.Abort()
			return
		}
		userID, err := tokenSvc.ResolveUserID(token)
		if err != nil {
			result.JSONError(c, errs.NewUnauthorized("登录态已失效"))
			c.Abort()
			return
		}
		c.Set(CtxUserID, userID)
		c.Set(CtxAccessToken, token)
		// 异步更新心跳
		go tokenSvc.Heartbeat(token)
		c.Next()
	}
}

// CurrentUserID 从 context 取出已认证用户 id (handler 中使用)。
func CurrentUserID(c *gin.Context) int64 {
	v, exists := c.Get(CtxUserID)
	if !exists {
		return 0
	}
	id, _ := v.(int64)
	return id
}

// CurrentAccessToken 从 context 取出当前 access token。
func CurrentAccessToken(c *gin.Context) string {
	v, exists := c.Get(CtxAccessToken)
	if !exists {
		return ""
	}
	s, _ := v.(string)
	return s
}
