// SPDX-FileCopyrightText: 2026 Jeff Mattson
// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

func sameColor(t *testing.T, what string, got, want any) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// setHome points os.UserHomeDir at dir (HOME; USERPROFILE on Windows).
func setHome(t *testing.T, dir string) {
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
}

func TestParsePalette(t *testing.T) {
	p := parsePalette([]byte(`# a comment
mode = "dark"
accent = "#7aa2f7"   # trailing comment
'muted' = '#414868'
color9 = 196
[section]
broken = "#123456
`))
	for k, want := range map[string]string{"mode": "dark", "accent": "#7aa2f7", "muted": "#414868", "color9": "196"} {
		if p[k] != want {
			t.Errorf("%s = %q, want %q", k, p[k], want)
		}
	}
	if _, ok := p["broken"]; ok {
		t.Error("unterminated string was kept")
	}
}

func TestThemeFromPalette(t *testing.T) {
	// Omarchy's semantic names.
	th := themeFromPalette("x", palette{
		"accent": "#7aa2f7", "muted": "#414868", "red": "#f7768e", "green": "#9ece6a",
		"yellow": "#e0af68", "purple": "#ad8ee6", "bright_red": "#ff7a93",
	})
	sameColor(t, "accent", th.Accent, lipgloss.Color("#7aa2f7"))
	sameColor(t, "dim", th.Dim, lipgloss.Color("#414868"))
	sameColor(t, "err", th.Err, lipgloss.Color("#f7768e"))
	sameColor(t, "ok", th.OK, lipgloss.Color("#9ece6a"))
	sameColor(t, "magenta (purple)", th.Names[4], lipgloss.Color("#ad8ee6"))
	sameColor(t, "bright red", th.Names[6], lipgloss.Color("#ff7a93"))
	sameColor(t, "bright green (derived)", th.Names[7], lipgloss.Color(lighten("#9ece6a")))
	sameColor(t, "cyan (missing)", th.Names[5], defaultTheme.Names[5])

	// Legacy colorN names; accent falls back to blue.
	th = themeFromPalette("x", palette{"color1": "#aa0000", "color4": "#0000aa", "color8": "#555555"})
	sameColor(t, "accent", th.Accent, lipgloss.Color("#0000aa"))
	sameColor(t, "err", th.Err, lipgloss.Color("#aa0000"))
	sameColor(t, "dim", th.Dim, lipgloss.Color("#555555"))

	// Role overrides, terminal colour numbers, junk ignored.
	th = themeFromPalette("x", palette{"red": "#aa0000", "error": "9", "accent": "rgb(1,2,3)"})
	sameColor(t, "err", th.Err, lipgloss.Color("9"))
	sameColor(t, "names red", th.Names[0], lipgloss.Color("#aa0000"))
	sameColor(t, "accent (invalid)", th.Accent, defaultTheme.Accent)

	if got := lighten("#000000"); got != "#333333" {
		t.Errorf("lighten = %s", got)
	}
	if got := lighten("4"); got != "" {
		t.Errorf("lighten(ansi) = %q", got)
	}
}

func TestThemeSource(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)

	// Without Omarchy: auto is the default theme, omarchy is an error.
	th, err := (&themeSource{}).load()
	if err != nil || th.Name != "default" {
		t.Fatalf("auto without omarchy: %v %v", th.Name, err)
	}
	if _, err := (&themeSource{spec: "omarchy"}).load(); err == nil {
		t.Error("omarchy without omarchy: no error")
	}
	if th, _ := (&themeSource{spec: "Terminal"}).load(); th.Name != "terminal" {
		t.Errorf("terminal: %s", th.Name)
	}

	state := filepath.Join(home, ".local", "state", "omarchy", "current")
	dir := filepath.Join(state, "theme")
	write := func(dir, name, body string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(dir, "colors.toml", `accent = "#111111"`)
	write(state, "theme.name", "tokyo-night\n")

	src := &themeSource{}
	th, err = src.load()
	if err != nil || th.Name != "omarchy (tokyo-night)" {
		t.Fatalf("auto with omarchy: %q %v", th.Name, err)
	}
	sameColor(t, "accent", th.Accent, lipgloss.Color("#111111"))
	if src.changed() {
		t.Error("changed right after load")
	}

	// A theme switch: the directory is removed, then the new one moved in.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if src.changed() {
		t.Error("changed mid-switch")
	}
	next := filepath.Join(state, "next-theme")
	write(next, "colors.toml", `accent = "#222222"`)
	write(next, overlayFile, `accent = "#333333"`)
	if err := os.Rename(next, dir); err != nil {
		t.Fatal(err)
	}
	if !src.changed() {
		t.Fatal("switch not noticed")
	}
	th, _ = src.load()
	sameColor(t, "accent (overlay)", th.Accent, lipgloss.Color("#333333"))

	// A custom file, edited in place.
	custom := filepath.Join(home, "mine.toml")
	write(home, "mine.toml", `accent = "5"`)
	src = &themeSource{spec: "~/mine.toml"}
	if th, err = src.load(); err != nil {
		t.Fatal(err)
	}
	sameColor(t, "custom accent", th.Accent, lipgloss.Color("5"))
	write(home, "mine.toml", `accent = "#abcdef"`)
	_ = os.Chtimes(custom, time.Now().Add(time.Minute), time.Now().Add(time.Minute))
	if !src.changed() {
		t.Error("edit not noticed")
	}
	if _, err := (&themeSource{spec: filepath.Join(home, "nope.toml")}).load(); err == nil {
		t.Error("missing file: no error")
	}
}

func TestThemeCommand(t *testing.T) {
	setHome(t, t.TempDir())
	m := testModel()
	if m.theme.Name != "default" {
		t.Fatalf("start: %s", m.theme.Name)
	}
	m.runCommand("theme terminal")
	if m.theme.Name != "terminal" || colAccent != terminalTheme.Accent || m.flash != "theme: terminal" {
		t.Errorf("after :theme terminal: %s %v %q", m.theme.Name, colAccent, m.flash)
	}
	m.runCommand("theme /nonexistent/colors.toml")
	if m.theme.Name != "terminal" || m.errText == "" {
		t.Errorf("bad theme replaced the current one: %s %q", m.theme.Name, m.errText)
	}
	m.runCommand("theme default")
	_ = m.View() // draws with the new styles
	if colAccent != defaultTheme.Accent {
		t.Error("default not restored")
	}
}
