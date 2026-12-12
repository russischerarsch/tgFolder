package service

import (
	"context"
	"tgFolder/intern/domain"
	"time"
)

type RepoInterface interface {
	CreateUser(ctx context.Context, u domain.User) error
	PutMessage(ctx context.Context, userID, chatID, messageID int, name string) error
	CreateFolder(ctx context.Context, userID int, name string) error
	GetFolders(ctx context.Context, userID int) ([]domain.Folder, error)
	GetItems(ctx context.Context, userID int, FolderName string) ([]domain.Item, error)
}

type Service struct {
	repo RepoInterface
}

func NewService(repo RepoInterface) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateUser(ctx context.Context, telegramID int, name string) error {
	if telegramID == 0 || telegramID < 0 {
		return domain.ErrInvalidID
	}
	if name == "" {
		return domain.ErrNoName
	}
	if len(name) > 100 {
		return domain.ErrTooLongName
	}
	user := domain.User{
		Telegram_id: telegramID,
		Name:        name,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return err
	}
	return nil
}
func (s *Service) PutMessage(ctx context.Context, userID, chatID, messageID int, name string) error {
	err := s.repo.PutMessage(ctx, userID, chatID, messageID, name)
	return err
}

func (s *Service) CreateFolder(ctx context.Context, userID int, name string) error {
	if len(name) > 25 {
		return domain.ErrFolderNameTooLong
	}
	err := s.repo.CreateFolder(ctx, userID, name)
	return err
}

func (s *Service) GetFolders(ctx context.Context, userID int) ([]domain.Folder, error) {
	folders, err := s.repo.GetFolders(ctx, userID)
	if err != nil {
		return nil, err
	}
	return folders, nil
}

func (s *Service) GetItems(ctx context.Context, userID int, FolderName string) ([]domain.Item, error) {
	if FolderName == "" {
		return nil, domain.ErrNoName
	}
	items, err := s.repo.GetItems(ctx, userID, FolderName)
	if err != nil {
		return nil, err
	}
	return items, nil
}
