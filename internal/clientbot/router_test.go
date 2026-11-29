package clientbot

import (
	"testing"

	tgbot "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestIsMoroccoStart(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{name: "deep link command", text: "/start marocco", want: true},
		{name: "case insensitive payload", text: "/start MAROCCO", want: true},
		{name: "ordinary start", text: "/start", want: false},
		{name: "another source", text: "/start instagram", want: false},
		{name: "not a command", text: "start marocco", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message := &tgbot.Message{
				Text: tt.text,
				Entities: []tgbot.MessageEntity{{
					Type:   "bot_command",
					Offset: 0,
					Length: commandLength(tt.text),
				}},
			}
			if tt.name == "not a command" {
				message.Entities = nil
			}

			if got := isMoroccoStart(message); got != tt.want {
				t.Fatalf("isMoroccoStart() = %v, want %v", got, tt.want)
			}
		})
	}
}

func commandLength(text string) int {
	for i, char := range text {
		if char == ' ' {
			return i
		}
	}
	return len(text)
}
