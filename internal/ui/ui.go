// Package ui provides small ANSI styling helpers for CLI output. Styling is automatically
// disabled when stdout isn't a real terminal (e.g. piped to a file or another program) or when
// the user has set NO_COLOR, so scripting against the plain-text output always stays reliable.
package ui

import (
	"os"
	"strings"
)

// Colorizer applies ANSI styling when enabled, and passes text through unchanged otherwise.
type Colorizer struct{ enabled bool }

// New detects whether styling should be enabled for the current process.
func New() Colorizer {
	if os.Getenv("NO_COLOR") != "" {
		return Colorizer{}
	}
	fi, err := os.Stdout.Stat()
	return Colorizer{enabled: err == nil && fi.Mode()&os.ModeCharDevice != 0}
}

func (c Colorizer) wrap(code, s string) string {
	if !c.enabled || s == "" {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func (c Colorizer) Bold(s string) string      { return c.wrap("1", s) }
func (c Colorizer) Dim(s string) string       { return c.wrap("2", s) }
func (c Colorizer) Italic(s string) string    { return c.wrap("3", s) }
func (c Colorizer) Red(s string) string       { return c.wrap("31", s) }
func (c Colorizer) Green(s string) string     { return c.wrap("32", s) }
func (c Colorizer) Yellow(s string) string    { return c.wrap("33", s) }
func (c Colorizer) Blue(s string) string      { return c.wrap("34", s) }
func (c Colorizer) Magenta(s string) string   { return c.wrap("35", s) }
func (c Colorizer) Cyan(s string) string      { return c.wrap("36", s) }
func (c Colorizer) BoldCyan(s string) string  { return c.wrap("1;36", s) }
func (c Colorizer) BoldGreen(s string) string { return c.wrap("1;32", s) }

// Rule returns a dim horizontal divider of the given width.
func (c Colorizer) Rule(width int) string {
	return c.Dim(strings.Repeat("─", width))
}

var badgePalette = []string{"31", "32", "33", "34", "35", "36", "91", "92", "93", "94", "95", "96"}

// Badge colors a short label (a tactic, platform, manufacturer, etc.) with a color picked
// deterministically from its text, so the same label always renders in the same color across a
// run without needing an explicit name → color table.
func (c Colorizer) Badge(label string) string {
	sum := 0
	for _, b := range []byte(label) {
		sum += int(b)
	}
	return c.wrap(badgePalette[sum%len(badgePalette)], label)
}

// BadgeList renders a comma-separated list of badges with a dim separator.
func (c Colorizer) BadgeList(labels []string) string {
	parts := make([]string, len(labels))
	for i, l := range labels {
		parts[i] = c.Badge(l)
	}
	return strings.Join(parts, c.Dim(", "))
}
