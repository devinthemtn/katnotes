package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/devinthemtn/katnotes/internal/config"
	"github.com/muesli/termenv"
)

func TestMarkCallouts(t *testing.T) {
	setCallouts(map[string]config.Callout{
		"idea": {Color: "#06b6d4", Icon: "🧠", Title: "Idea"},
		"bare": {Icon: "x"}, // no colour: not a type
	})
	defer setCallouts(nil)
	o, c := calloutRunes(calloutIdx["idea"])
	wo, wc := calloutRunes(calloutIdx["warning"])
	cases := []struct{ in, want string }{
		{"> [!idea]\n> body", "> " + o + "🧠 Idea" + c + "\n>\n> body"},
		{"> [!IDEA] Try this", "> " + o + "🧠 Try this" + c},
		{"> [!warning]", "> " + wo + "⚠️ Warning" + wc},
		{"> [!bare]\n> x", "> [!bare]\n> x"},
		{"> [!nope]", "> [!nope]"},
		{"> a\n> [!idea]", "> a\n> [!idea]"},
		{"```\n> [!idea]\n```", "```\n> [!idea]\n```"},
	}
	for _, tc := range cases {
		if got := markCallouts(tc.in); got != tc.want {
			t.Errorf("markCallouts(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCalloutRendersInColour(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(prev)
	setCallouts(map[string]config.Callout{"idea": {Color: "#06b6d4", Icon: "🧠", Title: "Idea"}})
	defer setCallouts(nil)
	r, err := glamour.NewTermRenderer(glamour.WithStyles(glamourConfig()), glamour.WithWordWrap(60))
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Render(markCallouts("> [!idea]\n> body text"))
	if err != nil {
		t.Fatal(err)
	}
	out = applyCallouts(out)
	on, _, _ := strings.Cut(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#06b6d4")).Render("x"), "x")
	if !strings.Contains(out, on) || strings.ContainsRune(out, calloutBase) {
		t.Errorf("no callout colour in %q", out)
	}
	if strings.Contains(out, "[!idea]") {
		t.Errorf("marker left in %q", out)
	}
	t.Log("\n" + out)
}

func TestCSSHex(t *testing.T) {
	for in, want := range map[string]string{
		"#abc": "#aabbcc", "#E0AF68": "#e0af68", "#11223344": "#112233",
		"orange": "#ffa500", "rgb(255, 0, 128)": "#ff0080", "rgba(100%,0%,0%,0.5)": "#ff0000",
		"bogus": "",
	} {
		if got := cssHex(in); got != want {
			t.Errorf("cssHex(%q) = %q, want %q", in, got, want)
		}
	}
}
