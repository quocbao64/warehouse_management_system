package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/wms/internal/domain"
	"github.com/wms/pkg/database"
	"go.uber.org/zap"
)

type userRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewUserRepository(db *database.PostgresDB, logger *zap.Logger) domain.UserRepository {
	return &userRepository{
		db:     db,
		logger: logger,
	}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (user_id, username, password_hash, full_name, email, phone, role, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	if user.UserID == uuid.Nil {
		user.UserID = uuid.New()
	}

	err := r.db.Pool.QueryRow(ctx, query,
		user.UserID,
		user.Username,
		user.PasswordHash,
		user.FullName,
		user.Email,
		user.Phone,
		user.Role,
		user.IsActive,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			switch {
			case strings.Contains(err.Error(), "username"):
				return domain.ErrUsernameExists
			case strings.Contains(err.Error(), "email"):
				return domain.ErrEmailExists
			}
		}
		r.logger.Error("failed to create user", zap.Error(err))
		return fmt.Errorf("%w: %v", domain.ErrDatabaseFailure, err)
	}

	return nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	query := `
		SELECT id, user_id, username, password_hash, full_name, email, phone, role, is_active, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	user := &domain.User{}
	err := r.db.Pool.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.UserID,
		&user.Username,
		&user.PasswordHash,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		r.logger.Error("failed to get user by username", zap.Error(err))
		return nil, fmt.Errorf("%w: %v", domain.ErrDatabaseFailure, err)
	}

	return user, nil
}

func (r *userRepository) GetByUserID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, user_id, username, password_hash, full_name, email, phone, role, is_active, created_at, updated_at
		FROM users
		WHERE user_id = $1
	`

	user := &domain.User{}
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.UserID,
		&user.Username,
		&user.PasswordHash,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		r.logger.Error("failed to get user by id", zap.Error(err))
		return nil, fmt.Errorf("%w: %v", domain.ErrDatabaseFailure, err)
	}

	return user, nil
}
