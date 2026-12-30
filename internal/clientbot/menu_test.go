package clientbot

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/hike/fsm"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/hike/handler"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/hike/service"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/ui/common"
	"github.com/boris-guzeev/aktiv-hike-bot/internal/config"
	tgbot "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type menuHikes struct {
	service.Service
	rows []service.HikeListItem
}

func (h menuHikes) ListActualHikes(context.Context, int32, int32) ([]service.HikeListItem, error) {
	return h.rows, nil
}

type menuClient struct{ messages []*http.Request }

func (c *menuClient) Do(req *http.Request) (*http.Response, error) {
	c.messages = append(c.messages, req)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":{}}`))}, nil
}

func TestMenuRefresh(t *testing.T) {
	for _, tc := range []struct {
		button, want string
		rows         []service.HikeListItem
	}{
		{"ℹ️ Помощь", "Как забронировать", nil},
		{"🥾 Актуальные хайки", "Пока нет актуальных хайков", nil},
		{"🥾 Актуальные хайки", "Казбек", []service.HikeListItem{{TitleRu: "Казбек"}}},
	} {
		t.Run(tc.want, func(t *testing.T) {
			client := &menuClient{}
			bot := &tgbot.BotAPI{Client: client}
			bot.SetAPIEndpoint("https://example.invalid/bot%s/%s")
			cfg := config.ClientBot{}
			hikes := handler.New(bot, fsm.New(), cfg, menuHikes{rows: tc.rows})
			r := NewRouter(bot, cfg, hikes, nil, nil)
			msg := &tgbot.Message{Chat: &tgbot.Chat{ID: 42, Type: "private"}, From: &tgbot.User{ID: 42}, Text: tc.button}
			if err := r.Route(context.Background(), tgbot.Update{Message: msg}); err != nil {
				t.Fatal(err)
			}
			if len(client.messages) != 1 {
				t.Fatalf("sent %d messages", len(client.messages))
			}
			req := client.messages[0]
			if got := req.FormValue("text"); !strings.Contains(got, tc.want) {
				t.Fatalf("unexpected text %q", got)
			}
			want, err := json.Marshal(common.MainMenu())
			if err != nil {
				t.Fatal(err)
			}
			if got := req.FormValue("reply_markup"); got != string(want) {
				t.Errorf("unexpected keyboard %s", got)
			}
		})
	}
}
