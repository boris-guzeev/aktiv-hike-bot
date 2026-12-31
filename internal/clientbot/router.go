package clientbot

import (
	"context"
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/ui/profile"
	userService "github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/user/service"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/config"
	tgbot "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	bookingHandler "github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/booking/handler"
	hikeHandler "github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/hike/handler"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/relay"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/ui/common"
)

type router struct {
	users        userService.Service
	bot          *tgbot.BotAPI
	cfg          config.ClientBot
	hikeHandler  *hikeHandler.Handler
	bookHandler  *bookingHandler.Handler
	relayHandler *relay.Handler
}

func NewRouter(b *tgbot.BotAPI, c config.ClientBot, hH *hikeHandler.Handler, bH *bookingHandler.Handler, users userService.Service) *router {
	return &router{
		users:        users,
		bot:          b,
		cfg:          c,
		hikeHandler:  hH,
		bookHandler:  bH,
		relayHandler: relay.New(b, c),
	}
}

func (r *router) Route(ctx context.Context, u tgbot.Update) error {
	// Replies in the admin group are routed to the client encoded in the
	// replied-to message. The Telegram message itself is the only state.
	if m := u.Message; m != nil && m.Chat.ID == r.cfg.AdminChatID {
		handled, err := r.relayHandler.HandleAdminReply(m)
		if handled || err != nil {
			return err
		}
	}

	// Private messages -> client flow
	if m := u.Message; m != nil && m.Chat.IsPrivate() {
		return r.routeMessage(ctx, m)
	}

	// Private callbacks -> client flow
	if q := u.CallbackQuery; q != nil && q.Message != nil && q.Message.Chat.IsPrivate() {
		return r.routeClientCallback(ctx, q)
	}

	// Admin chat callbacks -> admin flow
	if q := u.CallbackQuery; q != nil && q.Message != nil && q.Message.Chat.ID == r.cfg.AdminChatID {
		return r.routeAdminCallback(ctx, q)
	}

	return nil
}

func (r *router) routeMessage(ctx context.Context, m *tgbot.Message) error {
	if isMoroccoStart(m) {
		return errors.Join(r.notifyMoroccoReferral(m), r.showMainMenu(m.Chat.ID))
	}

	switch m.Text {
	case "🥾 Актуальные хайки":
		return r.hikeHandler.ListActualHikes(ctx, m)

	case common.ProfileButton:
		r.hikeHandler.ResetFSM(m.From.ID)
		return r.showProfile(ctx, m)

	case "ℹ️ Помощь":
		r.hikeHandler.ResetFSM(m.From.ID)
		return r.showHelp(m.Chat.ID)

		// case "🧾 Мои записи":
		// 	// TODO: позже
	}

	if r.hikeHandler.InProgressFSM(m.From.ID) {
		return r.hikeHandler.HandleFSM(ctx, m)
	}

	// Commands are bot controls, not messages for managers.
	if strings.HasPrefix(m.Text, "/") {
		return r.showMainMenu(m.Chat.ID)
	}

	if handled, err := r.hikeHandler.HandleRememberedActualHikeNumber(ctx, m); handled || err != nil {
		return err
	}

	handled, err := r.relayHandler.HandleClientMessage(m)
	if handled || err != nil {
		return err
	}

	return r.showMainMenu(m.Chat.ID)
}

func isMoroccoStart(m *tgbot.Message) bool {
	return m != nil && m.IsCommand() && m.Command() == "start" &&
		strings.EqualFold(strings.TrimSpace(m.CommandArguments()), "marocco")
}

func (r *router) notifyMoroccoReferral(m *tgbot.Message) error {
	if m.From == nil {
		return nil
	}

	name := strings.TrimSpace(m.From.FirstName + " " + m.From.LastName)
	if name == "" {
		name = "Пользователь"
	}

	username := ""
	if m.From.UserName != "" {
		username = " (@" + html.EscapeString(m.From.UserName) + ")"
	}

	text := fmt.Sprintf(
		"🌍 <a href=\"tg://user?id=%d\">%s</a>%s перешел с сайта Марокко",
		m.From.ID,
		html.EscapeString(name),
		username,
	)
	msg := tgbot.NewMessage(r.cfg.AdminChatID, text)
	msg.ParseMode = tgbot.ModeHTML

	_, err := r.bot.Send(msg)
	return err
}

func (r *router) showMainMenu(chatID int64) error {
	msg := tgbot.NewMessage(chatID, "Выберите раздел")
	msg.ReplyMarkup = common.MainMenu()

	_, err := r.bot.Send(msg)
	return err
}

// TODO: убрать из роутера
func (r *router) showHelp(chatID int64) error {
	text := `ℹ️ <b>Как забронировать хайк</b>

1️⃣ Откройте раздел <b>🥾 Актуальные хайки</b>  
2️⃣ Выберите понравившийся хайк  
3️⃣ Нажмите кнопку <b>🥾 Забронировать</b>  
4️⃣ Дождитесь ответа менеджера  

После бронирования:
• Менеджер получит вашу заявку  
• Свяжется с вами  
• Подтвердит участие  
`

	msg := tgbot.NewMessage(chatID, text)
	msg.ParseMode = tgbot.ModeHTML
	msg.ReplyMarkup = common.MainMenu()

	_, err := r.bot.Send(msg)
	return err
}

func (r *router) routeClientCallback(ctx context.Context, q *tgbot.CallbackQuery) error {
	switch {
	case strings.HasPrefix(q.Data, "book_hike:"):
		return r.bookHandler.BookHike(ctx, q)
	case strings.HasPrefix(q.Data, "details_hike:"):
		return r.hikeHandler.DetailsHike(ctx, q)
	case q.Data == "booking_sent":
		return r.bookHandler.BookSent(ctx, q)
	}

	return nil
}

func (r *router) routeAdminCallback(ctx context.Context, q *tgbot.CallbackQuery) error {
	switch {
	case strings.HasPrefix(q.Data, "booking_take:"):
		return r.bookHandler.TakeBooking(ctx, q)
	default:
		return nil
	}
}

func (r *router) showProfile(ctx context.Context, m *tgbot.Message) error {
	p, err := r.users.GetProfile(ctx, userService.TelegramUser{
		TgUserID: m.From.ID, TgUsername: m.From.UserName,
		FullName: strings.TrimSpace(m.From.FirstName + " " + m.From.LastName),
	})
	msg := tgbot.NewMessage(m.Chat.ID, "Не удалось загрузить личный кабинет. Попробуйте ещё раз чуть позже.")
	if err == nil {
		msg.ParseMode = tgbot.ModeHTML
		messages := profile.Messages(p)
		for _, part := range messages[:len(messages)-1] {
			msg.Text = part
			if _, err := r.bot.Send(msg); err != nil {
				return err
			}
		}
		msg.Text = messages[len(messages)-1]
	}
	msg.ReplyMarkup = common.MainMenu()
	_, sendErr := r.bot.Send(msg)
	return errors.Join(err, sendErr)
}
