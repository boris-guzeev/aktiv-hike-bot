package profile

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/user/service"
)

func Format(p service.Profile) string {
	var b strings.Builder
	b.WriteString("👤 <b>Личный кабинет</b>")
	if p.FullName != "" {
		b.WriteString("\n" + html.EscapeString(p.FullName))
	}
	b.WriteString("\n\n<b>Мой путь с AktivHike</b>\n")
	distance := strings.ReplaceAll(strconv.FormatFloat(p.InitialDistanceKm, 'f', -1, 64), ".", ",")
	fmt.Fprintf(&b, "🥾 Мероприятий — <b>%d</b>\n🗺 Пройдено — <b>%s км</b>\n⛰ Набор высоты — <b>%d м</b>\n⭐ Баллы — <b>%d</b>", p.InitialHikesCount, distance, p.InitialElevationGainM, p.InitialPoints)
	b.WriteString("\n\n🏆 <b>Мои достижения</b>")
	if len(p.Achievements) == 0 {
		b.WriteString("\nЗдесь появятся ваши первые награды.")
		if len(p.CompletedEvents) == 0 && p.InitialHikesCount == 0 && p.InitialDistanceKm == 0 && p.InitialElevationGainM == 0 && p.InitialPoints == 0 {
			b.WriteString("\n\nВыберите первый маршрут в разделе «🥾 Актуальные хайки».")
		}
	}
	for _, a := range p.Achievements {
		fmt.Fprintf(&b, "\n\n🏅 <b>%s", html.EscapeString(a.Name))
		if a.Value > 0 {
			fmt.Fprintf(&b, " · %d", a.Value)
		}
		b.WriteString("</b>\n" + html.EscapeString(a.Description))
	}
	return b.String()
}

// Messages keeps each history entry intact across Telegram messages.
func Messages(p service.Profile) []string {
	const heading = "📅 <b>История мероприятий</b>"
	messages := []string{Format(p)}
	history := heading
	if len(p.CompletedEvents) == 0 {
		history += "\nЗавершённых мероприятий пока нет."
	}
	for _, event := range p.CompletedEvents {
		title := []rune(event)
		if len(title) > 500 {
			event = string(title[:500]) + "…"
		}
		line := "\n• " + html.EscapeString(event)
		if len(history)+len(line) > 4000 {
			messages = append(messages, history)
			history = heading
		}
		history += line
	}
	if len(messages) == 1 && len(messages[0])+2+len(history) <= 4000 {
		messages[0] += "\n\n" + history
		return messages
	}
	return append(messages, history)
}
