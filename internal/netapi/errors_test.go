package netapi

import (
	"strings"
	"testing"
)

func TestLocalizeMessage(t *testing.T) {
	cases := []struct {
		raw  string
		lang string
		want string
	}{
		{"NetFileEnum failed: win32 code 5", "en", "Access is denied (5)"},
		{"NetFileClose failed: win32 code 2", "en", "File not found (2)"},
		{"BuildPlan: NetFileEnum failed: win32 code 53", "en", "Network path not found (53)"},
		{"NetFileEnum failed: win32 code 9999", "en", "NetFileEnum failed: win32 code 9999"},
		{"plain error", "en", "plain error"},
	}
	for _, c := range cases {
		if got := LocalizeMessage(c.raw, c.lang); got != c.want {
			t.Errorf("LocalizeMessage(%q, %q) = %q, want %q", c.raw, c.lang, got, c.want)
		}
	}
	ru := LocalizeMessage("NetFileEnum failed: win32 code 5", "ru")
	if !strings.HasSuffix(ru, " (5)") || ru == cases[0].want {
		t.Errorf("ru localization = %q", ru)
	}
	e := &Error{Op: "NetFileClose", Code: 5}
	if !strings.Contains(e.Message("en"), "Access is denied (5)") || !strings.Contains(e.Error(), "win32 code 5") {
		t.Errorf("Error.Message = %q, Error = %q", e.Message("en"), e.Error())
	}
}
