package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gkyang/api-gateway/internal/config"
	"github.com/gkyang/api-gateway/internal/middleware"
	"github.com/gkyang/api-gateway/pkg/jwt"
	"github.com/stretchr/testify/assert"
)

func TestJWTAuth(t *testing.T) {
	// 设置测试配置
	cfg := &config.JWTConfig{
		SecretKey:   "test-secret-key",
		ExpireTime:  24 * time.Hour,
		IgnorePaths: []string{"/health", "/metrics"},
	}

	// 创建测试路由
	router := gin.New()
	router.Use(middleware.JWTAuth(cfg))

	// 添加测试端点
	router.GET("/protected", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		username, _ := c.Get("username")
		c.JSON(http.StatusOK, gin.H{
			"user_id":  userID,
			"username": username,
		})
	})

	// 添加忽略路径的端点
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	// 测试用例1: 没有令牌的请求
	t.Run("No token", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/protected", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试用例2: 格式错误的令牌
	t.Run("Invalid token format", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "InvalidToken")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试用例3: 有效的令牌
	t.Run("Valid token", func(t *testing.T) {
		// 生成测试令牌
		jwtManager := jwt.NewJWTManager(cfg)
		token, err := jwtManager.GenerateToken("123", "testuser")
		assert.NoError(t, err)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.Equal(t, "123", response["user_id"])
		assert.Equal(t, "testuser", response["username"])
	})

	// 测试用例4: 忽略路径
	t.Run("Ignore path", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/health", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	// 测试用例5: 过期令牌
	t.Run("Expired token", func(t *testing.T) {
		// 创建过期配置
		expiredCfg := &config.JWTConfig{
			SecretKey:   "test-secret-key",
			ExpireTime:  -1 * time.Hour, // 负值表示已过期
			IgnorePaths: []string{},
		}

		jwtManager := jwt.NewJWTManager(expiredCfg)
		token, err := jwtManager.GenerateToken("123", "testuser")
		assert.NoError(t, err)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
