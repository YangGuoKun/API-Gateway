
![Go Version](https://img.shields.io/badge/Go-1.25%2B-blue)
![Docker](https://img.shields.io/badge/Docker-Enabled-green)
![ETCD](https://img.shields.io/badge/ETCD-3.5%2B-orange)
![License](https://img.shields.io/badge/License-MIT-yellow)

# Go 高性能云原生 API Gateway


一款基于 Go + Gin 开发的轻量级 API 网关，集成动态配置、统一认证、流量治理、可观测性等核心能力，为微服务架构提供统一入口，替代 Nginx/Zuul/Kong，具备高并发、低延迟、热更新等特点，适配云原生部署场景。

⚠️注意：本项目为生产级网关个人学习项目，不建议在开发环境使用，仅用于学习与研究。

## 📋 项目亮点

- **动态配置中心**：基于 ETCD 实现配置热更新，无需重启网关，支持路由、限流、灰度等配置实时生效

- **统一认证授权**：JWT 全链路鉴权，支持白名单放行，保障接口安全

- **全方位流量治理**：集成负载均衡、熔断降级、令牌桶限流、灰度发布，保障服务高可用

- **高性能反向代理**：基于 Gin 框架开发，路由动态加载，支持高并发场景（QPS 10k+）

- **完善可观测性**：结构化 JSON 日志 + TraceId 链路追踪，无缝接入 ELK 实现日志可视化与检索

- **容器化部署**：提供 Docker 一键部署脚本，ELK 环境docker-compose 一键启动，降低部署成本

- **高扩展性**：模块化设计，支持自定义中间件、自定义负载均衡算法、自定义配置源扩展

## 🎯 适用场景

- 微服务架构统一入口，实现路由转发、权限控制、流量管控

- 前后端分离项目，统一接口认证、跨域处理

- 需要灰度发布、流量限流、熔断降级的高可用场景

- 需要统一日志收集、链路追踪的可观测性需求

- 高并发 API 场景，需要低延迟、高吞吐量的网关层支撑

## 🛠 技术栈

|技术|用途|
|---|---|
|Go|核心开发语言，高性能、高并发特性适配网关场景|
|Gin|Web 框架，提供高性能路由与中间件支持|
|ETCD|配置中心，实现配置动态更新与监听|
|JWT|统一认证授权，生成与验证用户令牌|
|Hystrix|熔断降级，防止服务雪崩|
|ELK + Filebeat|日志收集、存储、可视化与检索|
|Docker|容器化部署，简化环境搭建|
## 🔥 核心功能详情

### 1. 动态配置（ETCD）

- 网关启动时从 ETCD 加载配置，优先级高于本地 YAML 配置

- 监听 ETCD 配置节点变化，配置更新时自动重建路由，无需重启网关

- 支持配置：路由、限流、跨域、JWT、灰度发布、ETCD 自身配置

### 2. JWT 统一鉴权

- 提供 /login 接口，用户登录成功后签发 JWT 令牌

- 全局 JWT 中间件，对非白名单路径进行令牌验证

- 支持令牌过期时间配置，解析令牌后将用户信息存入 Gin 上下文，供后续业务使用

- 可配置忽略路径（如 /health、/metrics、/login），无需鉴权即可访问

### 3. 流量治理

- **负载均衡**：实现轮询算法，支持多后端节点动态转发

- **熔断降级**：基于 Hystrix 实现，每个后端节点独立熔断器，避免单个节点异常影响整体服务

- **接口限流**：令牌桶算法，支持全局限流配置，保护后端服务不被高并发压垮

- **灰度发布**：支持 3 种灰度策略（按用户ID、按请求头、按流量百分比），实现平滑迭代

### 4. 反向代理

- 支持单节点、多节点路由转发，自动适配负载均衡

- 自定义请求转发规则，保留原始请求头，设置响应头（如网关版本）

- 支持灰度后端覆盖，命中灰度规则时转发至灰度环境

### 5. 可观测性

- 结构化 JSON 日志，包含 TraceId、请求方法、路径、状态码、耗时、客户端IP、用户ID等信息

- TraceId 全链路追踪，便于定位请求异常

- 无缝接入 ELK，通过 Filebeat 采集日志，Elasticsearch 存储，Kibana 可视化检索

### 6. 其他基础功能

- 跨域处理：支持自定义允许来源、请求方法、请求头，内置兜底配置避免 panic

- 健康检查：提供 /health 接口，用于服务存活检测

- 监控指标：集成 Prometheus 指标接口（/metrics），支持监控网关运行状态

- 优雅关闭：支持信号量监听，优雅关闭服务，避免请求丢失

## ⚡ 快速开始

### 前置依赖

- Go 1.25+

- ETCD 3.5+

- Docker & Docker Compose（可选，用于 ELK 部署）

### 步骤1：克隆项目

```bash
git clone https://github.com/你的用户名/你的仓库名.git
cd 你的仓库名
```

### 步骤2：安装依赖

```bash
go mod tidy
```

### 步骤3：启动 ETCD

```bash
# 单机版 ETCD 启动（本地测试）
etcd --listen-client-urls http://0.0.0.0:2379 --advertise-client-urls http://0.0.0.0:2379
```

### 步骤4：上传配置到 ETCD

```bash
etcdctl put /api-gateway/config '{
  "server": {"port":"8089","shutdown_timeout":"5s"},
  "limiter":{"rate":200,"burst":20},
  "routes": [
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
    },
    {
      "path": "/api/order",
      "target": "http://127.0.0.1:8083",
      "method": "POST",
      "enabled": true
    }
  ],
  "cors": {
    "allow_origins": ["*"],
    "allow_methods": ["GET","POST","PUT","DELETE"],
    "allow_headers": ["Origin","Content-Type","Authorization"],
    "max_age": "12h"
  },
  "etcd": {
    "endpoints": ["127.0.0.1:2379"],
    "prefix": "/api-gateway/config",
    "timeout": "5s"
  },
  "jwt": {
    "secret_key": "your-secret-key-123456",
    "expire_time": "24h",
    "ignore_paths": ["/health", "/metrics", "/login"]
  }
}'
```

### 步骤5：启动网关

```bash
# 方式1：直接启动
go run cmd/gateway/main.go

# 方式2：一键启动（赋予权限后）
chmod +x start.sh
./start.sh
```

### 步骤6：启动 ELK（可选）

```bash
cd docker
docker-compose up -d
```

### 步骤7：验证网关

- 健康检查：`curl http://localhost:8089/health`

- 登录获取令牌：`curl -X POST http://localhost:8089/login -H "Content-Type: application/json" -d '{"username":"admin","password":"123456"}'`

- 访问受保护接口：`curl http://localhost:8089/api/user/info -H "Authorization: Bearer 你的令牌"`

## 📂 项目结构

```bash
api-gateway/
├── cmd/                      # 启动入口
│   └── gateway/
│       └── main.go           # 项目入口，加载配置并启动服务
├── configs/                  # 本地配置文件
│   └── gateway.yaml          # 本地默认配置（优先级低于ETCD）
├── internal/                 # 核心业务逻辑（不对外暴露）
│   ├── config/               # 配置相关
│   │   ├── config.go         # 配置结构体、自定义Duration解析
│   │   └── etcd_client.go    # ETCD客户端封装、配置加载与监听
│   ├── middleware/           # 中间件
│   │   ├── cors.go           # 跨域中间件（兜底配置避免panic）
│   │   ├── jwt_auth.go       # JWT鉴权中间件
│   │   ├── gray.go           # 灰度发布中间件
│   │   └── logger.go         # 结构化日志中间件
│   ├── route/                # 路由相关
│   │   └── route.go          # 路由注册、路由初始化
│   ├── proxy/                # 反向代理相关
│   │   └── proxy.go          # 反向代理、负载均衡、熔断逻辑
│   └── server/               # 服务启动相关
│       └── server.go         # 服务启动、动态配置处理、优雅关闭
├── pkg/                      # 公共工具包（可对外复用）
│   ├── jwt/                  # JWT工具
│   │   └── jwt.go            # 令牌生成、解析、验证
│   ├── loadbalance/          # 负载均衡算法
│   │   └── round_robin.go    # 轮询负载均衡实现
│   └── limiter/              # 限流工具
│       └── token_bucket.go   # 令牌桶限流实现
├── docker/                   # Docker部署相关
│   ├── docker-compose.yml    # ELK一键部署配置
│   └── filebeat.yml          # Filebeat日志采集配置
├── start.sh                  # 网关一键启动脚本
├── go.mod                    # Go依赖管理
└── go.sum                    # Go依赖校验文件
```

## 🔧 配置说明

### 1. 本地配置（configs/gateway.yaml）

用于本地开发测试，优先级低于 ETCD 配置，主要用于指定 ETCD 地址等基础配置。

```yaml
server:
  port: "8089"
  shutdown_timeout: 5s
limiter:
  rate: 100
  burst: 20
routes:
  - path: "/api/user"
    targets: ["http://127.0.0.1:8081", "http://127.0.0.1:8082"]
    method: "ALL"
    enabled: true
cors:
  allow_origins: ["*"]
  allow_methods: ["GET", "POST", "PUT", "DELETE"]
  allow_headers: ["Origin", "Content-Type", "Authorization"]
  max_age: 12h
etcd:
  endpoints: ["127.0.0.1:2379"]
  prefix: "/api-gateway/config"
  timeout: 5s
jwt:
  secret_key: "your-secret-key-123456"
  expire_time: 24h
  ignore_paths: ["/health", "/metrics", "/login"]
```

### 2. ETCD 配置

JSON 格式，支持动态更新，配置项与本地 YAML 一致，新增灰度配置节点（gray）。

## 📊 ELK 日志配置

### 1. Filebeat 配置（docker/filebeat.yml）

```yaml
filebeat.inputs:
- type: stdin

output.elasticsearch:
  hosts: ["http://elasticsearch:9200"]
  index: "api-gateway-%{+yyyy.MM.dd}"

setup.template:
  name: "api-gateway"
  pattern: "api-gateway-*"
  enabled: true
```

### 2. ELK 启动

```bash
cd docker
docker-compose up -d
```

### 3. Kibana 访问与配置

- 访问地址：`http://localhost:5601`

- 创建索引模式：`api-gateway-*`，时间字段选择 `time`

- 在「Discover」页面即可查看、检索网关日志

## 🔄 动态配置更新测试

```bash
# 修改 ETCD 中的限流速率（从200改为300）
etcdctl put /api-gateway/config '{...,"limiter":{"rate":300,"burst":20},...}'

# 查看网关日志，应输出以下内容（配置更新成功）
2026/03/24 10:10:00 ✅ Config updated from ETCD, rebuilding routes...
2026/03/24 10:10:00 ✅ Routes rebuilt successfully
```

## 🔒 开源协议

本项目采用 [MIT 开源协议](https://opensource.org/licenses/MIT)，允许自由使用、修改、分发，无需商业授权。

## 📞 联系与贡献

- 如有问题，欢迎提交 Issue 或 Pull Request

- 欢迎 Fork 本项目，参与功能扩展与优化


