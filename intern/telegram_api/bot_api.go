package telegramapi

import (
	"context"
	"errors"
	"strings"
	"tgFolder/intern/domain"
	"time"

	"gopkg.in/telebot.v3"
	botapi "gopkg.in/telebot.v3"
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

func (b *Bot) RegisterHandlers(bot Bot) {
	b.TelegramAPI.Handle("/start", b.startChat)

	b.TelegramAPI.Handle(telebot.OnText, func(c telebot.Context) error {
		text := c.Text()
		if strings.HasPrefix(text, "/") {
			return nil
		}
		switch text {
		case "папки":
			c.Send("Вот твои папки...")

		case "определить сообщение в папку":
			return c.Send("В какую папку хочешь поместить сообщение")
		case "переименовать":
			return c.Send("Я бот для хранения файлов по папкам")
		case "создать":
		case "удалить":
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

	menu := &botapi.ReplyMarkup{ResizeKeyboard: true}
	btList := menu.Text("папки")
	btPut := menu.Text("определить сообщение в папку")
	btSet := menu.Text("переименовать")
	btNew := menu.Text("создать")
	btRm := menu.Text("удалить")

	menu.Reply(
		menu.Row(btList),
		menu.Row(btPut),
		menu.Row(btNew, btSet, btRm),
	)
	if err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return c.Send("Ты уже зарегистрирован!", menu)
		}
		return c.Send("Произошла непредвиденная поломка. Передай админу(ссылка в шапке) текст ошибки: " + err.Error())
	}

	return c.Send("Привет! Я сортировщик твоего мусора. Выбери команду\n", menu)
}
