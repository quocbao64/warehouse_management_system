package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wms/internal/domain"
	"github.com/wms/pkg/auth"
	"github.com/wms/pkg/cache"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

const sessionPrefix = "session:"

type authService struct {
	repo       domain.UserRepository
	cache      *cache.RedisCache
	jwtManager *auth.JWTManager
	tokenTTL   time.Duration
	logger     *zap.Logger
}

func NewAuthService(repo domain.UserRepository, cache *cache.RedisCache, jwtManager *auth.JWTManager, tokenTTL time.Duration, logger *zap.Logger) domain.AuthService {
	return &authService{
		repo:       repo,
		cache:      cache,
		jwtManager: jwtManager,
		tokenTTL:   tokenTTL,
		logger:     logger,
	}
}

func (s *authService) Login(ctx context.Context, req domain.LoginRequest) (*domain.AuthResult, error) {
	user, err := s.repo.GetByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.NewAppError(domain.ErrCodeUnauthorized, "invalid username or password", domain.ErrInvalidCredential)
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, domain.NewAppError(domain.ErrCodeForbidden, "user is inactive", nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.NewAppError(domain.ErrCodeUnauthorized, "invalid username or password", domain.ErrInvalidCredential)
	}

	token, jti, expiresAt, err := s.jwtManager.Generate(user.UserID, user.Role)
	if err != nil {
		return nil, domain.NewInternalError("failed to generate token", err)
	}

	// Store session in redis for logout/blacklist
	sessionKey := sessionPrefix + jti
	sessionData := map[string]interface{}{
		"user_id":  user.UserID.String(),
		"username": user.Username,
		"role":     user.Role,
	}
	if err := s.cache.Set(ctx, sessionKey, sessionData, s.tokenTTL); err != nil {
		s.logger.Warn("failed to store session", zap.Error(err))
	}

	return &domain.AuthResult{
		User:        user.ToResponse(),
		AccessToken: token,
		ExpiresAt:   expiresAt.Unix(),
	}, nil
}

func (s *authService) Logout(ctx context.Context, token string) error {
	claims, err := s.jwtManager.Verify(token)
	if err != nil {
		return domain.NewAppError(domain.ErrCodeUnauthorized, "invalid token", err)
	}

	sessionKey := sessionPrefix + claims.ID
	if err := s.cache.Delete(ctx, sessionKey); err != nil {
		s.logger.Warn("failed to delete session", zap.Error(err))
	}
	return nil
}

func (s *authService) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.UserResponse, error) {
	user, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	resp := user.ToResponse()
	return &resp, nil
}

// Helper to hash password
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hashed), nil
}
