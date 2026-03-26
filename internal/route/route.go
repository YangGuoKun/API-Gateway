package route

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/internal/config"
	"github.com/gkyang/api-gateway/internal/middleware"
	"github.com/gkyang/api-gateway/internal/proxy"
	"github.com/gkyang/api-gateway/pkg/jwt"
	"github.com/gkyang/api-gateway/pkg/limiter"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// SetupRoutes 初始化所有路由：全局中间件 + 业务路由 + 健康检查
func SetupRoutes(engine *gin.Engine, cfg *config.Config, limiter *limiter.TokenBucket) {
	fmt.Println("=== SetupRoutes 函数被调用 ===")
	fmt.Printf("配置中的路由: %v\n", cfg.Routes)

	// 1. 注册全局中间件（所有请求都会经过）
	engine.Use(middleware.Logger())           // 日志
	engine.Use(middleware.RateLimit(limiter)) // 限流
	engine.Use(middleware.CORS(&cfg.CORS))    // 跨域

	// 如果配置了JWT，添加JWT鉴权中间件
	if cfg.JWT.SecretKey != "" {
		engine.Use(middleware.JWTAuth(&cfg.JWT))
	}
	engine.Use(middleware.GrayRelease()) // 加在JWT之后

	// 新增：监控指标接口（Prometheus 拉取数据）
	engine.GET("/metrics", gin.WrapH(promhttp.Handler()))
	// 登录接口（新增）
	engine.POST("/login", loginHandler(cfg))
	// 2. 健康检查接口（网关自身状态）
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "up",
			"version": "v1.0.0",
			"time":    time.Now().Format(time.RFC3339),
		})
	})
	println("init route success")

	// 3. 注册业务路由（从配置文件加载）
	// registerBusinessRoutes(engine, cfg.Routes)
	fmt.Printf("开始注册业务路由，路由数量: %d\n", len(cfg.Routes))
	registerBusinessRoutes(engine, cfg.Routes)
	fmt.Printf("业务路由注册完成\n")
}

// loginHandler 登录接口处理器
func loginHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 解析登录参数
		var loginReq struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
		}
		// 解析JSON参数，从请求体中获取登录参数
		if err := c.ShouldBindJSON(&loginReq); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "invalid request params: " + err.Error(),
			})
			return
		}

		// 2. 模拟验证用户名密码（实际项目中对接用户服务）
		if loginReq.Username != "admin" || loginReq.Password != "123456" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "username or password error",
			})
			return
		}

		// 3. 生成JWT令牌
		jwtManager := jwt.NewJWTManager(&cfg.JWT) // 创建JWT管理器
		// 生成JWT令牌
		token, err := jwtManager.GenerateToken("10001", loginReq.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "generate token failed: " + err.Error(),
			})
			return
		}

		// 4. 返回令牌
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "login success",
			"data": gin.H{
				"token":     token,
				"expire_at": time.Now().Add(cfg.JWT.ExpireTime).Unix(),
				"user_id":   "10001",
				"username":  loginReq.Username,
			},
		})
	}
}

// registerBusinessRoutes 注册配置文件中的业务路由
func registerBusinessRoutes(engine *gin.Engine, routes []config.RoutersConfig) {
	fmt.Println("=== registerBusinessRoutes 函数被调用 ===")
	fmt.Printf("传入的路由数量: %d\n", len(routes))

	for _, route := range routes {
		println("dsa")
		// 跳过禁用的路由
		if !route.Enable {
			continue
		}

		// 根据HTTP方法动态注册路由
		switch route.Method {
		case "GET":
			handler := func(c *gin.Context) {
				c.Set("route", route)
				proxy.ReverseProxy(route)(c)
			}
			engine.GET(route.Path+"/*proxyPath", handler)
		case "POST":
			handler := func(c *gin.Context) {
				c.Set("route", route)
				proxy.ReverseProxy(route)(c)
			}
			engine.POST(route.Path+"/*proxyPath", handler)
		case "ALL":
			handler := func(c *gin.Context) {
				c.Set("route", route)
				proxy.ReverseProxy(route)(c)
			}
			engine.Any(route.Path+"/*proxyPath", handler)
		}
	}
}
