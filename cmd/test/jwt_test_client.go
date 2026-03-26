// cmd/gateway/jwt_test_client.go
package main

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gkyang/api-gateway/internal/config"
	"github.com/gkyang/api-gateway/pkg/jwt"
)

func main() {
	// 配置
	cfg := &config.JWTConfig{
		SecretKey:   "your-secret-key-123456",
		ExpireTime:  24 * time.Hour,
		IgnorePaths: []string{"/health", "/metrics"},
	}

	jwtManager := jwt.NewJWTManager(cfg)

	// 生成测试令牌
	token, err := jwtManager.GenerateToken("test-user-123", "testuser")
	if err != nil {
		fmt.Printf("生成令牌失败: %v\n", err)
		return
	}
	fmt.Printf("生成的JWT令牌: %s\n", token)

	// 测试健康检查端点（应该不需要令牌）
	fmt.Println("\n1. 测试健康检查端点（不需要令牌）:")
	testEndpoint("http://localhost:8089/health", "")

	// 测试受保护端点（不带令牌）
	fmt.Println("\n2. 测试受保护端点（不带令牌）:")
	testEndpoint("http://localhost:8089/api/user", "")

	// 测试受保护端点（带有效令牌）
	fmt.Println("\n3. 测试受保护端点（带有效令牌）:")
	testEndpoint("http://localhost:8089/api/user/info", token)

	// 验证令牌解析
	fmt.Println("\n4. 验证令牌解析:")
	claims, err := jwtManager.ParseToken(token)
	if err != nil {
		fmt.Printf("令牌解析失败: %v\n", err)
	} else {
		fmt.Printf("令牌解析成功: UserID=%s, Username=%s\n", claims.UserID, claims.Username)
	}
}

func testEndpoint(url, token string) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("创建请求失败: %v\n", err)
		return
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		fmt.Printf("使用令牌: %s\n", token)
	} else {
		fmt.Println("未使用令牌")
	}

	fmt.Printf("请求URL: %s\n", url)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("状态码: %d\n", resp.StatusCode)
	fmt.Printf("响应体: %s\n", string(body))

	// 状态码分析
	switch resp.StatusCode {
	case 200:
		fmt.Println("✅ 请求成功")
	case 401:
		fmt.Println("❌ 未授权 - 需要有效的JWT令牌")
	case 404:
		fmt.Println("❌ 未找到 - 路径或服务不存在")
	default:
		fmt.Printf("⚠️  状态码: %d\n", resp.StatusCode)
	}
}
