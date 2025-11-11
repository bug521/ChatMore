package security

import (
	"crypto/rsa"
	"fmt"
	"os"
	"time"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Sub   int64  `json:"sub"`
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	accessPrivateKey  *rsa.PrivateKey
	accessPublicKey   *rsa.PublicKey
	refreshPrivateKey *rsa.PrivateKey
	refreshPublicKey  *rsa.PublicKey
	accessTTL         time.Duration
	refreshTTL        time.Duration
	streamTTL         time.Duration
	alg               string
}

func NewJWTManager(cfg *config.Config) (*JWTManager, error) {
	accessPrivateKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(cfg.JWT.PrivateKey))
	if err != nil {
		return nil, fmt.Errorf("解析access private key失败: %w", err)
	}

	accessPublicKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(cfg.JWT.PublicKey))
	if err != nil {
		return nil, fmt.Errorf("解析access public key失败: %w", err)
	}

	refreshPrivateKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(cfg.JWT.RefreshPrivateKey))
	if err != nil {
		return nil, fmt.Errorf("解析refresh private key失败: %w", err)
	}

	refreshPublicKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(cfg.JWT.RefreshPublicKey))
	if err != nil {
		return nil, fmt.Errorf("解析refresh public key失败: %w", err)
	}

	accessTTL, _ := time.ParseDuration(cfg.JWT.AccessTTL)
	refreshTTL, _ := time.ParseDuration(cfg.JWT.RefreshTTL)
	streamTTL, _ := time.ParseDuration(cfg.JWT.StreamTTL)

	return &JWTManager{
		accessPrivateKey:  accessPrivateKey,
		accessPublicKey:   accessPublicKey,
		refreshPrivateKey: refreshPrivateKey,
		refreshPublicKey:  refreshPublicKey,
		accessTTL:         accessTTL,
		refreshTTL:        refreshTTL,
		streamTTL:         streamTTL,
		alg:               cfg.JWT.Alg,
	}, nil
}

func (j *JWTManager) GenerateAccessToken(userID int64, email, role string) (string, error) {
	claims := Claims{
		Sub:   userID,
		Email: email,
		Role:  role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "chatmore",
			Subject:   fmt.Sprintf("%d", userID),
			Audience:  []string{"chatmore"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.accessTTL)),
			NotBefore: jwt.NewNumericDate(time.Now()),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(j.accessPrivateKey)
}

func (j *JWTManager) GenerateRefreshToken(userID int64, email, role string) (string, error) {
	claims := Claims{
		Sub:   userID,
		Email: email,
		Role:  role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "chatmore",
			Subject:   fmt.Sprintf("%d", userID),
			Audience:  []string{"chatmore"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshTTL)),
			NotBefore: jwt.NewNumericDate(time.Now()),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(j.refreshPrivateKey)
}

func (j *JWTManager) GenerateStreamToken(userID int64) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer:    "chatmore",
		Subject:   fmt.Sprintf("%d", userID),
		Audience:  []string{"chatmore-stream"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.streamTTL)),
		NotBefore: jwt.NewNumericDate(time.Now()),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(j.accessPrivateKey)
}

func (j *JWTManager) ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return j.accessPublicKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, fmt.Errorf("无效的token声明")
	}

	return claims, nil
}

func (j *JWTManager) ValidateRefreshToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return j.refreshPublicKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, fmt.Errorf("无效的token声明")
	}

	return claims, nil
}

func (j *JWTManager) ValidateStreamToken(tokenString string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
		}
		return j.accessPublicKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("无效的token")
	}

	return claims, nil
}

func (j *JWTManager) GetAccessTTL() time.Duration {
	return j.accessTTL
}

func (j *JWTManager) GetRefreshTTL() time.Duration {
	return j.refreshTTL
}
