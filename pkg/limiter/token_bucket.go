package limiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	tokens chan struct{} //存储令牌的通道，容量=burst
	rate   int           //令牌生成速率
	burst  int           //令牌桶最大容量
	stop   chan struct{} //停止令牌生成信号
	mu     sync.Mutex    //读写锁，保证并发
}

// NewTokenBucket 创建令牌桶
func NewTokenBucket(rate, burst int) *TokenBucket {
	tb := &TokenBucket{
		tokens: make(chan struct{}, burst), //创建令牌通道，容量=burst
		rate:   rate,
		burst:  burst,
		stop:   make(chan struct{}), //创建停止信号通道
	}
	// 启动协程，每秒生成rate个令牌
	go tb.start()

	return tb

}

// start 启动协程，每秒生成rate个令牌
func (tb *TokenBucket) start() {
	ticker := time.NewTicker(1 * time.Second) //创建定时器，间隔1秒
	defer ticker.Stop()                       //停止定时器
	for {
		select {
		case <-ticker.C: //每秒触发一次
			tb.addTokens()
		case <-tb.stop: //停止信号,退出协程
			return
		}
	}
}

// addTokens 生成令牌
func (tb *TokenBucket) addTokens() {
	tb.mu.Lock()         //获取锁
	defer tb.mu.Unlock() //释放锁
	// 生成rate个令牌，每秒生成rate个令牌，桶容量为burst，如果令牌通道已满，则忽略
	for i := 0; i < tb.rate; i++ {
		select {
		case tb.tokens <- struct{}{}: //生成令牌
		default: //忽略
			return
		}
	}
}

// Take 获取令牌（非阻塞），返回true表示获取成功，false表示限流
func (tb *TokenBucket) Take() bool {
	select {
	case <-tb.tokens: // 拿到令牌
		return true
	default: // 没拿到令牌，限流
		return false
	}
}

// Stop 停止令牌生成（优雅关闭）
func (tb *TokenBucket) Stop() {
	close(tb.stop)
}
