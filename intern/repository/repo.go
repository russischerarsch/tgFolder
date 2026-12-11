package repository

import (
	"context"
	"errors"
	"fmt"
	"tgFolder/intern/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *repository {
	return &repository{db: db}
}

func (r *repository) CreateUser(ctx context.Context, u domain.User) error {
	query := `
	INSERT INTO users(telegram_id, name, created_at)
	VALUES($1, $2, $3)
	`
	if _, err := r.db.Exec(ctx, query, u.Telegram_id, u.Name, u.CreatedAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrUserExists
		}
		return fmt.Errorf("failed to send query, %w", err)
	}

	return nil
}
func (r *repository) PutMessage(ctx context.Context, userID, chatID, messageID int, folderName string) error {

}
