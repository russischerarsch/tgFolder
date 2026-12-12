package repository

import (
	"context"
	"errors"
	"fmt"
	"tgFolder/intern/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	violationCode = "23505"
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
		if errors.As(err, &pgErr) && pgErr.Code == violationCode {
			return domain.ErrAlreadyExists
		}
		return fmt.Errorf("failed to send query, %w", err)
	}

	return nil
}
func (r *repository) PutMessage(ctx context.Context, userID, chatID, messageID int, name string) error {
	query := `
	INSERT INTO items (user_id, chat_id, message_id, folder_name)
	VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.Exec(ctx, query, userID, chatID, messageID, name)
	return err
}

func (r *repository) CreateFolder(ctx context.Context, userID int, name string) error {
	query := `
	INSERT INTO folders (user_id, name)
	VALUES ($1, $2)
	`
	_, err := r.db.Exec(ctx, query, userID, name)
	return err
}

func (r *repository) GetFolders(ctx context.Context, userID int) ([]domain.Folder, error) {
	query := `
	SELECT id, name FROM folders
	WHERE user_id = $1
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	var folders []domain.Folder
	for rows.Next() {
		var folder domain.Folder
		folder.UserID = userID
		rows.Scan(&folder.ID, &folder.Name)
		folders = append(folders, folder)

	}
	return folders, nil
}

func (r *repository) GetItems(ctx context.Context, userID int, FolderName string) ([]domain.Item, error) {

	query := `
	SELECT id, chat_id, message_id FROM items
	WHERE user_id = $1 AND folder_name = $2
	`
	rows, err := r.db.Query(ctx, query, userID, FolderName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	var items []domain.Item
	for rows.Next() {
		var item domain.Item

		rows.Scan(&item.ID, &item.ChatID, &item.MessageID)
		items = append(items, item)

	}
	return items, nil
}
