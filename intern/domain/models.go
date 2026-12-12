package domain

import "time"

type User struct {
	ID          int
	Telegram_id int
	Name        string
	CreatedAt   time.Time
}

type Folder struct {
	ID     int
	UserID int
	Name   string
}
