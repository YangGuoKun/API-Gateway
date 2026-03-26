package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/internal/config"
	"github.com/gkyang/api-gateway/internal/route"
	"github.com/gkyang/api-gateway/pkg/limiter"
)

// 全局配置（原子指针，支持动态更新）
var globalCfg atomic.Value

// Run 启动网关服务：包含限流器初始化、路由器初始化、优雅关闭, 支持ETCD配置动态更新
func Run(cfg *config.Config) {

	// 初始化全局配置
	globalCfg.Store(cfg)

	//1,初始化令牌桶限流器
	tb := limiter.NewTokenBucket(cfg.Limiter.Rate, cfg.Limiter.Burst)
	defer tb.Stop()

	//2, 设置GIN运行模式（生产模式：禁用调试日志）
	gin.SetMode(gin.ReleaseMode)

	//3, 创建Gin引擎实例
	engine := gin.New()

	//初始化路由器
	route.SetupRoutes(engine, cfg, tb)

	// 4. 创建HTTP服务实例
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: engine,
	}

	// 5. 监听ETCD配置变化
	if len(cfg.Etcd.Endpoints) > 0 {
		etcdClient, err := config.NewClient(cfg.Etcd)
		if err != nil {
			log.Fatalf("❌ ETCD client creation failed: %v", err)
		} else {
			// 监听ETCD配置变化
			cfgchan := make(chan *config.Config, 1) // 配置变化通道，用于接收ETCD配置变化
			go func() {
				if err := etcdClient.WatchConfigChange(cfgchan); err != nil {
					log.Fatalf("❌ ETCD config watch failed: %v", err)
				}
			}()
			// 处理配置变化
			// 处理配置更新
			go func() {
				for newCfg := range cfgchan {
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

	// 6. 异步启动HTTP服务（避免阻塞优雅关闭逻辑）
	go func() {
		log.Printf("✅ Gateway server started on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ Listen failed: %v", err)
		}
	}()

	// 7. 优雅关闭逻辑：监听退出信号（Ctrl+C、kill命令）
	quit := make(chan os.Signal, 1)
	// 监听SIGINT（中断）、SIGTERM（终止）信号
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // 阻塞，直到收到退出信号
	log.Println("\n🛑 Shutting down server...")

	// 8. 创建关闭上下文（超时时间=配置的shutdown_timeout）
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout))
	defer cancel()

	// 9. 优雅关闭HTTP服务
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}
	log.Println("✅ Server exited properly")

}

// GetGlobalConfig 获取全局配置（供其他模块使用）
func GetGlobalConfig() *config.Config {
	return globalCfg.Load().(*config.Config) // 返回全局配置指针
}
