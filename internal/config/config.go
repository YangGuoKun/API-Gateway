package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 配置结构体
type Config struct {
	Server  ServerConfig    `json:"server" yaml:"server"`
	Limiter LimiterConfig   `json:"limiter" yaml:"limiter"`
	Routes  []RoutersConfig `json:"routes" yaml:"routes"`
	CORS    CorsConfig      `json:"cors" yaml:"cors"`
	Etcd    EtcdConfig      `json:"etcd" yaml:"etcd"` // 新增ETCD配置
	JWT     JWTConfig       `json:"jwt" yaml:"jwt"`   // 预留JWT配置
}

// 原有结构体不变，新增JWT配置结构体
type JWTConfig struct {
	SecretKey   string        `json:"secret_key" yaml:"secret_key"`     // JWT密钥
	ExpireTime  time.Duration `json:"expire_time" yaml:"expire_time"`   // 过期时间
	IgnorePaths []string      `json:"ignore_paths" yaml:"ignore_paths"` // 无需鉴权的路径
}

// ServerConfig 服务配置结构体
type ServerConfig struct {
	Port            string `json:"port" yaml:"port"`
	ShutdownTimeout int    `json:"shutdown_timeout" yaml:"shutdown_timeout"`
}

// LimiterConfig 限流配置结构体
type LimiterConfig struct {
	Rate  int `json:"rate" yaml:"rate"`
	Burst int `json:"burst" yaml:"burst"`
}

// RoutersConfig 路由配置结构体
type RoutersConfig struct {
	Path    string      `json:"path" yaml:"path"`
	Target  string      `json:"target" yaml:"target"`   //兼容单节点
	Targets []string    `json:"targets" yaml:"targets"` //兼容多节点
	Method  string      `json:"method" yaml:"method"`
	Enable  bool        `json:"enabled" yaml:"enabled"`
	Gray    *GrayConfig `json:"gray" yaml:"gray"` // 灰度配置
}

// CorsConfig 跨域配置结构体
type CorsConfig struct {
	AllowOrigins []string      `json:"allow_origins" yaml:"allow_origins"`
	AllowMethods []string      `json:"allow_methods" yaml:"allow_methods"`
	AllowHeaders []string      `json:"allow_headers" yaml:"allow_headers"`
	MaxAge       time.Duration `json:"max_age" yaml:"max_age"`
}

// 灰度配置
type GrayConfig struct {
	Enabled    bool     `json:"enabled" yaml:"enabled"`       // 是否开启灰度发布
	Percentage int      `json:"percentage" yaml:"percentage"` // 流量百分比 0-100
	Users      []string `json:"users" yaml:"users"`           // 指定用户ID
	HeaderKey  string   `json:"header_key" yaml:"header_key"` // 请求头key
	HeaderVal  string   `json:"header_val" yaml:"header_val"` // 请求头value
	Backend    string   `json:"backend" yaml:"backend"`       // 灰度环境地址
}

func LoadConfig(path string) (*Config, error) {
	//读取配置文件
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	//解析配置文件,将yaml解析为结构体
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	// 设置默认值
	if config.CORS.AllowOrigins == nil {
		config.CORS.AllowOrigins = []string{"*"}
	}
	if config.CORS.AllowMethods == nil {
		config.CORS.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	}
	if config.CORS.AllowHeaders == nil {
		config.CORS.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	}
	if config.CORS.MaxAge == 0 {
		config.CORS.MaxAge = 12 * time.Hour
	}
	//返回结构体
	return &config, nil
}
