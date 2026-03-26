package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/pkg/limiter"
	"github.com/gkyang/api-gateway/pkg/metrics"
)

// RateLimit RateLimit 限流中间件：接收限流器实例，判断是否放行请求
func RateLimit(l *limiter.TokenBucket) gin.HandlerFunc {
	return func(c *gin.Context) {

		// 豁免路径：健康检查和监控指标不受限流
		path := c.Request.URL.Path
		if path == "/health" || path == "/metrics" {
			c.Next()
			return
		}
		//尝试获取令牌
		if !l.Take() {
			// 记录限流次数
			metrics.IncRateLimitTotal(c.Request.URL.Path)

			// 限流返回： 429状态码 + 结构化响应
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code": 429,
				"msg":  "too many requests",
				"time": time.Now().Unix(),
				"path": c.Request.URL.Path,
				"ip":   c.ClientIP(),
			})
			c.Abort() // 中断后续处理
			return
		}
		//放行请求
		c.Next()
	}
}
