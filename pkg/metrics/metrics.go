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

// IncRequestTotal 记录请求总数
func IncRequestTotal(path, method, status string) {
	requestTotal.WithLabelValues(path, method, status).Inc()
}

// ObserveRequestDuration 记录请求耗时
func ObserveRequestDuration(path string, duration float64) {
	requestDuration.WithLabelValues(path).Observe(duration) // 记录请求耗时
}

// IncRateLimitTotal 记录限流次数
func IncRateLimitTotal(path string) {
	rateLimitTotal.WithLabelValues(path).Inc()
}

// SetCircuitBreakerState 设置熔断器状态
func SetCircuitBreakerState(backend string, state float64) {
	circuitBreakerState.WithLabelValues(backend).Set(state)
}
