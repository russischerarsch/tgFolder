package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	dbconn "tgFolder/intern/db_conn"
	"tgFolder/intern/repository"
	"tgFolder/intern/service"
	telegramapi "tgFolder/intern/telegram_api"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	signal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	key := os.Getenv("TG_TOKEN")
	connStr := os.Getenv("DB_DSN")
	m, err := migrate.New("file:///app/migrations", connStr)
	if err != nil {
		log.Fatal(err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}
	m.Close()
	pool, err := dbconn.NewConnection(signal, connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	repo := repository.NewRepository(pool)
	serv := service.NewService(repo)
	bot, err := telegramapi.NewBot(serv, key)
	if err != nil {
		log.Fatal(err)
	}
	bot.RegisterHandlers()
	go bot.TelegramAPI.Start()
	log.Printf("bot successfully started")

	<-signal.Done()
	stop()
	log.Printf("stop signal recieved")

	bot.TelegramAPI.Stop()
}
