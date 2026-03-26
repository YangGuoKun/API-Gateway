# 轻量级API网关项目

### 初始化项目：
    # 替换成你的模块名（建议用 github 用户名，如 github.com/xxx/api-gateway）
    go mod init github.com/your-name/api-gateway

## 目录结构

    api-gateway/
    ├── cmd/
    │   └── gateway/
    ├── configs/
    ├── internal/
    │   ├── config/
    │   ├── middleware/
    │   ├── proxy/
    │   ├── server/
    │   └── route/
    ├── pkg/
    │   ├── limiter/
    │   └── logger/
    ├── go.mod
    └── go.sum

核心说明：

- cmd/gateway：只放程序入口（main.go），不写业务逻辑，保证入口简洁；
- internal：存放项目核心业务代码，Go 编译器会限制外部包导入，保证代码安全性；
- pkg：存放可复用的工具包（如限流器），可被其他项目引用；
- configs：存放配置文件，统一管理。


## 1.配置文件

在 configs/ 目录下创建 gateway.yaml，写入以下内容：

    # 服务器配置
    server:
    port: "8080"          # 网关监听端口
    shutdown_timeout: 5s  # 优雅关闭超时时间
    # 限流配置
    limiter:
    rate: 100             # 每秒生成100个令牌
    burst: 20             # 令牌桶最大容量20
    # 路由规则
    routes:
    - path: "/api/user"
      target: "http://127.0.0.1:8081"  # 后端user服务地址
      method: "ALL"                    # 支持所有HTTP方法
      enabled: true                    # 启用该路由
      - path: "/api/order"
        target: "http://127.0.0.1:8082"
        method: "POST"
        enabled: true
    # 跨域配置
    cors:
    allow_origins: ["*"]
    allow_methods: ["GET", "POST", "PUT", "DELETE"]
    allow_headers: ["Origin", "Content-Type", "Authorization"]
    max_age: 12h

安装配置依赖：

    go get gopkg.in/yaml.v3

**核心说明**
- 结构体字段名首字母大写（Go 导出规则），yaml:"xxx" 标签与配置文件键名对应；
- LoadConfig 函数封装了文件读取和解析逻辑，对外只暴露这个函数，隐藏实现细节；
- 配置结构体拆分细化，每个模块对应一个子结构体，符合「单一职责」原则。


## 2.令牌桶限流器

**目标：**实现网关的核心限流功能（令牌桶算法），作为公共工具包，供中间件使用。

**核心说明**
- 令牌桶算法：每秒生成固定数量的令牌，请求来临时先拿令牌，拿到则处理，拿不到则限流；
- chan struct{} 作为令牌（空结构体不占内存），sync.RWMutex 保证并发安全；
- start() 协程后台持续生成令牌，Stop() 用于优雅关闭，避免协程泄露；
- 限流器放在 pkg 下，因为它是通用工具，可被其他项目复用。

**验证思路：**

后续步骤集成中间件后，可通过压测工具（如 ab）测试：每秒超过 100 个请求时，返回 429 限流错误。

## 3.实现核心中间件（日志、限流、跨域）
**目标：** 实现日志中间件、限流中间件、跨域中间件，并集成到主程序中。

**安装Gin框架**

    go get github.com/gin-gonic/gin
    go get github.com/gin-contrib/cors

**核心说明**

- 中间件采用「函数返回 HandlerFunc」的设计，可传入自定义参数（如限流器、跨域配置），灵活性更高；
- c.Next() 执行后续逻辑，c.Abort() 终止请求链（限流时必须终止）；
- 跨域中间件基于配置文件动态生成规则，避免硬编码，符合生产规范。

## 4.实现反向代理核心逻辑
**目标：** 实现网关的核心功能 —— 将请求转发到后端服务，处理请求 / 响应的自定义逻辑。

**核心说明**

- httputil.NewSingleHostReverseProxy 是 Go 标准库的反向代理实现，简化了转发逻辑；
- Director 函数自定义请求转发规则：传递请求头、修正路径 / 主机，保证后端服务能正确识别请求；
- ModifyResponse 可修改响应头，添加网关标识，方便问题排查；
- ErrorHandler 处理代理过程中的错误（如后端服务不可达），返回友好提示。

## 5.实现路由管理模块
**目标：** 实现路由管理模块，将配置文件解析为路由规则。

**核心说明**

- SetupRoutes 封装所有路由逻辑，对外只暴露这一个函数，简化调用；
- 全局中间件注册在最前面，保证所有请求都经过日志、限流、跨域处理；
- 健康检查接口是网关的「心跳」，运维可通过这个接口监控网关状态；
- 业务路由从配置文件加载，支持动态扩展（新增路由只需改配置，无需改代码）。

## 6，实现服务启动 & 优雅关闭模块

**目标** ：封装网关的启动逻辑，实现服务启动 & 优雅关闭模块，保证服务正常启动和关闭。

**核心说明**

- gin.SetMode(gin.ReleaseMode)：生产模式下禁用 Gin 的调试日志，提升性能；
- 异步启动 ListenAndServe()：避免阻塞优雅关闭的信号监听；
- signal.Notify 监听系统退出信号（Ctrl+C、kill），保证服务能正常退出；
- srv.Shutdown(ctx)：优雅关闭 HTTP 服务，等待正在处理的请求完成后再退出；
- defer tb.Stop()：程序退出时停止令牌生成协程，避免协程泄露。

## 7，编写入口文件&运行测试
**目标**：编写程序入口（main.go），整合所有模块，启动网关并验证核心功能。

### 启动网关

    go run cmd/gateway/main.go

正常情况下，会输出：✅ Gateway server started on port 8080

验证健康检查

    curl http://127.0.0.1:8080/health

预计输出：

    {"status":"up","time":"2026-03-18T10:00:00+08:00","version":"v1.0.0"}

**核心说明**

- 入口文件 main.go 只做两件事：加载配置 + 启动服务，逻辑极简，符合生产规范；
- 所有业务逻辑都封装在 internal 和 pkg 中，入口文件不写业务逻辑，便于维护。

## 总结（核心步骤回顾）

