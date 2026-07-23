package router

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/shturl/wa-gobackend/internal/config"
	"github.com/shturl/wa-gobackend/internal/handler"
	"github.com/shturl/wa-gobackend/internal/middleware"
	"github.com/shturl/wa-gobackend/internal/service"
	"github.com/shturl/wa-gobackend/pkg/result"
	"golang.org/x/exp/slog"
)

// Deps 路由装配所需的全部 handler/service。
type Deps struct {
	Cfg      *config.Config
	TokenSvc *service.TokenService
	AuthH    *handler.AuthHandler
	UserH    *handler.UserHandler
	FriendH  *handler.FriendHandler
	RoomH    *handler.RoomHandler
	ContentH *handler.ContentHandler
	AdapterH *handler.AdapterHandler
}

// New 构建带全部中间件 + 路由的 gin engine。
func New(deps Deps) *gin.Engine {
	gin.SetMode(deps.Cfg.Server.Mode)
	registerCustomValidators()
	r := gin.New()

	// 结构化访问日志 + panic recovery(对齐 Java GlobalExceptionHandler)。
	r.Use(ginLogger())
	r.Use(gin.RecoveryWithWriter(gin.DefaultErrorWriter))

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     deps.Cfg.CORS.AllowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		result.JSON(c, gin.H{"status": "up"})
	})

	api := r.Group("/api")

	// 公开路由组 (无鉴权)
	pub := api.Group("")
	// auth 的 register/login/refresh 是公开的; logout/me 在 handler 内自行解析 token
	deps.AuthH.RegisterRoutes(pub)
	deps.ContentH.RegisterPublicRoutes(pub)
	// 前端适配端点中, game/shop/quests/leaderboard 可公开查看
	if deps.AdapterH != nil {
		deps.AdapterH.RegisterPublicRoutes(pub)
	}

	// 鉴权路由组
	authed := api.Group("")
	authed.Use(middleware.RequireAuth(deps.TokenSvc))
	deps.UserH.RegisterRoutes(authed)
	deps.FriendH.RegisterRoutes(authed)
	deps.RoomH.RegisterRoutes(authed)
	deps.ContentH.RegisterAuthedRoutes(authed)
	// 前端适配端点中, user/{friends,points,achievements} 需鉴权
	if deps.AdapterH != nil {
		deps.AdapterH.RegisterAuthedRoutes(authed)
		// leaderboard 也走鉴权(前端调用时携带 token)
	}

	return r
}

// ginLogger 将 gin 访问日志导向 slog。
func ginLogger() gin.HandlerFunc {
	log := slog.With("component", "http")
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
		)
	}
}

// registerCustomValidators 注册自定义校验器。
// "username_valid": 字母+数字+下划线, 对齐 Java RegisterReq 正则 ^[A-Za-z0-9_]{4,50}$。
// (gin 内置 "alphanum" 不含下划线, 故自定义。)
func registerCustomValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("username_valid", func(fl validator.FieldLevel) bool {
			s := fl.Field().String()
			if len(s) < 4 || len(s) > 50 {
				return false
			}
			for i := 0; i < len(s); i++ {
				c := s[i]
				if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
					(c >= '0' && c <= '9') || c == '_') {
					return false
				}
			}
			return true
		})
	}
}
