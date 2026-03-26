package middleware

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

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
