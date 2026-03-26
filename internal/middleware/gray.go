package middleware

import (
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/internal/config"
)

/*
灰度发布（也称为金丝雀发布）是一种渐进式的软件发布策略，它允许新版本的应用逐步向用户群体开放，而不是一次性全部发布。这种策略的主要目的是：

灰度发布的核心价值
风险控制：如果新版本有问题，只影响部分用户
渐进验证：逐步验证新版本的稳定性和性能
快速回滚：发现问题时可以快速回滚到旧版本
用户体验：平滑过渡，避免大规模服务中断
*/

// GrayRelease 灰度发布中间件：根据灰度配置判断是否放行请求
func GrayRelease() gin.HandlerFunc {
	rand.Seed(time.Now().UnixNano())

	return func(c *gin.Context) {
		route, ok := c.Get("route")
		if !ok || route == nil {
			c.Next()
			return
		}

		cfg := route.(*config.RoutersConfig) // 获取路由配置
		// 只有当路由配置中启用了灰度发布功能时才会执行灰度发布逻辑
		if cfg.Gray == nil || !cfg.Gray.Enabled {
			c.Next()
			return
		}

		gray := cfg.Gray
		hit := false // 是否命中灰度发布规则

		//1. 指定用户：将特定用户（如测试人员、VIP用户）路由到新版本的应用，应用场景：内部测试、重点客户优先体验
		if len(gray.Users) > 0 {
			uid, _ := c.Get("user_id")
			if uid != nil {
				uidStr := uid.(string)
				for _, u := range gray.Users {
					if u == uidStr {
						hit = true
						break
					}
				}
			}
		}

		//2.请求头匹配，功能：根据HTTP请求头进行灰度控制，特定客户端版本（如 User-Agent: App-v2.0），特定渠道来源（如 X-Channel: beta）
		if !hit && gray.HeaderKey != "" && gray.HeaderVal != "" {
			val := c.Request.Header.Get(gray.HeaderKey)
			if val == gray.HeaderVal {
				hit = true
			}
		}

		//3.百分比流量，功能：按百分比随机分配流量到新版本的应用，应用场景：灰度发布、流量控制
		if !hit && gray.Percentage > 0 {
			r := rand.Intn(100)
			if r < gray.Percentage {
				hit = true
			}
		}

		//命中灰度-》覆盖转发地址
		if hit && gray.Backend != "" {
			c.Set("backend", gray.Backend) // 覆盖转发地址
		}

		c.Next()

	}

}
