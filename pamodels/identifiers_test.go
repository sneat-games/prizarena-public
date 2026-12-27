package pamodels

import (
	"errors"
	"testing"
)

func TestTournamentIDs(t *testing.T) {
	for _, id := range []string{"", "solo", ":tour", "game:"} {
		if err := VerifyIsFullTournamentID(id); !errors.Is(err, ErrInvalidTournamentID) {
			t.Errorf("%q returned %v", id, err)
		}
	}
	if err := VerifyIsFullTournamentID("game:tour"); err != nil {
		t.Fatal(err)
	}
	var tournament Tournament
	for _, id := range []string{"game:tour", "tour"} {
		tournament.ID = id
		if got := tournament.ShortTournamentID(); got != "tour" {
			t.Errorf("%q shortened to %q", id, got)
		}
	}
	if got := NewContestantID("game:tour", "u1"); got != "game:tour:u1" {
		t.Errorf("contestant ID = %q", got)
	}
	for _, id := range []string{"", "game:tour:extra", ":tour", "game:"} {
		t.Run(id, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected invalid tournament ID to panic")
				}
			}()
			NewContestantID(id, "u1")
		})
	}
}

func TestGameLinks(t *testing.T) {
	var g Game
	entity := g.NewEntity().(*GameEntity)
	g.SetEntity(entity)
	if g.Entity() != entity || g.Kind() != GameKind {
		t.Fatal("game entity not retained")
	}
	for _, tc := range []struct{ url, bot, want string }{
		{"", "", ""},
		{"https://example.org/play", "", "https://example.org/play"},
		{"https://example.org/play", "demo_bot", "https://telegram.me/demo_bot?start=ref-prizarena_bot"},
		{"https://t.me/demo_bot?start=invite", "demo_bot", "https://t.me/demo_bot?start=invite"},
	} {
		entity.URL, entity.TelegramBot = tc.url, tc.bot
		if got := entity.GameURL(); got != tc.want {
			t.Errorf("%+v: got %q", tc, got)
		}
	}
}
