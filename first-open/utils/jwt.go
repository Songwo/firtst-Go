package utils

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

var jwtKey = []byte("goSong-token-key")

type Claims struct {
	ID       uint
	UserName string
	jwt.StandardClaims
}

// GenerateToken 生成Token
func GenerateToken(id uint, username string) (string, error) {
	nowTime := time.Now()
	expireTime := nowTime.Add(30000 * time.Second)

	// 构建 Claims
	claim := Claims{
		ID:       id,
		UserName: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expireTime.Unix(),
			Issuer:    "goSong",
		},
	}

	tokenClaim := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	token, err := tokenClaim.SignedString(jwtKey)
	if err != nil {
		return "", err
	}

	return token, err
}

// ParseToken 解析Token
func ParseToken(tokenString string) (*Claims, error) {
	tokenClaim, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	if tokenClaim != nil {
		if claim, ok := tokenClaim.Claims.(*Claims); ok && tokenClaim.Valid {
			return claim, nil
		}
	}

	return nil, err
}
