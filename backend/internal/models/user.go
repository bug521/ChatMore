package models

import (
	"time"
)

type User struct {
	ID              int64     `json:"id" db:"id"`
	Email           string    `json:"email" db:"email"`
	DisplayName     string    `json:"display_name" db:"display_name"`
	PasswordHash    string    `json:"-" db:"password_hash"`
	Role            string    `json:"role" db:"role"`
	FailedAttempts  int       `json:"failed_attempts" db:"failed_attempts"`
	LockedUntil     *time.Time `json:"locked_until" db:"locked_until"`
	IsActive        bool      `json:"is_active" db:"is_active"`
	LastLoginAt     *time.Time `json:"last_login_at" db:"last_login_at"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type RefreshToken struct {
	ID         int64      `json:"id" db:"id"`
	UserID     int64      `json:"user_id" db:"user_id"`
	IssuedAt   time.Time  `json:"issued_at" db:"issued_at"`
	ExpiresAt  time.Time  `json:"expires_at" db:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at" db:"revoked_at"`
	UserAgent  string     `json:"user_agent" db:"user_agent"`
	IP         string     `json:"ip" db:"ip"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}
