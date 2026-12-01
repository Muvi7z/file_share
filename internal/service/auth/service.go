package auth

import (
	"context"
	"file_share/internal/deps"
	"file_share/internal/entity"
	"file_share/internal/infrastructure/jwt"
	"time"
)

type UserRepository interface {
	GetUserByLogin(ctx context.Context, login string) (entity.User, error)
	GetUserById(ctx context.Context, id string) (entity.User, error)
}

type tokenService interface {
	GenerateToken(userId string, role entity.Role, sessionId string) (string, error)
	ValidateToken(tokenString string) (*jwt.Claims, error)
}

type sessionRepository interface {
	GetSession(ctx context.Context, id string) (entity.Session, error)
	SetSession(ctx context.Context, key string, session entity.Session, ttl time.Duration) error
	DeleteSession(ctx context.Context, token string) error
}

type QRRepository interface {
	GetByCode(ctx context.Context, key int64) (entity.QRSession, error)
	PollOrConsume(ctx context.Context, key string) (entity.QRSession, error)
	Approve(ctx context.Context, code int64, userId string) error
	Create(ctx context.Context, value entity.QRSession) error
}

type Service struct {
	userRepository    UserRepository
	tokenService      tokenService
	sessionRepository sessionRepository
	QRRepository      QRRepository
	hostFront         string
	cacheTTL          time.Duration
	logger            deps.Logger
}

func NewService(userRepository UserRepository, tokenService tokenService, sessionRepository sessionRepository, QRRepository QRRepository, cacheTTL time.Duration, logger deps.Logger, host string) *Service {
	return &Service{
		cacheTTL:          cacheTTL,
		userRepository:    userRepository,
		tokenService:      tokenService,
		sessionRepository: sessionRepository,
		QRRepository:      QRRepository,
		logger:            logger,
		hostFront:         host,
	}
}
