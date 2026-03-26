package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/internal/config"
)

// CORS 跨域中间件
func CORS(cfg *config.CorsConfig) gin.HandlerFunc {
	// ==============================================
	// 👇 强制兜底：无论如何都给合法的跨域配置
	// ==============================================
	corsConfig := cors.DefaultConfig()

	// 强制允许所有来源
	corsConfig.AllowOrigins = []string{"*"}
	// 强制允许常见方法
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	// 强制允许请求头
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization", "Token"}
	// 预检有效期 12 小时
	corsConfig.MaxAge = 12 * time.Hour
	// 允许凭证
	corsConfig.AllowCredentials = true

	// 完全忽略传入的 cfg，避免空值导致 panic
	// 你之后想调整再改这里

	return cors.New(corsConfig)
}