- 项目初始化：搭建生产级目录结构，初始化 Go 模块，为后续开发打基础；
- 配置模块：设计 YAML 配置，实现配置解析函数，统一管理网关配置；
- 限流器工具：基于令牌桶算法实现通用限流器，保证并发安全；
- 中间件模块：实现日志、限流、跨域中间件，封装通用能力；
- 反向代理：基于 Go 标准库实现请求转发，自定义请求 / 响应处理；
- 路由管理：封装路由注册逻辑，加载配置中的路由规则，添加健康检查；
- 服务启动：实现优雅关闭，监听系统信号，保证服务平稳退出；
- 运行测试：编写入口文件，验证健康检查、限流、转发核心功能。


      客户端请求
      ↓
      [1] 日志中间件 → 记录请求信息
      ↓
      [2] 限流中间件 → 获取令牌（失败则返回 429）
      ↓
      [3] 跨域中间件 → 处理 CORS 预检请求
      ↓
      [4] 路由匹配 → 找到对应的业务路由
      ↓
      [5] 反向代理 → 转发到后端服务
      ↓
      后端服务响应
      ↓
      [6] 修改响应头 → 添加网关标识
      ↓
      [7] 返回给客户端

### **✅ 项目特点总结**
1. 模块化设计：每个功能独立封装，职责清晰
2. 生产级规范：
   - 入口文件极简（不写业务逻辑）
   - 配置与代码分离
   - 优雅关闭机制
   - 并发安全保证
3. 可扩展性强：
   - 新增路由只需修改配置文件
   - 中间件采用函数式编程，易于组合
   - 工具包放在 pkg 下可被复用
4. 性能优化：
   - Gin 高性能框架
   - Release 模式禁用调试日志
   - 令牌桶算法高效限流

## 进阶步骤 1：实现熔断降级（防止后端服务雪崩）
 **目标**：当后端服务异常（超时 / 错误率高）时，网关自动熔断，返回降级响应，避免请求堆积导致网关 / 后端服务雪崩。
 
**核心原理**
 熔断器（Circuit Breaker）是一种用于保护系统免受高流量、高错误率、高延迟的请求所导致的系统wide failures的策略。
 
基于熔断器模式：
- 关闭状态：正常转发请求。统计错误率/超时；
- 打开状态：后端异常时，直接返回降级响应，不转发请求；
- 半开状态：一段时间后尝试转发少量请求，判断是否恢复。

**1.1 安装熔断依赖：**

      #安装 hystrix-go（Go 生态最成熟的熔断器库）
      go get github.com/afex/hystrix-go/hystrix

**1.2 扩展反向代理模块（集成熔断）**

