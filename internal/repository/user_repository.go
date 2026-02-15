package repository

import (
	"context"
	"database/sql"

	"github.com/benderxyz/weatherbot/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Upsert(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (chat_id, username, city)
			  VALUES ($1, $2, $3)
			  ON CONFLICT (chat_id) DO UPDATE
			  SET username = EXCLUDED.username,
				  city = EXCLUDED.city,
				  updated_at = CURRENT_TIMESTAMP
			  RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query, user.ChatID, user.Username, user.City).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *UserRepository) GetByChatID(ctx context.Context, chatID int64) (*model.User, error) {
	user := &model.User{}
	query := `SELECT id, chat_id, username, city, created_at, updated_at FROM users WHERE chat_id = $1`
	err := r.db.QueryRowContext(ctx, query, chatID).
		Scan(&user.ID, &user.ChatID, &user.Username, &user.City, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) UpdateCity(ctx context.Context, chatID int64, city string) error {
	query := `UPDATE users SET city = $1, updated_at = CURRENT_TIMESTAMP WHERE chat_id = $2`
	_, err := r.db.ExecContext(ctx, query, city, chatID)
	return err
}
