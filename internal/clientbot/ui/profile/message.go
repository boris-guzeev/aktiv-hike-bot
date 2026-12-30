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
		if p.InitialHikesCount == 0 && p.InitialDistanceKm == 0 && p.InitialElevationGainM == 0 && p.InitialPoints == 0 {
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
