package prizarena_interfaces

import "testing"

func TestMonthlyTournament(t *testing.T) {
	for _, id := range []string{"game:201801", "game:abcdef", "game:20181", "game:201802:x", "201802"} {
		if IsMonthlyTournamentID(id) {
			t.Errorf("unexpected monthly ID %s", id)
		}
	}
	if !IsMonthlyTournamentID("game:201802") {
		t.Error("monthly ID rejected")
	}
}

func TestOpenTournament(t *testing.T) {
	if got := GetUrlForOpeningTournamentInGameTelegramBot("bot", "game:cup", "abc"); got != "https://t.me/bot?start=t-cup__ref-abc" {
		t.Error(got)
	}
	if got := GetUrlForOpeningTournamentInGameTelegramBot("bot", "cup", ""); got != "https://t.me/bot?start=t-cup" {
		t.Error(got)
	}
}
