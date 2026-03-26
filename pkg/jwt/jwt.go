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
