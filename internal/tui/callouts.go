package tui

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/devinthemtn/katnotes/internal/config"
)

// "> [!type] Title" callouts in the preview, as in the GUI. The marker line
// becomes "icon Title" in the type's colour (bold); the rest stays a quote.
// Like {{ … }}, the title is wrapped in private-use runes before glamour
// renders the Markdown, and the runes are swapped for colour codes after.
// Each type has its own pair of runes, so each can have its own colour.

// builtinCallouts mirrors BUILTIN_CALLOUTS in the GUI's callouts.ts.
var builtinCallouts = map[string]struct{ icon, light, dark string }{
	"note":      {"ℹ️", "#0969da", "#4493f8"},
	"tip":       {"💡", "#1a7f37", "#3fb950"},
	"important": {"❗", "#8250df", "#ab7df8"},
	"warning":   {"⚠️", "#9a6700", "#d29922"},
	"caution":   {"⛔", "#cf222e", "#f85149"},
}

const defaultCalloutIcon = "●"

// calloutBase is the first private-use rune for callout spans: type i opens
// with calloutBase+2i and closes with calloutBase+2i+1.
const calloutBase = 0xE100

var (
	calloutCfg   map[string]config.Callout // [callouts] from config.toml
	calloutNames []string                  // usable types; index = rune pair
	calloutIdx   map[string]int
)

// setCallouts sets the configured types, from config.toml's [callouts].
func setCallouts(c map[string]config.Callout) {
	calloutCfg = c
	calloutIdx = map[string]int{}
	calloutNames = calloutNames[:0]
	for k := range builtinCallouts {
		calloutNames = append(calloutNames, k)
	}
	for k, v := range c {
		if _, ok := builtinCallouts[k]; !ok && v.Color != "" {
			calloutNames = append(calloutNames, k)
		}
	}
	sort.Strings(calloutNames)
	for i, k := range calloutNames {
		calloutIdx[k] = i
	}
}

func calloutRunes(i int) (string, string) {
	return string(rune(calloutBase + 2*i)), string(rune(calloutBase + 2*i + 1))
}

var calloutMarker = regexp.MustCompile(`^( {0,3}>[ \t]?)\[!([A-Za-z0-9-]+)\][ \t]*(.*)$`)

// markCallouts rewrites the marker line of each callout outside code.
func markCallouts(body string) string {
	if !strings.Contains(body, "[!") {
		return body
	}
	lines := strings.Split(body, "\n")
	fence := ""
	for i, l := range lines {
		t := strings.TrimLeft(l, " ")
		if len(l)-len(t) <= 3 && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")) {
			switch {
			case fence == "":
				fence = t[:3]
			case strings.HasPrefix(t, fence):
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		// Only the first line of a blockquote.
		if i > 0 && strings.HasPrefix(strings.TrimLeft(lines[i-1], " "), ">") {
			continue
		}
		m := calloutMarker.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		typ := strings.ToLower(m[2])
		idx, ok := calloutIdx[typ]
		if !ok {
			continue // unknown type: a plain quote, as on GitHub
		}
		style := calloutCfg[typ]
		icon := style.Icon
		if icon == "" {
			icon = builtinCallouts[typ].icon
		}
		if icon == "" {
			icon = defaultCalloutIcon
		}
		title := strings.TrimSpace(m[3])
		if title == "" {
			title = style.Title
		}
		if title == "" {
			title = strings.ToUpper(typ[:1]) + strings.ReplaceAll(typ[1:], "-", " ")
		}
		open, closer := calloutRunes(idx)
		lines[i] = m[1] + open + icon + " " + title + closer
		// Keep the body in its own paragraph under the title.
		if i+1 < len(lines) && strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(lines[i+1]), ">")) != "" {
			lines[i] += "\n" + strings.TrimRight(m[1], " \t")
		}
	}
	return strings.Join(lines, "\n")
}

// applyCallouts swaps the callout runes in rendered text for each type's
// colour.
func applyCallouts(out string) string {
	for i, k := range calloutNames {
		open, closer := calloutRunes(i)
		if !strings.Contains(out, open) {
			continue
		}
		st := lipgloss.NewStyle().Bold(true)
		if c := calloutColor(k); c != "" {
			st = st.Foreground(lipgloss.Color(c))
		}
		out = applySpans(out, open, closer, st)
	}
	return out
}

// calloutColor is type k's colour as #rrggbb, or "" if it can't be shown.
func calloutColor(k string) string {
	if c := calloutCfg[k].Color; c != "" {
		if hex := cssHex(c); hex != "" {
			return hex
		}
	}
	if b, ok := builtinCallouts[k]; ok {
		if curTheme.Dark {
			return b.dark
		}
		return b.light
	}
	return curTheme.Color("accent")
}

var rgbFunc = regexp.MustCompile(`^rgba?\(\s*([0-9.]+%?)[\s,]+([0-9.]+%?)[\s,]+([0-9.]+%?)`)

// cssHex turns a CSS colour (hex, rgb() or a common name) into #rrggbb.
func cssHex(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	if strings.HasPrefix(c, "#") {
		h := c[1:]
		switch len(h) {
		case 3, 4:
			return "#" + string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		case 6, 8:
			return "#" + h[:6]
		}
		return ""
	}
	if m := rgbFunc.FindStringSubmatch(c); m != nil {
		var v [3]int
		for i, s := range m[1:4] {
			pct := strings.HasSuffix(s, "%")
			f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
			if err != nil {
				return ""
			}
			if pct {
				f = f * 255 / 100
			}
			v[i] = max(0, min(255, int(f+0.5)))
		}
		return fmt.Sprintf("#%02x%02x%02x", v[0], v[1], v[2])
	}
	return cssNames[c]
}

// cssNames are the CSS colour names most likely to be used for callouts.
var cssNames = map[string]string{
	"black": "#000000", "white": "#ffffff", "gray": "#808080", "grey": "#808080",
	"silver": "#c0c0c0", "red": "#ff0000", "maroon": "#800000", "crimson": "#dc143c",
	"orange": "#ffa500", "darkorange": "#ff8c00", "coral": "#ff7f50", "tomato": "#ff6347",
	"gold": "#ffd700", "yellow": "#ffff00", "khaki": "#f0e68c", "olive": "#808000",
	"green": "#008000", "lime": "#00ff00", "limegreen": "#32cd32", "seagreen": "#2e8b57",
	"teal": "#008080", "cyan": "#00ffff", "aqua": "#00ffff", "turquoise": "#40e0d0",
	"blue": "#0000ff", "navy": "#000080", "royalblue": "#4169e1", "dodgerblue": "#1e90ff",
	"skyblue": "#87ceeb", "steelblue": "#4682b4", "slateblue": "#6a5acd",
	"purple": "#800080", "violet": "#ee82ee", "magenta": "#ff00ff", "fuchsia": "#ff00ff",
	"orchid": "#da70d6", "plum": "#dda0dd", "indigo": "#4b0082", "pink": "#ffc0cb",
	"hotpink": "#ff69b4", "deeppink": "#ff1493", "brown": "#a52a2a", "chocolate": "#d2691e",
	"tan": "#d2b48c", "salmon": "#fa8072", "slategray": "#708090", "slategrey": "#708090",
}
