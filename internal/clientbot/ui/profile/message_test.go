package profile

import (
	"strings"
	"testing"

	"github.com/boris-guzeev/aktiv-hike-bot/internal/clientbot/user/service"
)

func TestFormatImportedProfile(t *testing.T) {
	got := Format(service.Profile{
		TelegramUser: service.TelegramUser{FullName: "Аня <А>", InitialDistanceKm: 123.45, InitialElevationGainM: 4321, InitialHikesCount: 12, InitialPoints: 57},
		Achievements: []service.Achievement{{Name: "SEASONS", Value: 3, Description: "Количество сезонов участия."}, {Name: "4000+", Description: "А & Б"}},
	})
	for _, want := range []string{"Аня &lt;А&gt;", "<b>12</b>", "123,45 км", "4321 м", "<b>57</b>", "SEASONS · 3", "<b>4000+</b>", "А &amp; Б"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
}

func TestFormatWithoutAwards(t *testing.T) {
	var p service.Profile
	if got := Format(p); !strings.Contains(got, "Актуальные хайки") || !strings.Contains(got, "0 км") {
		t.Fatal(got)
	}
	p.InitialHikesCount = 1
	if got := Format(p); strings.Contains(got, "первый маршрут") || !strings.Contains(got, "первые награды") {
		t.Fatal(got)
	}
}
