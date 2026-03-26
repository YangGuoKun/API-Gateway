package proxy

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"

	"github.com/afex/hystrix-go/hystrix"
	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/internal/config"
	"github.com/gkyang/api-gateway/pkg/loadbalance"
)

// RouteBalancer 每个路由配置对应一个负载均衡器
type RouteBalancer struct {
	Balancer *loadbalance.RoundRobin
	Config   config.RoutersConfig
}

// 全局路由负载均衡器映射表
var (
	routeBalancers = make(map[string]*RouteBalancer)
	balancerMutex  sync.RWMutex
)

// 新增：熔断降级的默认响应
func fallbackHandler(c *gin.Context, err error) {
	c.JSON(http.StatusServiceUnavailable, gin.H{
		"code":  503,
		"msg":   "service unavailable(circuit breaker open)",
		"error": err.Error(),
	})
}

// initCircuitBreaker 初始化熔断器配置（只需执行一次）
func initCircuitBreaker(routePath string) {
	hystrix.ConfigureCommand(routePath, hystrix.CommandConfig{
		Timeout:                3000, //请求超时时间
		MaxConcurrentRequests:  100,  //最大并发请求数
		ErrorPercentThreshold:  50,   // 错误率阈值（%），超过则熔断
		SleepWindow:            5000, //熔断器半开状态，休眠时间 (ms)
		RequestVolumeThreshold: 10,   //请求阈值，超过则熔断
	})
}

// getOrCreateBalancer 获取或创建路由对应的负载均衡器
func getOrCreateBalancer(route config.RoutersConfig) *loadbalance.RoundRobin {
	balancerMutex.RLock()
	if balancer, exists := routeBalancers[route.Path]; exists {
		balancerMutex.RUnlock()
		return balancer.Balancer
	}
	balancerMutex.RUnlock()

	// 双检锁，避免并发创建
	balancerMutex.Lock()
	defer balancerMutex.Unlock()

	// 再次检查是否已创建
	if balancer, exists := routeBalancers[route.Path]; exists {
		return balancer.Balancer
	}

	// 创建新的负载均衡器
	newBalancer := loadbalance.NewRoundRobin()
	routeBalancers[route.Path] = &RouteBalancer{
		Balancer: newBalancer,
		Config:   route,
	}

	// 初始化该路由的熔断器配置
	initCircuitBreaker(route.Path)

	return newBalancer
}

// ReverseProxy 反向代理核心函数：接收后端地址，返回Gin处理器
func ReverseProxy(route config.RoutersConfig) gin.HandlerFunc {
	// 在 ReverseProxy 函数开始处添加
	// fmt.Printf("反向代理被调用: %s %s\n", route.Method, route.Path)
	// 获取或创建该路由专用的负载均衡器
	balancer := getOrCreateBalancer(route)
	balancer.UpdateNodes(route.Targets)
	return func(c *gin.Context) {

		fmt.Println("SetupRoutes")

		// 选择后端节点：// 优先使用灰度地址，再优先用多节点，兼容单节点
		var target string
		if grayBackend, ok := c.Get("gray_backend"); ok {
			target = grayBackend.(string)
		} else {
			if len(route.Targets) > 0 {
				target = balancer.Select(route.Targets) // 轮询选择节点，这里就实现了负载均衡，所以的请求分摊到各个后端节点
				//target = route.Targets[0]
			} else {
				target = route.Target // 兼容单节点
			}
		}
		//1,解析后端服务地址
		targetURL, err := url.Parse(target)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "后端服务地址解析错误!invalid target url: " + err.Error(),
			})
			return
		}
		//2.封装反向代理逻辑为hystrix可执行函数,hystrix函数主要是执行反向代理逻辑
		proxyFunc := func() error {
			//创建反向代理对象
			proxy := httputil.NewSingleHostReverseProxy(targetURL)

			// 自定义错误捕获：记录后端连接失败
			proxyError := make(chan error, 1)
			proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
				// 把后端连接失败的错误传入通道
				proxyError <- err
				// 先返回502（hystrix捕获错误后会替换为503）
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte("proxy error: " + err.Error()))
			}

			//自定义请求转发规则
			proxy.Director = func(req *http.Request) {
				//设置请求头
				req.Header = c.Request.Header
				// 设置后端服务的Host
				req.Host = targetURL.Host
				// 设置协议、主机、路径（通配符路径）
				req.URL.Scheme = targetURL.Scheme
				req.URL.Host = targetURL.Host
				// req.URL.Path = c.Param("proxyPath") // 匹配/*proxyPath的路径
				// 正确计算后端路径：去掉网关前缀，保留剩余路径
				proxyPath := c.Param("proxyPath")
				if proxyPath == "" {
					// 如果没有通配符路径，使用原始路径去掉网关前缀
					req.URL.Path = c.Request.URL.Path[len(route.Path):]
					if req.URL.Path == "" {
						req.URL.Path = "/"
					}
				} else {
					// 使用通配符路径
					req.URL.Path = proxyPath
				}
				// 添加调试日志
				fmt.Printf("反向代理调试信息:\n")
				fmt.Printf("  原始请求路径: %s\n", c.Request.URL.Path)
				fmt.Printf("  路由前缀: %s\n", route.Path)
				fmt.Printf("  proxyPath参数: %s\n", c.Param("proxyPath"))
				fmt.Printf("  转发到后端路径: %s\n", req.URL.Path)
				fmt.Printf("  后端服务地址: %s\n", targetURL.String())
			}

			//  自定义响应处理
			proxy.ModifyResponse = func(resp *http.Response) error {
				// 添加网关标识头，方便后端排查问题
				resp.Header.Set("X-Gateway-Version", "v1.0.0")
				resp.Header.Set("X-Proxy-Server", "go-api-gateway")
				return nil
			}

			//转发请求
			proxy.ServeHTTP(c.Writer, c.Request)
			// 检查是否有代理错误
			select {
			case err := <-proxyError:
				// 把错误返回给hystrix，让它统计为失败
				return errors.New("proxy failed: " + err.Error())
			default:
				return nil
			}
		}

		// 3. 执行熔断逻辑
		// 为每个后端服务设置唯一的熔断器key(基于路由）
		// 使用路由路径作为熔断器 key，保证同一路由的所有节点共享熔断状态
		circuitKey := "proxy-" + route.Path
		//配置熔断器参数
		//hystrix.ConfigureCommand(circuitKey, hystrix.CommandConfig{
		//	Timeout:                3000, //请求超时时间
		//	MaxConcurrentRequests:  100,  //最大并发请求数
		//	ErrorPercentThreshold:  50,   // 错误率阈值（%），超过则熔断
		//	SleepWindow:            5000, //熔断器半开状态，休眠时间(ms)
		//	RequestVolumeThreshold: 10,   //请求阈值，超过则熔断
		//})

		err = hystrix.Do(circuitKey, proxyFunc, func(err error) error {
			//如果是多个后端服务，标记该后端服务为不健康
			//balancer.MarkNodeUnhealthy(target)
			// 熔断触发时执行降级逻辑
			fallbackHandler(c, err)
			return nil
		})
		// 4. 处理熔断执行过程中的错误
		if err != nil && c.Writer.Status() == http.StatusOK {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":  500,
				"msg":   "proxy execute failed",
				"error": err.Error(),
			})
		}
	}
}
