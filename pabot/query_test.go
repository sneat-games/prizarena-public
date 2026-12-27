package pabot

import "testing"

func TestInlineQueryParameters(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"https://example.org/?game=one%2Btwo&game=other", "one+two"},
		{"game=one+two", "one two"},
		{"other=game", ""},
	} {
		if got, err := GetQueryValueFromUrl(tc.raw, "game"); err != nil || got != tc.want {
			t.Errorf("%q: got %q, %v", tc.raw, got, err)
		}
	}
	if _, err := GetQueryValueFromUrl("game=%XX", "game"); err == nil {
		t.Error("accepted invalid escape")
	}
}

func TestTournamentStartLinks(t *testing.T) {
	const prefix = "https://t.me/prizarena_bot?start=game"
	for _, tc := range []struct{ command, locale, suffix string }{
		{"", "", ""},
		{"list", "en-US", "__list"},
		{"new", "es-ES", "__new_es"},
	} {
		if got := prizarenaTelegramBotStartURL("game", tc.command, tc.locale); got != prefix+tc.suffix {
			t.Errorf("command %q locale %q: got %q, want %q", tc.command, tc.locale, got, prefix+tc.suffix)
		}
	}
}

func TestTournamentCallbacks(t *testing.T) {
	if got := refreshTournamentCallbackData("game:cup"); got != "refresh-tournament?id=game:cup" {
		t.Errorf("refresh callback = %q", got)
	}
	if got := getPlayStrangerCallbackData("game:cup"); got != "play-stranger?tournament=game:cup" {
		t.Errorf("play callback = %q", got)
	}
}
