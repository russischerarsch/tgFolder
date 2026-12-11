package telegramapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"tgFolder/intern/domain"
	"time"

	"gopkg.in/telebot.v3"
	botapi "gopkg.in/telebot.v3"
)

const (
	assignBtnText     = "Определить сообщение в папку"
	askFolderNameText = "Введи название папки"
	askMessageText    = "Напиши сообщение, которое нужно сохранить в папку: "
)

type ServiceInterface interface {
	CreateUser(ctx context.Context, telegramID int, name string) error
	PutMessage(ctx context.Context, userID, chatID, messageID int, name string) error
	CreateFolder(ctx context.Context, userID int, name string) error
	GetFolders(ctx context.Context, userID int) ([]domain.Folder, error)
	GetItems(ctx context.Context, userID int, FolderName string) ([]domain.Item, error)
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
		{Text: "start", Description: "Запустить сортировщик"},
		{Text: "folders", Description: "Мои папки"},
		{Text: "create", Description: "Создать папку"},
		{Text: "assign", Description: "Поместить сообщение в папку"},
	})
	if err != nil {
		log.Printf("set commands: %v", err)
	}
	b.TelegramAPI.Handle("/start", b.startChat)
	b.TelegramAPI.Handle("/folders", b.handleFolders)
	b.TelegramAPI.Handle("/create", b.askFolderName)
	b.TelegramAPI.Handle("/assign", b.ShowFoldersForAssign)
	b.TelegramAPI.Handle(&telebot.Btn{Unique: "pick"}, b.handlePickFolder)
	b.TelegramAPI.Handle(&telebot.Btn{Unique: "open"}, b.handleOpenFolder)
	b.TelegramAPI.Handle(telebot.OnCallback, func(c telebot.Context) error {
		log.Printf("unhandled callback: %q", c.Callback().Data)
		return c.Respond()
	})
	b.TelegramAPI.Handle(telebot.OnMedia, func(c telebot.Context) error {
		_, err := b.trySaveReply(c)
		return err
	})
	b.TelegramAPI.Handle(telebot.OnText, func(c telebot.Context) error {
		text := c.Text()
		if strings.HasPrefix(text, "/") {
			return nil
		}
		if reply := c.Message().ReplyTo; reply != nil && reply.Text == askFolderNameText {
			return b.CreateFolder(c)
		}
		if ok, err := b.trySaveReply(c); ok {
			return err
		}
		switch text {
		case assignBtnText:
			return b.ShowFoldersForAssign(c)
		case "folders":
			c.Send("Вот твои папки...")
			return b.handleFolders(c)
		case "assign":
			return b.ShowFoldersForAssign(c)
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

		btn := markup.Data(f.Name, "open", f.Name)

		rows = append(rows, markup.Row(btn))
	}
	markup.Inline(rows...)

	return c.Send("Вот твои папки:", markup)
}

func (b *Bot) ShowFoldersForAssign(c telebot.Context) error {
	ctx := context.Background()

	folders, err := b.Service.GetFolders(ctx, int(c.Sender().ID))
	if err != nil {
		log.Printf("get folders, %v", err)
		return c.Send("Произошла непредвиденная поломка. Передай админу(ссылка в шапке) текст ошибки: " + err.Error())
	}
	if len(folders) == 0 {
		return c.Send("У тебя пока нет папок. Создай папку: /create")
	}

	markup := &telebot.ReplyMarkup{}
	var rows []telebot.Row
	for _, f := range folders {
		rows = append(rows, markup.Row(markup.Data(f.Name, "pick", f.Name)))
	}
	markup.Inline(rows...)

	return c.Send("Выбери папку, куда сохранить сообщение", markup)
}

func (b *Bot) handlePickFolder(c telebot.Context) error {
	_ = c.Respond()
	_ = c.Delete()

	folderName := c.Data()
	return c.Send(askMessageText+folderName, &telebot.ReplyMarkup{ForceReply: true})
}

func (b *Bot) trySaveReply(c telebot.Context) (bool, error) {
	reply := c.Message().ReplyTo
	if reply == nil || !strings.HasPrefix(reply.Text, askMessageText) {
		return false, nil
	}

	ctx := context.Background()
	folderName := strings.TrimPrefix(reply.Text, askMessageText)

	err := b.Service.PutMessage(ctx, int(c.Sender().ID), int(c.Chat().ID), c.Message().ID, folderName)
	return true, b.sendPutResult(c, err)
}

func (b *Bot) sendPutResult(c telebot.Context, err error) error {
	switch {
	case err == nil:
		return c.Send("Сообщение сохранено в папку")
	case errors.Is(err, domain.ErrNotFound):
		return c.Send("Такой папки нет. Список папок: /folders")
	case errors.Is(err, domain.ErrAlreadyExists):
		return c.Send("Это сообщение уже лежит в папке")
	default:
		log.Printf("put message, %v", err)
		return c.Send("Произошла непредвиденная поломка. Передай админу(ссылка в шапке) текст ошибки: " + err.Error())
	}
}
func (b *Bot) handleOpenFolder(c telebot.Context) error {
	log.Printf("open folder: data=%q user=%d", c.Data(), c.Sender().ID)
	_ = c.Respond() // убирает «часики» на кнопке

	folderName := c.Data()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	items, err := b.Service.GetItems(ctx, int(c.Sender().ID), folderName)
	if err != nil {
		log.Printf("get items: %v", err)
		return c.Send("Не удалось открыть папку, попробуй позже")
	}
	if len(items) == 0 {
		return c.Send(fmt.Sprintf("Папка «%s» пустая", folderName))
	}

	failed := 0
	for _, it := range items {
		msg := &telebot.StoredMessage{
			MessageID: strconv.Itoa(it.MessageID),
			ChatID:    int64(it.ChatID),
		}
		if _, err := b.TelegramAPI.Forward(c.Recipient(), msg); err != nil {
			log.Printf("forward %d/%d: %v", it.ChatID, it.MessageID, err)
			failed++
		}
		time.Sleep(50 * time.Millisecond)
	}

	if failed > 0 {
		return c.Send(fmt.Sprintf("Не удалось переслать сообщений: %d", failed))
	}
	return nil
}
