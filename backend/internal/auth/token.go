// Package auth отвечает за выпуск и проверку access-токенов.
package auth

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
)

const (
	// Issuer — издатель access-токенов.
	Issuer = "officecom"
	// Audience — получатель access-токенов (API).
	Audience = "officecom-api"
)

// ErrEmptyToken возвращается, если токен не передан.
var ErrEmptyToken = errors.New("empty access token")

// Claims — полезная нагрузка access-токена.
type Claims struct {
	UserID uuid.UUID   `json:"uid"`
	Role   domain.Role `json:"role"`
	Email  string      `json:"email,omitempty"`

	jwt.RegisteredClaims
}

// Manager выпускает и проверяет JWT access-токены.
type Manager struct {
	secret    []byte
	accessTTL time.Duration
}

// NewManager создаёт менеджер токенов.
func NewManager(secret string, accessTTL time.Duration) *Manager {
	return &Manager{
		secret:    []byte(secret),
		accessTTL: accessTTL,
	}
}

// AccessTTL возвращает время жизни access-токена.
func (m *Manager) AccessTTL() time.Duration {
	if m == nil {
		return 0
	}
	return m.accessTTL
}

// IssueAccess выпускает access-токен для пользователя.
func (m *Manager) IssueAccess(user *domain.User) (string, error) {
	if m == nil || len(m.secret) == 0 {
		return "", errors.New("token manager is not configured")
	}
	if user == nil {
		return "", errors.New("user is nil")
	}
	if user.ID == uuid.Nil {
		return "", errors.New("user id is empty")
	}
	if !user.Role.Valid() {
		return "", fmt.Errorf("unsupported role %q", user.Role)
	}

	now := time.Now()
	claims := Claims{
		UserID: user.ID,
		Role:   user.Role,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   user.ID.String(),
			Audience:  jwt.ClaimStrings{Audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

// ParseAccess проверяет подпись, срок действия, issuer, audience и ролевые
// claims access-токена.
func (m *Manager) ParseAccess(tokenString string) (*Claims, error) {
	if m == nil || len(m.secret) == 0 {
		return nil, errors.New("token manager is not configured")
	}

	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return nil, ErrEmptyToken
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, fmt.Errorf("unexpected signing method %q", token.Method.Alg())
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}
	if !token.Valid {
		return nil, errors.New("access token is invalid")
	}
	if claims.UserID == uuid.Nil {
		return nil, errors.New("access token has no user id")
	}
	if !claims.Role.Valid() {
		return nil, fmt.Errorf("access token has unsupported role %q", claims.Role)
	}

	return claims, nil
}
