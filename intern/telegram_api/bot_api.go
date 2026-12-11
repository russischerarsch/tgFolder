package telegramapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"tgFolder/intern/domain"
	"time"

	"gopkg.in/telebot.v3"
	botapi "gopkg.in/telebot.v3"
)

const (
	askFolderNameText = "Введи название папки"
)

type ServiceInterface interface {
	CreateUser(ctx context.Context, telegramID int, name string) error
	PutMessage(ctx context.Context, userID, chatID, messageID, folderID int) error
	CreateFolder(ctx context.Context, userID int, name string) error
	GetFolders(ctx context.Context, userID int) ([]domain.Folder, error)
}
type Bot struct {
	Service     ServiceInterface
	TelegramAPI *botapi.Bot
}

func NewBot(service ServiceInterface, token string) (*Bot, error) {
	b, err := telebot.NewBot(telebot.Settings{
		Token:  token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		return nil, err
	}
	return &Bot{Service: service, TelegramAPI: b}, nil
}

func (b *Bot) RegisterHandlers() {
	err := b.TelegramAPI.SetCommands([]telebot.Command{
		{Text: "start", Description: "Запустить бота"},
		{Text: "folders", Description: "Мои папки"},
		{Text: "create", Description: "Создать папку"},
		{Text: "assign", Description: "Определить сообщение в папку"},
	})
	if err != nil {
		log.Printf("set commands: %v", err)
	}
	b.TelegramAPI.Handle("/start", b.startChat)
	b.TelegramAPI.Handle("/folders", b.handleFolders)
	// b.TelegramAPI.Handle("/assign", b.PutMessage)
	b.TelegramAPI.Handle("/create", b.askFolderName)

	b.TelegramAPI.Handle(telebot.OnText, func(c telebot.Context) error {
		text := c.Text()
		if strings.HasPrefix(text, "/") {
			return nil
		}
		if reply := c.Message().ReplyTo; reply != nil && reply.Text == askFolderNameText {
			return b.CreateFolder(c)
		}
		switch text {
		case "folders":
			c.Send("Вот твои папки...")
			return b.handleFolders(c)
		case "assign":
			return c.Send("В какую папку хочешь поместить сообщение")
		case "rename":
			return c.Send("Я бот для хранения файлов по папкам")
		case "create":
			return b.askFolderName(c)
		case "delete":
		default:
			return c.Send("Очень приятно, но мне нужна команда")
		}
		return nil
	})
}

func (b *Bot) startChat(c telebot.Context) error {
	ctx := context.Background()
	err := b.Service.CreateUser(ctx, int(c.Sender().ID), c.Sender().FirstName)
	if err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return c.Send("Ты уже зарегестрирован!")
		}
		return c.Send("Произошла непредвиденная поломка. Передай админу(ссылка в шапке) текст ошибки: " + err.Error())
	}

	if err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return c.Send("Ты уже зарегистрирован!")
		}
		return c.Send("Произошла непредвиденная поломка. Передай админу(ссылка в шапке) текст ошибки: " + err.Error())
	}

	return c.Send("Привет! Я сортировщик твоего мусора. Выбери команду\n")
}

func (b *Bot) CreateFolder(c telebot.Context) error {
	ctx := context.Background()
	if err := b.Service.CreateFolder(ctx, int(c.Sender().ID), c.Message().Text); err != nil {
		log.Printf("create folder, %v", err)
		return c.Send("Произошла непредвиденная поломка. Передай админу(ссылка в шапке) текст ошибки: " + err.Error())
	}
	return c.Send("Папка была успешно создана")
}

//	func (b *Bot) PutMessage(c telebot.Context) error {
//		ctx := context.Background()
//		b.Service.PutMessage(ctx, int(c.Sender().ID), int(c.Chat().ID), c.Message().ID, c.Message().Text)
//	}
func (b *Bot) askFolderName(c telebot.Context) error {
	return c.Send(askFolderNameText, &telebot.ReplyMarkup{ForceReply: true})
}
func (b *Bot) handleFolders(c telebot.Context) error {
	ctx := context.Background()
	folders, err := b.Service.GetFolders(ctx, int(c.Sender().ID))
	if err != nil {
		log.Printf("get folders, %v", err)
		return c.Send("Произошла непредвиденная поломка. Передай админу(ссылка в шапке) текст ошибки: " + err.Error())
	}

	if len(folders) == 0 {
		return c.Send("У тебя пока нет папок")
	}

	markup := &telebot.ReplyMarkup{}
	var rows []telebot.Row
	for _, f := range folders {
		btn := markup.Data(f.Name, "folder", fmt.Sprint(f.ID))
		rows = append(rows, markup.Row(btn))
	}
	markup.Inline(rows...)

	return c.Send("Вот твои папки:", markup)
}
