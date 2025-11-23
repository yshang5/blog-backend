package jwt

import (
	"blog-backend/configs"
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 自定义的JWT载荷
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken 生成JWT
func GenerateToken(userID uint, username string) (string, error) {
	// 1. 获取配置
	config := configs.GlobalConfig

	// 2. 计算过期时间
	expiresAt := time.Now().Add(time.Hour * time.Duration(config.JWT.ExpireHours))

	// 3. 创建Claims
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			Issuer:    config.JWT.Issuer,
		},
	}

	// 4. 创建Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 5. 签名并返回
	tokenString, err := token.SignedString([]byte(config.JWT.Secret))
	if err != nil {
		log.Print("jwt生成失败", err)
		return "", errors.New("生成token失败")
	}

	return tokenString, nil
}

// ParseToken 解析JWT
func ParseToken(tokenString string) (*Claims, error) {
	// 1. 获取密钥
	secret := configs.GlobalConfig.JWT.Secret

	// 2. 解析Token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	// 3. 验证并提取Claims
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("无效的token")
}
