package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chatmore/chatmore/internal/config"
	"github.com/chatmore/chatmore/internal/models"
	"github.com/chatmore/chatmore/internal/repo"
	"github.com/chatmore/chatmore/internal/security"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

type Service struct {
	db         *sqlx.DB
	cfg        *config.Config
	logger     *zap.Logger
	jwtManager *security.JWTManager
}

func NewService(db *sqlx.DB, cfg *config.Config) *Service {
	jwtManager, err := security.NewJWTManager(cfg)
	if err != nil {
		panic(fmt.Sprintf("初始化JWT管理器失败: %v", err))
	}

	return &Service{
		db:         db,
		cfg:        cfg,
		logger:     zap.L(),
		jwtManager: jwtManager,
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	AccessToken  string      `json:"access_token"`
	ExpiresIn    int         `json:"expires_in"`
	RefreshToken string      `json:"refresh_token"`
	User         *UserInfo   `json:"user"`
}

type UserInfo struct {
	ID          int64     `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

func (s *Service) Login(req *LoginRequest, r *http.Request) (*LoginResponse, error) {
	var user models.User
	query := "SELECT * FROM users WHERE email = ? AND is_active = TRUE"
	if err := s.db.Get(&user, query, req.Email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("AUTH_INVALID_CREDENTIALS")
		}
		s.logger.Error("查询用户失败", zap.Error(err))
		return nil, errors.New("INTERNAL_ERROR")
	}

	// 检查账号锁定
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		return nil, errors.New("AUTH_ACCOUNT_LOCKED")
	}

	// 验证密码
	if err := security.VerifyPassword(req.Password, user.PasswordHash); err != nil {
		s.incrementFailedAttempts(user.ID)
		return nil, errors.New("AUTH_INVALID_CREDENTIALS")
	}

	// 重置失败次数
	s.resetFailedAttempts(user.ID)

	// 更新最后登录时间
	now := time.Now()
	_, err := s.db.Exec("UPDATE users SET last_login_at = ? WHERE id = ?", now, user.ID)
	if err != nil {
		s.logger.Error("更新最后登录时间失败", zap.Error(err))
	}

	// 生成token
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		s.logger.Error("生成access token失败", zap.Error(err))
		return nil, errors.New("INTERNAL_ERROR")
	}

	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Email, user.Role)
	if err != nil {
		s.logger.Error("生成refresh token失败", zap.Error(err))
		return nil, errors.New("INTERNAL_ERROR")
	}

	// 保存refresh token
	if err := s.saveRefreshToken(user.ID, refreshToken, r); err != nil {
		s.logger.Error("保存refresh token失败", zap.Error(err))
		return nil, errors.New("INTERNAL_ERROR")
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		ExpiresIn:    int(s.jwtManager.GetAccessTTL().Seconds()),
		RefreshToken: refreshToken,
		User: &UserInfo{
			ID:          user.ID,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			Role:        user.Role,
			LastLoginAt: user.LastLoginAt,
		},
	}, nil
}

func (s *Service) Refresh(refreshToken string, r *http.Request) (*LoginResponse, error) {
	claims, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("AUTH_TOKEN_INVALID")
	}

	// 验证refresh token是否在数据库中且未被撤销
	var token models.RefreshToken
	query := "SELECT * FROM refresh_tokens WHERE expires_at > NOW() AND revoked_at IS NULL"
	if err := s.db.Get(&token, query); err != nil {
		return nil, errors.New("AUTH_TOKEN_REVOKED")
	}

	var user models.User
	query = "SELECT * FROM users WHERE id = ? AND is_active = TRUE"
	if err := s.db.Get(&user, query, claims.Sub); err != nil {
		return nil, errors.New("AUTH_USER_NOT_FOUND")
	}

	// 撤销旧的refresh token
	s.revokeRefreshToken(refreshToken)

	// 生成新的tokens
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, errors.New("INTERNAL_ERROR")
	}

	newRefreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, errors.New("INTERNAL_ERROR")
	}

	// 保存新的refresh token
	if err := s.saveRefreshToken(user.ID, newRefreshToken, r); err != nil {
		return nil, errors.New("INTERNAL_ERROR")
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		ExpiresIn:    int(s.jwtManager.GetAccessTTL().Seconds()),
		RefreshToken: newRefreshToken,
		User: &UserInfo{
			ID:          user.ID,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			Role:        user.Role,
			LastLoginAt: user.LastLoginAt,
		},
	}, nil
}

func (s *Service) Logout(refreshToken string) error {
	return s.revokeRefreshToken(refreshToken)
}

func (s *Service) GetCurrentUser(userID int64) (*UserInfo, error) {
	var user models.User
	query := "SELECT id, email, display_name, role, last_login_at FROM users WHERE id = ? AND is_active = TRUE"
	if err := s.db.Get(&user, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("AUTH_USER_NOT_FOUND")
		}
		return nil, err
	}

	return &UserInfo{
		ID:          user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		LastLoginAt: user.LastLoginAt,
	}, nil
}

func (s *Service) saveRefreshToken(userID int64, token string, r *http.Request) error {
	// 解析JWT获取过期时间
	claims, err := s.jwtManager.ValidateRefreshToken(token)
	if err != nil {
		return err
	}

	// 保存到数据库
	_, err = s.db.Exec(
		"INSERT INTO refresh_tokens (user_id, issued_at, expires_at, user_agent, ip) VALUES (?, ?, ?, ?, ?)",
		userID,
		claims.IssuedAt.Time,
		claims.ExpiresAt.Time,
		r.Header.Get("User-Agent"),
		s.getClientIP(r),
	)

	return err
}

func (s *Service) revokeRefreshToken(token string) error {
	_, err := s.db.Exec("UPDATE refresh_tokens SET revoked_at = NOW() WHERE expires_at > NOW() AND revoked_at IS NULL")
	return err
}

func (s *Service) incrementFailedAttempts(userID int64) {
	_, err := s.db.Exec(
		"UPDATE users SET failed_attempts = failed_attempts + 1, locked_until = CASE WHEN failed_attempts + 1 >= 5 THEN DATE_ADD(NOW(), INTERVAL 30 MINUTE) ELSE locked_until END WHERE id = ?",
		userID,
	)
	if err != nil {
		s.logger.Error("更新失败次数失败", zap.Error(err))
	}
}

func (s *Service) resetFailedAttempts(userID int64) {
	_, err := s.db.Exec("UPDATE users SET failed_attempts = 0, locked_until = NULL WHERE id = ?", userID)
	if err != nil {
		s.logger.Error("重置失败次数失败", zap.Error(err))
	}
}

func (s *Service) getClientIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}
	if ip == "" {
		ip = strings.Split(r.RemoteAddr, ":")[0]
	}
	return ip
}

func (s *Service) ChangePassword(userID int64, oldPassword, newPassword string) error {
	var user models.User
	query := "SELECT password_hash FROM users WHERE id = ?"
	if err := s.db.Get(&user, query, userID); err != nil {
		return errors.New("AUTH_USER_NOT_FOUND")
	}

	if err := security.VerifyPassword(oldPassword, user.PasswordHash); err != nil {
		return errors.New("AUTH_INVALID_CREDENTIALS")
	}

	newHash, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}

	_, err = s.db.Exec("UPDATE users SET password_hash = ? WHERE id = ?", newHash, userID)
	return err
}

func (s *Service) GetRefreshTTL() time.Duration {
	return s.jwtManager.GetRefreshTTL()
}
