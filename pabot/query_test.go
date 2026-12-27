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