修改 internal/proxy/proxy.go，在反向代理逻辑中集成熔断：

      package proxy
      
      import (
      "net/http"
      "net/http/httputil"
      "net/url"
      
          "github.com/afex/hystrix-go/hystrix"
          "github.com/gin-gonic/gin"
      )
      
      // 新增：熔断降级的默认响应
      func fallbackHandler(c *gin.Context, err error) {
      c.JSON(http.StatusServiceUnavailable, gin.H{
      "code":  503,
      "msg":   "service unavailable (circuit breaker open)",
      "error": err.Error(),
      })
      }
      
      // 改造 ReverseProxy 函数，集成熔断
      func ReverseProxy(target string) gin.HandlerFunc {
      // 为每个后端服务设置唯一的熔断器key（基于target）
      circuitKey := "proxy-" + target
      
          // 配置熔断器参数
          hystrix.ConfigureCommand(circuitKey, hystrix.CommandConfig{
              Timeout:                3000,  // 请求超时时间（ms）
              MaxConcurrentRequests:  100,   // 最大并发请求数
              ErrorPercentThreshold:  50,    // 错误率阈值（%），超过则熔断
              SleepWindow:            5000,  // 熔断后休眠时间（ms），之后进入半开状态
              RequestVolumeThreshold: 20,    // 统计窗口内最小请求数（低于则不触发熔断）
          })
      
          return func(c *gin.Context) {
              // 1. 解析后端服务地址
              targetURL, err := url.Parse(target)
              if err != nil {
                  c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid target url: " + err.Error()})
                  return
              }
      
              // 2. 封装反向代理逻辑为 hystrix 可执行函数
              proxyFunc := func() error {
                  // 创建反向代理
                  proxy := httputil.NewSingleHostReverseProxy(targetURL)
                  // 自定义请求转发规则（保留原有逻辑）
                  proxy.Director = func(req *http.Request) {
                      req.Header = c.Request.Header
                      req.Host = targetURL.Host
                      req.URL.Scheme = targetURL.Scheme
                      req.URL.Host = targetURL.Host
                      req.URL.Path = c.Param("proxyPath")
                  }
                  // 自定义响应（保留原有逻辑）
                  proxy.ModifyResponse = func(resp *http.Response) error {
                      resp.Header.Set("X-Gateway-Version", "v1.0.0")
                      resp.Header.Set("X-Proxy-Server", "go-api-gateway")
                      return nil
                  }
                  // 转发请求
                  proxy.ServeHTTP(c.Writer, c.Request)
                  return nil
              }
      
              // 3. 执行熔断逻辑
              err = hystrix.Do(circuitKey, proxyFunc, func(err error) error {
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

**1.3 验证熔断功能**

模拟后端服务异常：

- 停止你之前用于测试的 8081 后端服务（user-server.go）；

- 用 Postman 发起请求：http://127.0.0.1:8080/api/user/info；

**观察结果：**

- 前 20 次请求（RequestVolumeThreshold）会返回 502/503（后端不可达）；
- 超过 20 次后，熔断器触发，直接返回降级响应：{"code":503,"msg":"service unavailable (circuit breaker open)"}；
- 等待 5 秒（SleepWindow）后，尝试再次请求，熔断器进入半开状态，若后端仍不可达，再次进入打开状态。

**核心说明**
- 每个后端服务对应一个独立的熔断器（基于 target 生成 circuitKey），互不影响；
- 熔断参数可根据业务调整（如 Timeout 设为后端服务的超时阈值）；
- 降级响应可自定义（如返回缓存数据、默认提示等），适配不同业务场景。


## 进阶步骤 2：实现负载均衡（支持多后端服务节点）

**目标**：网关支持配置多个后端服务节点，实现轮询负载均衡，提升后端服务的可用性和吞吐量。

**核心原理**
      
      轮询算法：维护一个计数器，每次请求选择下一个后端节点，循环往复。

### 操作步骤

(这里加入负载均衡，由于开始对熔断器的设计逻辑没考虑到负载均衡，所以代码有所改动)

**2.1 改造配置文件（支持多节点）**

修改 configs/gateway.yaml，为路由添加多后端节点：

      server:
      port: "8080"
      shutdown_timeout: 5s
      limiter:
      rate: 100
      burst: 20
      routes:
      - path: "/api/user"
        # 替换为多节点配置
        targets:
         - "http://127.0.0.1:8081"
         - "http://127.0.0.1:8082" # 新增第二个user服务节点
           method: "ALL"
           enabled: true
        - path: "/api/order"
          target: "http://127.0.0.1:8083"
          method: "POST"
          enabled: true
          cors:
          allow_origins: ["*"]
          allow_methods: ["GET", "POST", "PUT", "DELETE"]
          allow_headers: ["Origin", "Content-Type", "Authorization"]
          max_age: 12h

**2.2 改造配置结构体（适配多节点）**

修改 internal/config/config.go，新增多节点字段：

      // 路由配置
      type RouteConfig struct {
         Path     string   `yaml:"path"`
         Target   string   `yaml:"target"`  // 兼容单节点
         Targets  []string `yaml:"targets"` // 新增：多节点
         Method   string   `yaml:"method"`
         Enabled  bool     `yaml:"enabled"`
      }

**2.3 新增负载均衡工具包**


- 模块化：将负载均衡器和路由配置绑定，便于扩展
- 可扩展性：后续可以轻松添加其他负载均衡算法（如加权轮询、一致性哈希等）
- 线程安全：使用读写锁优化并发性能
- 添加节点健康检查机制

在 pkg/loadbalance/ 目录下创建 round_robin.go：
      
      package loadbalance
      
      import (
         "sync"
         "sync/atomic"
      )
      
      // BackendNode 后端节点信息
      type BackendNode struct {
         Address string
         Healthy bool // 健康状态
         Weight  int  // 权重（用于加权轮询）
      }
      
      // RoundRobin 轮询算法：轮询负载均衡器
      type RoundRobin struct {
         index uint32        //原子计数器，保证并发安全
         nodes []BackendNode // 节点列表
         mu    sync.RWMutex  // 保护 nodes 的读写锁
      }
      
      // NewRoundRobin 创建轮询负载均衡器
      func NewRoundRobin() *RoundRobin {
         return &RoundRobin{
            index: 0,
            nodes: make([]BackendNode, 0),
         }
      }
      
      // UpdateNodes 更新节点列表（支持动态添加/删除节点）
      func (rr *RoundRobin) UpdateNodes(addresses []string) {
         rr.mu.Lock()
         defer rr.mu.Unlock()
      
         // 保留原有节点的权重信息
         oldNodes := make(map[string]BackendNode)
         for _, node := range rr.nodes {
            oldNodes[node.Address] = node
         }
      
         // 构建新节点列表
         newNodes := make([]BackendNode, 0, len(addresses))
         for _, addr := range addresses {
            node := BackendNode{
               Address: addr,
               Healthy: true,
               Weight:  1,
            }
            // 保留原有节点的状态
            if oldNode, exists := oldNodes[addr]; exists {
               node.Weight = oldNode.Weight
            }
            newNodes = append(newNodes, node)
         }
      
         rr.nodes = newNodes
      }
      
      // MarkNodeUnhealthy 标记节点为不健康
      func (rr *RoundRobin) MarkNodeUnhealthy(address string) {
         rr.mu.Lock()
         defer rr.mu.Unlock()
      
          for i, node := range rr.nodes {
              if node.Address == address {
                  rr.nodes[i].Healthy = false
                  break
              }
          }
      }
      
      // MarkNodeHealthy 标记节点为健康
      func (rr *RoundRobin) MarkNodeHealthy(address string) {
         rr.mu.Lock()
         defer rr.mu.Unlock()
      
          for i, node := range rr.nodes {
              if node.Address == address {
                  rr.nodes[i].Healthy = true
                  break
              }
          }
      }
      
      func (rr *RoundRobin) Select(nodes []string) string {
     
          if len(nodes) == 0 {
              return ""
          }
      
          // 关键修复：先确保 nodes 已同步到 rr.nodes
          rr.mu.Lock()
          if len(rr.nodes) == 0 || len(rr.nodes) != len(nodes) {
              // 初始化或重新同步节点列表
              rr.nodes = make([]BackendNode, 0, len(nodes))
              for _, addr := range nodes {
                  rr.nodes = append(rr.nodes, BackendNode{
                      Address: addr,
                      Healthy: true, // 初始化时默认为健康节点
                      Weight:  1,
                  })
              }
          }
          rr.mu.Unlock()
      
          // 读取节点列表进行轮询
          rr.mu.RLock()
          currentNodes := rr.nodes
          rr.mu.RUnlock()
      
          // 尝试找到健康的节点
          maxAttempts := len(currentNodes)
          println("maxAttempts:", maxAttempts)
          for attempt := 0; attempt < maxAttempts; attempt++ {
              // 原子计数器自增，取模实现轮询
              idx := atomic.AddUint32(&rr.index, 1) % uint32(len(currentNodes))
              target := currentNodes[idx]
      
              // 检查节点健康状态
              if target.Healthy {
                  return target.Address
              }
          }
      
          // 如果没有健康节点，返回第一个节点（降级处理）
          // 降级处理：如果没有健康节点，返回第一个节点
          // 这样可以让请求继续尝试访问，有可能节点已经恢复
          if len(currentNodes) > 0 {
              return currentNodes[0].Address
          }
          return ""
      }

**步骤 2.4.2 改造代理模块（加载多节点）**

为每个路由创建独立的负载均衡器实例

实现：
- 使用 map[string]*RouteBalancer 存储每个路由的负载均衡器
- 使用 sync.RWMutex 保证并发安全
- 使用双检锁模式避免重复创建

修改 internal/proxy/proxy.go，初始化负载均衡器并选择节点：

      package proxy
      
      import (
      "errors"
      "net/http"
      "net/http/httputil"
      "net/url"
      "sync"
      
          "github.com/afex/hystrix-go/hystrix"
          "github.com/gin-gonic/gin"
          "github.com/gkyang/api-gateway/internal/config"
          "github.com/gkyang/api-gateway/pkg/loadbalance"
      )
      
      // 每个路由配置对应一个负载均衡器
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
         // 获取或创建该路由专用的负载均衡器
         balancer := getOrCreateBalancer(route)
         balancer.UpdateNodes(route.Targets)
         return func(c *gin.Context) {
         
            // 选择后端节点：优先用多节点，兼容单节点
            var target string
            if len(route.Targets) > 0 {
               target = balancer.Select(route.Targets) // 轮询选择节点，这里就实现了负载均衡，所以的请求分摊到各个后端节点
                     //target = route.Targets[0]
            } else {
               target = route.Target // 兼容单节点
            }
            //1,解析后端服务地址
            targetURL, err := url.Parse(target)
            if err != nil {
               c.JSON(http.StatusInternalServerError, gin.H{
               "error": "后端服务地址解析错误!invalid target url: " + err.Error(),
               })
               return
            }
            //2.封装反向代理逻辑为hystrix可执行函数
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
                  req.URL.Path = c.Param("proxyPath") // 匹配/*proxyPath的路径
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
            err = hystrix.Do(circuitKey, proxyFunc, func(err error) error {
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

**2.5 验证负载均衡功能**

启动多个后端节点：

- 启动 8081 端口的 user 服务：go run user-server.go（修改代码返回 {"node":"8081","name":"test user"}）；
- 复制一份 user-server.go，修改端口为 8082，启动：go run user-server-8082.go（返回 {"node":"8082","name":"test user"}）；

测试请求：
- 多次访问 http://127.0.0.1:8080/api/user/info；
- 观察返回结果，会交替出现 node:8081 和 node:8082，说明轮询负载均衡生效。

核心说明
- 原子计数器 atomic.Uint32 保证并发安全，避免多协程竞争 index；
- 兼容单节点配置（原有 target 字段），不影响已有路由；
- 可扩展其他负载均衡算法（如加权轮询、一致性哈希），只需替换 loadbalance 包的实现。

## 阶步骤 3：集成 Prometheus 监控（可视化指标）

集成 Prometheus 监控，可实时查看各节点的请求数、错误数、响应时间、QPS 等指标。

**目标**

暴露网关核心监控指标（QPS、响应时间、错误率、熔断器状态、限流次数），实现可视化监控。

### 操作步骤
   **3.1 安装 Prometheus依赖**

      # 安装 Prometheus Go 客户端
      go get github.com/prometheus/client_golang/prometheus
      go get github.com/prometheus/client_golang/prometheus/promhttp

   **3.2 新增监控指标工具包**

在 pkg/metrics/ 目录下创建 metrics.go：


      package metrics
      
      import (
         "github.com/prometheus/client_golang/prometheus"
         "github.com/prometheus/client_golang/prometheus/promauto"
      )
      
      // 定义监控指标
      var (
         // 1. 请求总数（按路径、方法、状态码分类）
         requestTotal = promauto.NewCounterVec(
            prometheus.CounterOpts{
               Name: "api_gateway_requests_total",
               Help: "Total number of requests processed by the gateway",
            },
            []string{"path", "method", "status"},
         )
      
          // 2. 请求耗时（直方图，按路径分类）
          requestDuration = promauto.NewHistogramVec(
              prometheus.HistogramOpts{
                  Name:    "api_gateway_request_duration_seconds",
                  Help:    "Duration of requests processed by the gateway",
                  Buckets: prometheus.DefBuckets, // 默认分桶：0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10
              },
              []string{"path"},
          )
      
          // 3. 限流次数（按路径分类）
          rateLimitTotal = promauto.NewCounterVec(
              prometheus.CounterOpts{
                  Name: "api_gateway_rate_limit_total",
                  Help: "Total number of rate limited requests",
              },
              []string{"path"},
          )
      
          // 4. 熔断器状态（按后端服务分类：0=关闭，1=打开，2=半开）
          circuitBreakerState = promauto.NewGaugeVec(
              prometheus.GaugeOpts{
                  Name: "api_gateway_circuit_breaker_state",
                  Help: "State of the circuit breaker (0=closed, 1=open, 2=half-open)",
              },
              []string{"backend"},
          )
      )
      
      // 记录请求总数
      func IncRequestTotal(path, method, status string) {
         requestTotal.WithLabelValues(path, method, status).Inc()
      }
      
      // 记录请求耗时
      func ObserveRequestDuration(path string, duration float64) {
         requestDuration.WithLabelValues(path).Observe(duration)
      }
      
      // 记录限流次数
      func IncRateLimitTotal(path string) {
         rateLimitTotal.WithLabelValues(path).Inc()
      }
      
      // 设置熔断器状态
      func SetCircuitBreakerState(backend string, state float64) {
         circuitBreakerState.WithLabelValues(backend).Set(state)
      }


**3.3 改造中间件（埋点监控指标）**

**3.3.1 改造日志中间件（记录请求总数 / 耗时）**

修改 internal/middleware/logger.go：
      package middleware
      
      import (
      "strconv"
      "time"
      
          "github.com/gin-gonic/gin"
          // 替换为你的模块名
          "github.com/your-name/api-gateway/pkg/metrics"
      )
      
      func Logger() gin.HandlerFunc {
         return func(c *gin.Context) {
            start := time.Now()
            
            c.Next()
            // 记录监控指标
            cost := time.Since(start).Seconds()
            path := c.Request.URL.Path
            method := c.Request.Method
            status := strconv.Itoa(c.Writer.Status())
            
            // 1. 记录请求总数
            metrics.IncRequestTotal(path, method, status)
            // 2. 记录请求耗时
            metrics.ObserveRequestDuration(path, cost)
            
                    // 原有日志逻辑不变...
         }
      }

**3.3.2 改造限流中间件（记录限流次数）**

修改 internal/middleware/ratelimit.go：

      package middleware
      
      import (
      "net/http"
      "time"
      
          "github.com/gin-gonic/gin"
          // 替换为你的模块名
          "github.com/your-name/api-gateway/pkg/limiter"
          "github.com/your-name/api-gateway/pkg/metrics"
      )
      
      func RateLimit(l *limiter.TokenBucket) gin.HandlerFunc {
         return func(c *gin.Context) {
            if !l.Take() {
            // 记录限流次数
               metrics.IncRateLimitTotal(c.Request.URL.Path)
               
               c.JSON(http.StatusTooManyRequests, gin.H{
                  "code":  429,
                  "msg":   "too many requests, please try again later",
                  "time":  time.Now().Unix(),
                  "path":  c.Request.URL.Path,
                  "ip":    c.ClientIP(),
               })
               c.Abort()
               return
            }
            c.Next()
         }
      }

**3.4 暴露监控指标接口**

修改 internal/route/route.go，新增 /metrics 接口：

      package route
      
      import (
      "net/http"
      "time"
      
          "github.com/gin-gonic/gin"
          // 新增：导入promhttp
          "github.com/prometheus/client_golang/prometheus/promhttp"
          // 替换为你的模块名
          "github.com/your-name/api-gateway/internal/config"
          "github.com/your-name/api-gateway/internal/middleware"
          "github.com/your-name/api-gateway/internal/proxy"
          "github.com/your-name/api-gateway/pkg/limiter"
          "github.com/your-name/api-gateway/pkg/loadbalance"
      )
      
      var rr = loadbalance.NewRoundRobin()
      
      func SetupRoutes(engine *gin.Engine, cfg *config.Config, limiter *limiter.TokenBucket) {
      // 原有中间件逻辑不变...
      
          // 新增：监控指标接口（Prometheus 拉取数据）
          engine.GET("/metrics", gin.WrapH(promhttp.Handler()))
      
          // 健康检查接口不变...
      
          // 业务路由不变...
      }

**3.5 验证监控指标**

- 启动网关：go run cmd/gateway/main.go；
- 访问监控接口：http://127.0.0.1:8080/metrics；

观察结果：
   - 能看到 api_gateway_requests_total、api_gateway_request_duration_seconds、api_gateway_rate_limit_total 等指标；
   - 发起几次请求 / 限流请求后，指标数值会递增。

**核心说明**

- 监控指标遵循 Prometheus 最佳实践，按维度（路径、方法、状态码）分类，便于精细化分析；
- /metrics 接口是 Prometheus 标准拉取接口，无需额外开发；
- 可扩展更多指标（如熔断器状态、负载均衡节点选择次数），只需在对应模块埋点。

### 总结（进阶功能核心回顾）
 1. 熔断降级：集成 hystrix-go 实现熔断器模式，防止后端服务异常导致网关雪崩，核心是为每个后端服务配置独立的熔断规则；
 2. 负载均衡：基于轮询算法实现多后端节点转发，用原子计数器保证并发安全，兼容单节点配置；
 3. Prometheus 监控：通过埋点核心指标（请求数、耗时、限流次数），暴露标准 /metrics 接口，支持可视化监控，体现可观测性能力。

 ## 扩展实现：配置动态更新（ETCD）+ JWT 鉴权

 1. 安装 ETCD（本地测试）-----忽略，网上有方法教程
 2. 验证ETCD

         #查看ETCD版本（验证启动成功）
         etcdctl version
         #设置测试键值（验证可写）
         etcdctl put /api-gateway/config '{"server":{"port":"8080"}}'
         #获取测试键值（验证可读）
         etcdctl get /api-gateway/config

3. 安装需要的依赖包


         #ETCD客户端
         go get go.etcd.io/etcd/client/v3
         #JWT工具包
         go get github.com/golang-jwt/jwt/v5
         #时间处理工具（解析ETCD超时）
         go get github.com/pkg/errors

### 模块 1：配置动态更新（接入 ETCD）

**核心思路**

- ETCD 存储网关完整配置（替代本地 YAML，或与 YAML 互补）；
- 网关启动时从 ETCD 加载配置；
- 网关启动后监听 ETCD 配置节点的变化，配置更新时自动刷新内存中的配置，无需重启网关。

步骤 1：封装 ETCD 客户端（internal/config/etcd_client.go）


      // EtcdConfig ETCD客户端配置
      type EtcdConfig struct {
         Endpoints []string      `yaml:"endpoints"` // ETCD节点地址，如["127.0.0.1:2379"]
         Prefix    string        `yaml:"prefix"`    // 配置前缀，如"/api-gateway/config"
         Timeout   time.Duration `yaml:"timeout"`   // 连接超时时间
      }

      // EtcdClient ETCD客户端封装
      type EtcdClient struct {
         client  *clientv3.Client
         prefix  string
         timeout time.Duration
      }
      ....具体查看internal/config/etcd_client.go文件

步骤 2：改造配置结构体（兼容 ETCD 配置，internal/config/config.go）

      // 根配置结构体（新增ETCD配置）
      type Config struct {
         Server  ServerConfig  `yaml:"server" json:"server"`
         Limiter LimiterConfig `yaml:"limiter" json:"limiter"`
         Routes  []RouteConfig `yaml:"routes" json:"routes"`
         CORS    CORSConfig    `yaml:"cors" json:"cors"`
         Etcd    EtcdConfig    `yaml:"etcd" json:"etcd"` // 新增ETCD配置
         JWT     JWTConfig     `yaml:"jwt" json:"jwt"`   // 预留JWT配置
      }

      // 原有结构体不变，新增JWT配置结构体
      type JWTConfig struct {
         SecretKey     string        `yaml:"secret_key" json:"secret_key"`     // JWT密钥
         ExpireTime    time.Duration `yaml:"expire_time" json:"expire_time"`   // 过期时间
         IgnorePaths   []string      `yaml:"ignore_paths" json:"ignore_paths"` // 无需鉴权的路径
      }


步骤 3：改造网关启动逻辑（支持配置动态更新，internal/server/server.go）

      // 5. 启动ETCD配置监听（如果配置了ETCD）
         if len(initialCfg.Etcd.Endpoints) > 0 {
            etcdClient, err := config.NewEtcdClient(initialCfg.Etcd)
            if err != nil {
               log.Printf("⚠️  Create ETCD client failed: %v", err)
            } else {
               // 启动协程监听配置变化
               cfgChan := make(chan *config.Config, 1)
               go func() {
                  if err := etcdClient.WatchConfigChange(cfgChan); err != nil {
                     log.Printf("⚠️  Watch ETCD config failed: %v", err)
                  }
               }()

               // 处理配置更新
               go func() {
                  for newCfg := range cfgChan {
                     log.Println("✅ Config updated from ETCD, rebuilding routes...")
                     // 更新全局配置
                     globalCfg.Store(newCfg)
                     // 重建Gin引擎和路由
                     newEngine := gin.New()
                     route.SetupRoutes(newEngine, newCfg, tb)
                     // 原子替换HTTP服务的Handler（无感知更新）
                     srv.Handler = newEngine
                     log.Println("✅ Routes rebuilt successfully")
                  }
               }()
               defer etcdClient.Close()
            }
         }

步骤 4：配置 ETCD 并验证动态更新
1. 编写 ETCD 配置文件（configs/gateway.yaml 新增 ETCD 配置）

         #ETCD配置
         etcd:
         endpoints: ["127.0.0.1:2379"]
         prefix: "/api-gateway/config"
         timeout: 5s
         #JWT配置（预留）
         jwt:
         secret_key: "your-secret-key-123456"
         expire_time: 24h
         ignore_paths: ["/health", "/metrics", "/login"]
      
2. 将配置写入 ETCD

         #先把gateway.yaml转成JSON（ETCD存储JSON格式）
         #可以用在线工具转换：https://www.convertjson.com/yaml-to-json.htm
         #然后执行：
>
         etcdctl put /api-gateway/config '{"server":{"port":"8080","shutdown_timeout":"5s"},"limiter":{"rate":100,"burst":20},"routes":[{"path":"/api/user","targets":["http://127.0.0.1:8081","http://127.0.0.1:8082"],"method":"ALL","enabled":true},{"path":"/api/order","target":"http://127.0.0.1:8083","method":"POST","enabled":true}],"cors":{"allow_origins":["*"],"allow_methods":["GET","POST","PUT","DELETE"],"allow_headers":["Origin","Content-Type","Authorization"],"max_age":"12h"},"etcd":{"endpoints":["127.0.0.1:2379"],"prefix":"/api-gateway/config","timeout":"5s"},"jwt":{"secret_key":"your-secret-key-123456","expire_time":"24h","ignore_paths":["/health","/metrics","/login"]}}'
如果是docker： docker exec etcd etcdctl put /api-gateway/config ...

3. 改造入口文件（cmd/gateway/main.go）

         func main() {
            // 1. 先加载本地YAML配置（获取ETCD地址）
            localCfg, err := config.LoadConfig("configs/gateway.yaml")
            if err != nil {
               log.Fatalf("❌ Load local config failed: %v", err)
            }

            // 2. 从ETCD加载配置（优先级高于本地）
            var finalCfg *config.Config
            if len(localCfg.Etcd.Endpoints) > 0 {
               etcdClient, err := config.NewEtcdClient(localCfg.Etcd)
               if err != nil {
                  log.Printf("⚠️  Load from ETCD failed, use local config: %v", err)
                  finalCfg = localCfg
               } else {
                  finalCfg, err = etcdClient.LoadConfigFromEtcd()
                  if err != nil {
                     log.Printf("⚠️  Load from ETCD failed, use local config: %v", err)
                     finalCfg = localCfg
                  }
                  defer etcdClient.Close()
               }
            } else {
               finalCfg = localCfg
            }

            // 3. 启动网关
            server.Run(finalCfg)
         }
   

4. 验证动态更新

- 启动网关：go run cmd/gateway/main.go；
- 修改 ETCD 配置（比如把 limiter.rate 改成 200）：


      etcdctl put /api-gateway/config '{"server":{"port":"8080","shutdown_timeout":"5s"},"limiter":{"rate":200,"burst":20},"routes":[{"path":"/api/user","targets":["http://127.0.0.1:8081","http://127.0.0.1:8082"],"method":"ALL","enabled":true},{"path":"/api/order","target":"http://127.0.0.1:8083","method":"POST","enabled":true}],"cors":{"allow_origins":["*"],"allow_methods":["GET","POST","PUT","DELETE"],"allow_headers":["Origin","Content-Type","Authorization"],"max_age":"12h"},"etcd":{"endpoints":["127.0.0.1:2379"],"prefix":"/api-gateway/config","timeout":"5s"},"jwt":{"secret_key":"your-secret-key-123456","expire_time":"24h","ignore_paths":["/health","/metrics","/login"]}}'

- 网关日志会输出：✅ Config updated from ETCD, rebuilding routes...，说明配置已动态更新，无需重启网关。

### 模块 2：JWT 鉴权
**核心思路**

- 新增 login 接口，用户登录成功后生成 JWT 令牌；
- 实现 JWT 鉴权中间件，对非忽略路径的请求验证令牌有效性；
- 令牌验证通过后，解析用户信息并放入 Gin 上下文，供后续逻辑使用。

**步骤 1：封装 JWT 工具包（pkg/jwt/jwt.go）**

      package jwt

      import (
         "time"

         "github.com/pkg/errors"

         "github.com/gkyang/api-gateway/internal/config"
         "github.com/golang-jwt/jwt/v5"
      )

      // CustomClaims 自定义JWT claims结构体,jwt claims是jwt token中包含的信息，用于验证token的合法性或获取用户信息
      type CustomClaims struct {
         Username             string `json:"username"`
         UserID               string `json:"user_id"`
         jwt.RegisteredClaims        // 包含标准的JWT claims
      }

      // jwtManager JWT管理器
      type jwtManager struct {
         secretKey  []byte        // 密钥，用于签名和验证JWT token
         expireTime time.Duration // 过期时间，默认24小时
      }

      // NewJWTManager 创建JWT管理器
      func NewJWTManager(cfg *config.JWTConfig) *jwtManager {
         return &jwtManager{
            secretKey:  []byte(cfg.SecretKey),
            expireTime: cfg.ExpireTime,
         }
      }

      // GenerateToken 生成JWT token
      func (m *jwtManager) GenerateToken(userID, username string) (string, error) {
         //构建自定义声明
         claims := CustomClaims{
            UserID:   userID,
            Username: username,
            RegisteredClaims: jwt.RegisteredClaims{
               ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.expireTime)), // 过期时间
               IssuedAt:  jwt.NewNumericDate(time.Now()),                   // 签发时间
               Issuer:    "api-gateway",                                    // 签发者
            },
         }

         // 构建JWT token
         token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

         // 签名JWT token
         tokenString, err := token.SignedString(m.secretKey)
         if err != nil {
            return "", errors.New("failed to sign token")
         }

         return tokenString, nil
      }

      // ParseToken 解析并验证JWT token
      func (m *jwtManager) ParseToken(tokenString string) (*CustomClaims, error) {
         // 解析JWT token
         var claims CustomClaims
         token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
               return nil, errors.Errorf("unexpected signing method: %v", token.Header["alg"])
            }
            return m.secretKey, nil
         })
         if err != nil {
            return nil, errors.Wrap(err, "failed to parse token")
         }
         // 验证令牌有效性
         if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
            return claims, nil
         }
         return nil, errors.New("invalid JWT token")
      }

**步骤 2：实现 JWT 鉴权中间件（internal/middleware/jwt_auth.go）**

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

**步骤 3：新增登录接口（internal/route/route.go）**

      package route

      import (
         "net/http"
         "time"

         "github.com/gin-gonic/gin"
         "github.com/prometheus/client_golang/prometheus/promhttp"
         // 替换为你的模块名
         "github.com/your-name/api-gateway/internal/config"
         "github.com/your-name/api-gateway/internal/middleware"
         "github.com/your-name/api-gateway/internal/proxy"
         "github.com/your-name/api-gateway/pkg/limiter"
         "github.com/your-name/api-gateway/pkg/loadbalance"
         "github.com/your-name/api-gateway/pkg/jwt"
      )

      // 全局轮询器
      var rr = loadbalance.NewRoundRobin()

      // SetupRoutes 初始化所有路由
      func SetupRoutes(engine *gin.Engine, cfg *config.Config, limiter *limiter.TokenBucket) {
         // 1. 注册全局中间件
         engine.Use(middleware.Logger())          // 日志
         engine.Use(middleware.RateLimit(limiter)) // 限流
         engine.Use(middleware.CORS(&cfg.CORS))    // 跨域
         engine.Use(middleware.JWTAuth())          // JWT鉴权（新增）

         // 2. 健康检查接口
         engine.GET("/health", func(c *gin.Context) {
            c.JSON(http.StatusOK, gin.H{
               "status":  "up",
               "version": "v1.0.0",
               "time":    time.Now().Format(time.RFC3339),
            })
         })

         // 3. 监控指标接口
         engine.GET("/metrics", gin.WrapH(promhttp.Handler()))

         // 4. 登录接口（新增）
         engine.POST("/login", loginHandler(cfg))

         // 5. 注册业务路由
         registerBusinessRoutes(engine, cfg.Routes)
      }

      // loginHandler 登录接口处理器
      func loginHandler(cfg *config.Config) gin.HandlerFunc {
         return func(c *gin.Context) {
            // 1. 解析登录参数
            var loginReq struct {
               Username string `json:"username" binding:"required"`
               Password string `json:"password" binding:"required"`
            }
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
            jwtManager := jwt.NewJWTManager(&cfg.JWT)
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

      // 原有registerBusinessRoutes函数不变
      func registerBusinessRoutes(engine *gin.Engine, routes []config.RouteConfig) {
         // ... 原有代码 ...
      } 

**步骤 4：验证 JWT 鉴权**

1. 获取 JWT 令牌

用 Postman 发起 POST 请求：http://127.0.0.1:8080/login，请求体：

      {
         "username": "admin",
         "password": "123456"
      }
响应会返回 JWT 令牌：

      {
         "code": 200,
         "msg": "login success",
         "data": {
            "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
            "expire_at": 1742500000,
            "user_id": "10001",
            "username": "admin"
         }
      }

2. 验证鉴权中间件

- 无令牌请求受保护接口：访问 http://127.0.0.1:8080/api/user/info，返回 401 错误；
- 带令牌请求：在 Header 中添加 Authorization: Bearer {token}，再次请求，成功返回后端数据；
- 访问忽略路径：访问 http://127.0.0.1:8080/health，无需令牌即可访问。
3. 验证令牌过期 / 无效
- 修改 JWT 配置的 expire_time 为 10s，生成令牌后等待 10 秒再请求，返回 401 错误；
- 篡改令牌后请求，返回 401 错误。

### 核心总结
1. 配置动态更新（ETCD）
- 核心：通过 ETCD 客户端监听配置节点变化，动态替换 Gin 引擎的 Handler，实现无重启更新配置；
- 关键：用 atomic.Value 存储全局配置，保证并发安全；
- 优先级：ETCD 配置 > 本地 YAML 配置，便于生产环境统一管理。
2. JWT 鉴权
- 核心：自定义 JWT 声明包含用户信息，鉴权中间件验证令牌有效性，忽略路径无需鉴权；
- 关键：令牌放在 Authorization Header 中，格式为 Bearer {token}；
- 扩展：可对接用户服务验证密码，或添加刷新令牌逻辑。


## 接口灰度发布 + 结构化日志接入 ELK

### 一、实现 接口灰度发布（基于请求头 / 用户标签 / 权重）

**核心思路**

- 支持按 用户 ID / 请求头 / 权重 灰度
- 路由配置增加 gray 节点：percentage / users / header
- 网关中间件判断是否命中灰度，转发到不同后端

步骤 1：给路由配置增加灰度结构体

internal/config/config.go 中添加：

      // 灰度配置
      type GrayConfig struct {
         Enabled    bool     `yaml:"enabled" json:"enabled"`         // 是否开启灰度
         Percentage int      `yaml:"percentage" json:"percentage"`   // 流量百分比 0-100
         Users      []string `yaml:"users" json:"users"`             // 指定用户ID
         HeaderKey  string   `yaml:"header_key" json:"header_key"`   // 请求头key
         HeaderVal  string   `yaml:"header_val" json:"header_val"`   // 请求头value
         Backend    string   `yaml:"backend" json:"backend"`         // 灰度环境地址
      }

      // 路由结构体增加 Gray 字段
      type RouteConfig struct {
         Path     string     `yaml:"path" json:"path"`
         Target   string     `yaml:"target" json:"target"`
         Targets  []string   `yaml:"targets" json:"targets"`
         Method   string     `yaml:"method" json:"method"`
         Enabled  bool       `yaml:"enabled" json:"enabled"`
         Gray     *GrayConfig `yaml:"gray" json:"gray"` // 新增灰度
      }

步骤 2：新增灰度中间件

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


步骤 3：修改代理，支持灰度后端覆盖

internal/proxy/proxy.go

      func ReverseProxyWithLB(route config.RouteConfig) gin.HandlerFunc {
         return func(c *gin.Context) {
            // 优先使用灰度地址
            var target string
            if grayBackend, ok := c.Get("gray_backend"); ok {
               target = grayBackend.(string)
            } else {
               if len(route.Targets) > 0 {
                  target = rr.Select(route.Targets)
               } else {
                  target = route.Target
               }
            }

            // ... 原有代理逻辑不变 ...
         }
      }

步骤 4：注册中间件 & 传递路由

      engine.Use(middleware.GrayRelease()) // 加在JWT之后

在注册路由时把 route 存入上下文：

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


步骤 5：ETCD / YAML 配置示例（可直接用）

      {
         "path": "/api/user",
         "targets": ["http://127.0.0.1:8081"],
         "method": "ALL",
         "enabled": true,
         "gray": {
            "enabled": true,
            "percentage": 30,
            "users": ["1001","1002"],
            "header_key": "version",
            "header_val": "gray",
            "backend": "http://127.0.0.1:8082"
         }
      }

### 二、实现 结构化日志 + 接入 ELK

**核心思路：**
1. 所有请求都通过中间件进行日志记录
2. 中间件将日志输出 JSON 格式
3. 包含：traceId、path、method、cost、status、ip、uid
4. 直接对接 Filebeat + Elasticsearch + Kibana

步骤 1：新增结构化日志中间件

internal/middleware/logger.go


      // 结构化日志体
      type LogEntry struct {
         Time     string      `json:"time"`
         TraceId  string      `json:"trace_id"`
         Level    string      `json:"level"`
         Method   string      `json:"method"`
         Path     string      `json:"path"`
         Status   int         `json:"status"`
         ClientIP string      `json:"client_ip"`
         UserID   interface{} `json:"user_id,omitempty"`
         CostMs   int64       `json:"cost_ms"`
         Message  string      `json:"msg"`
      }

      // 日志文件句柄
      var logFile *os.File

      func init() {
         fmt.Println("=== middleware 包 init 函数开始执行 ===")

         // 创建日志目录
         os.MkdirAll("logs", 0755)

         // 打开日志文件
         var err error
         logFile, err = os.OpenFile("logs/api-gateway.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
         if err != nil {
            panic(err)
         }

         fmt.Println("=== middleware 包 init 函数执行完成 ===")
      }

      func Logger() gin.HandlerFunc {
         return func(c *gin.Context) {
            //记录请求开始时间
            start := time.Now()
            traceID := uuid.NewString()
            c.Set("trace_id", traceID)

            //执行后续中间件/业务逻辑
            c.Next()

            //输出结构化日志
            // 输出结构化日志
            cost := time.Since(start).Milliseconds()
            uid, _ := c.Get("user_id")
            entry := LogEntry{
               Time:     time.Now().Format("2006-01-02 15:04:05"),
               TraceId:  traceID,
               Level:    "info",
               Method:   c.Request.Method,
               Path:     c.Request.URL.Path,
               Status:   c.Writer.Status(),
               ClientIP: c.ClientIP(),
               UserID:   uid,
               CostMs:   cost,
               Message:  "request success",
            }

            // 输出 JSON（可直接被 filebeat 采集）
            data, _ := json.Marshal(entry)
            println(string(data))
            logFile.WriteString(string(data) + "\n")

         }
      }

步骤 2：注册日志中间件

internal/route/route.go

      engine.Use(middleware.Logger()) // 第一个中间件

步骤 3：日志效果（JSON 格式）

      {
      "time":"2026-03-24 10:10:00",
      "trace_id":"a1b2c3d4-5678-90ef",
      "level":"info",
      "method":"GET",
      "path":"/api/user/info",
      "status":200,
      "client_ip":"127.0.0.1",
      "user_id":"1001",
      "cost_ms":12,
      "msg":"request success"
      }

步骤 4：接入 ELK（最简配置）

1. 创建 Docker Compose 文件，安装 Filebeat + Elasticsearch + Kibana

2. 配置 Filebeat 采集 JSON 日志

         #elk/logstash/config/logstash.yml
         http.host: "0.0.0.0"
         path.config: /usr/share/logstash/pipeline

         # elk/logstash/pipeline/api-gateway.conf
         input {
         # 从文件读取日志
         file {
            path => "/var/log/api-gateway/*.log"
            start_position => "beginning"
            sincedb_path => "/dev/null"
            codec => "json"
         }
         
         # 或者从 TCP 端口接收日志
         tcp {
            port => 5000
            codec => json
         }
         }

         filter {
         # 解析时间戳
         date {
            match => [ "time", "yyyy-MM-dd HH:mm:ss" ]
            target => "@timestamp"
         }
         
         # 添加网关标识
         mutate {
            add_field => { 
               "service" => "api-gateway"
               "environment" => "production"
            }
         }
         }

         output {
         # 输出到 Elasticsearch
         elasticsearch {
            hosts => ["elasticsearch:9200"]
            index => "api-gateway-%{+YYYY.MM.dd}"
         }
         
         # 调试输出（可选）
         stdout {
            codec => rubydebug
         }
         }


3. 修改日志输出到文件，在 logger.go 中添加

         // 写入日志文件（ELK 采集）
            logToFile(string(data))

4. 启动 ELK 服务

         # 启动 ELK 服务
         docker-compose -f docker-compose-elk.yml up -d

         # 检查服务状态
         docker-compose -f docker-compose-elk.yml ps

         # 查看日志
         docker-compose -f docker-compose-elk.yml logs -f

5. 检查 Elasticsearch

         # 检查 Elasticsearch
         curl http://localhost:9200

         # 检查 Kibana（浏览器访问）
         # http://localhost:5601

7. 配置 Kibana

            访问 http://localhost:5601
            进入 "Stack Management" → "Index Patterns"
            创建索引模式：api-gateway-*
            时间字段选择：@timestamp
            进入 "Discover" 查看日志

启动命令

         # 一键启动 ELK
         mkdir -p elk/{logstash/{config,pipeline},filebeat} logs
         docker-compose -f docker-compose-elk.yml up -d

         # 启动网关（日志会自动输出到文件）
         go run cmd/gateway/main.go

         # 生成测试流量
         curl http://localhost:8089/health
         curl http://localhost:8089/api/user/info