package repository

import (
	"context"
	"auth/internal/auth/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	db *pgx.Conn

}
func NewUserRepository(db *pgx.Conn) *UserRepository {
	return &UserRepository{db: db}
}
func (r *UserRepository) CreateUser(ctx context.Context, tx pgx.Tx, user *models.User) error {
	
	query := "INSERT INTO users (id, email, password_hash, full_name, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)"
	_, err := tx.Exec(ctx, query, user.Id, user.Email, user.PasswordHash, user.FullName, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}
func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := "SELECT id, email, password_hash, full_name, created_at, updated_at FROM users WHERE email = $1"
	user := models.User{}
	err := r.db.QueryRow(ctx, query, email).Scan(&user.Id, &user.Email, &user.PasswordHash, &user.FullName, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (r *UserRepository) GetUserById(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := "SELECT id, email, password_hash, full_name, created_at, updated_at FROM users WHERE id = $1"
	user := models.User{}
	err := r.db.QueryRow(ctx, query, id).Scan(&user.Id, &user.Email, &user.PasswordHash, &user.FullName, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, password string) error {
	query := "UPDATE users SET password_hash = $2 WHERE id = $1"
	_, err := r.db.Exec(ctx, query, id, password)
	if err != nil {
		return err
	}
	return nil
}
func (r *UserRepository) Health(ctx context.Context) error {
	if err := r.db.Ping(ctx); err != nil {
		return err
	}
	return nil
}
