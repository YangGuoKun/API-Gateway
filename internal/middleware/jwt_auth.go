package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/internal/config"
	"github.com/gkyang/api-gateway/pkg/jwt"
)

// JWTAuth JWT鉴权中间件
func JWTAuth(cfg *config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 检查配置
		if cfg == nil || cfg.SecretKey == "" {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "JWT configuration is not available",
			})
			c.Abort()
			return
		}

		jwtManager := jwt.NewJWTManager(cfg)

		// 2. 检查是否是忽略路径
		path := c.Request.URL.Path
		for _, ignorePath := range cfg.IgnorePaths {
			if path == ignorePath || strings.HasPrefix(path, ignorePath+"/") {
				c.Next() // 继续执行后续中间件
				return
			}
		}
		// 3. 从Header获取令牌
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "Authorization header is empty",
			})
			c.Abort() // 中断请求，避免继续执行后续中间件
			return
		}

		// 4. 验证令牌格式（Bearer + 空格 + token）
		parts := strings.SplitN(authHeader, " ", 2)     // 按空格分隔，最多分隔两次
		if !(len(parts) == 2 && parts[0] == "Bearer") { // 校验令牌格式是否正确
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "Authorization header format must be Bearer {token}",
			})
			c.Abort() // 中断请求，避免继续执行后续中间件
			return
		}
		// 5. 解析并验证令牌
		claims, err := jwtManager.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "Invalid or expired JWT token: " + err.Error(),
			})
			c.Abort()
			return
		}

		// 6. 将用户信息放入Gin上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		// 7. 继续执行后续逻辑
		c.Next()

	}
}
