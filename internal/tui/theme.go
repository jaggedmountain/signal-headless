// SPDX-FileCopyrightText: 2026 Jeff Mattson
// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// Theme is the set of colours the terminal UI draws with. Backgrounds and
// body text are never painted: they stay the terminal's own.
type Theme struct {
	Name                       string
	Accent, Dim, Err, OK, Warn color.Color
	Names                      []color.Color // sender names, picked by a hash of the sender
}

// ansiTheme draws with the terminal's 16 colours, apart from the accent.
func ansiTheme(name string, accent color.Color) Theme {
	t := Theme{
		Name: name, Accent: accent,
		Dim: lipgloss.Color("8"), Err: lipgloss.Color("9"), OK: lipgloss.Color("10"), Warn: lipgloss.Color("11"),
	}
	for _, n := range ansiNames {
		t.Names = append(t.Names, lipgloss.Color(n))
	}
	return t
}

// ansiNames: red green yellow blue magenta cyan, then their bright variants.
// Palette themes fill the same slots in the same order, so a sender keeps
// the same hue from one theme to the next.
var ansiNames = []string{"1", "2", "3", "4", "5", "6", "9", "10", "11", "12", "13", "14"}

var (
	// defaultTheme: brand orange (downsampled on 256/16-colour terminals),
	// everything else the terminal's palette.
	defaultTheme = ansiTheme("default", lipgloss.Color("#e67e22"))
	// terminalTheme takes even the accent from the terminal (blue, as
	// Omarchy does for themes that name no accent).
	terminalTheme = ansiTheme("terminal", lipgloss.Color("4"))
)

// palette is a parsed colors.toml: Omarchy's theme format, also used for
// custom themes. Values are "#rrggbb" or a terminal colour number (0-255).
type palette map[string]string

// parsePalette reads the flat key = "value" lines of a colors.toml. It is as
// lenient as Omarchy's own reader: other lines are skipped.
func parsePalette(data []byte) palette {
	p := palette{}
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		k = strings.Trim(strings.TrimSpace(k), `"'`)
		v = strings.TrimSpace(v)
		if v != "" && (v[0] == '"' || v[0] == '\'') {
			end := strings.IndexByte(v[1:], v[0])
			if end < 0 {
				continue
			}
			v = v[1 : 1+end]
		} else if i := strings.IndexByte(v, '#'); i >= 0 {
			v = strings.TrimSpace(v[:i]) // unquoted (a number), trailing comment
		}
		if k != "" {
			p[k] = v
		}
	}
	return p
}

// get returns the first of keys that holds a usable colour, or "".
func (p palette) get(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(p[k]); validColor(v) {
			return v
		}
	}
	return ""
}

func validColor(v string) bool {
	if _, ok := parseHex(v); ok {
		return true
	}
	n, err := strconv.Atoi(v)
	return err == nil && n >= 0 && n <= 255
}

func parseHex(v string) ([3]uint8, bool) {
	var rgb [3]uint8
	if len(v) != 7 || v[0] != '#' {
		return rgb, false
	}
	for i := range rgb {
		n, err := strconv.ParseUint(v[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return rgb, false
		}
		rgb[i] = uint8(n)
	}
	return rgb, true
}

// lighten mixes a hex colour 20% toward white, as Omarchy derives a bright
// variant a theme doesn't name. Terminal colour numbers can't be mixed: "".
func lighten(v string) string {
	rgb, ok := parseHex(v)
	if !ok {
		return ""
	}
	for i, c := range rgb {
		rgb[i] = uint8((int(c)*80 + 255*20 + 50) / 100)
	}
	return fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2])
}

// themeFromPalette maps a palette onto the UI, with Omarchy's aliases
// (legacy color0-15 names, purple for magenta, accent falling back to blue).
// Anything missing keeps the default theme's colour, so a custom theme may
// name only what it changes. Besides the palette names, the roles can be
// set directly: dim, error, success, warning.
func themeFromPalette(name string, p palette) Theme {
	d := defaultTheme
	or := func(v string, fallback color.Color) color.Color {
		if v == "" {
			return fallback
		}
		return lipgloss.Color(v)
	}
	hues := []struct {
		keys, bright []string
	}{
		{[]string{"red", "color1"}, []string{"bright_red", "color9"}},
		{[]string{"green", "color2"}, []string{"bright_green", "color10"}},
		{[]string{"yellow", "color3"}, []string{"bright_yellow", "color11"}},
		{[]string{"blue", "color4"}, []string{"bright_blue", "color12"}},
		{[]string{"magenta", "purple", "color5"}, []string{"bright_magenta", "bright_purple", "color13"}},
		{[]string{"cyan", "color6"}, []string{"bright_cyan", "color14"}},
	}
	t := Theme{Name: name, Names: make([]color.Color, 2*len(hues))}
	for i, h := range hues {
		base := p.get(h.keys...)
		bright := p.get(h.bright...)
		if bright == "" {
			bright = lighten(base)
		}
		t.Names[i] = or(base, d.Names[i])
		t.Names[len(hues)+i] = or(bright, d.Names[len(hues)+i])
	}
	t.Accent = or(p.get("accent", "blue", "color4"), d.Accent)
	t.Dim = or(p.get("dim", "muted", "color8"), d.Dim)
	t.Err = or(p.get("error", "red", "color1"), d.Err)
	t.OK = or(p.get("success", "green", "color2"), d.OK)
	t.Warn = or(p.get("warning", "yellow", "color3"), d.Warn)
	return t
}

// overlayFile, in an Omarchy theme directory, adjusts how signal-headless
// reads that theme: a theme may ship one, and Omarchy renders one into every
// theme from a user template, ~/.config/omarchy/themed/signal-headless.toml.tpl.
const overlayFile = "signal-headless.toml"

// omarchyThemeDir is the current Omarchy theme, or "" without Omarchy.
// Omarchy replaces this directory on every theme switch.
func omarchyThemeDir() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	for _, d := range []string{
		filepath.Join(h, ".local", "state", "omarchy", "current", "theme"),
		filepath.Join(h, ".config", "omarchy", "current", "theme"), // older Omarchy
	} {
		if _, err := os.Stat(filepath.Join(d, "colors.toml")); err == nil {
			return d
		}
	}
	return ""
}

// omarchyThemeName is the current theme's name ("tokyo-night"), or "".
func omarchyThemeName(dir string) string {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "theme.name"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// themeSource loads the theme named by SIGNAL_HEADLESS_THEME and notices when
// the files it came from change, so the UI follows a theme switch live:
//
//	auto (or empty)  Omarchy's current theme when there is one, else default
//	default          brand orange accent, the terminal's colours otherwise
//	terminal         the terminal's colours only
//	omarchy          Omarchy's current theme
//	PATH             a colors.toml-style file, or a directory holding one
type themeSource struct {
	spec  string
	files []fileStamp // what the current theme was read from
}

type fileStamp struct {
	path string
	info os.FileInfo // nil: didn't exist
}

func stamp(path string) fileStamp {
	fi, err := os.Stat(path)
	if err != nil {
		fi = nil
	}
	return fileStamp{path, fi}
}

func (s *themeSource) load() (Theme, error) {
	s.files = nil
	spec := strings.TrimSpace(s.spec)
	switch strings.ToLower(spec) {
	case "default":
		return defaultTheme, nil
	case "terminal":
		return terminalTheme, nil
	case "", "auto", "omarchy":
		dir := omarchyThemeDir()
		if dir == "" {
			if strings.EqualFold(spec, "omarchy") {
				return defaultTheme, errors.New("theme: no current Omarchy theme found")
			}
			return defaultTheme, nil
		}
		name := "omarchy"
		if n := omarchyThemeName(dir); n != "" {
			name += " (" + n + ")"
		}
		return s.read(name, filepath.Join(dir, "colors.toml"), filepath.Join(dir, overlayFile))
	}
	path := expandHome(spec)
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		return s.read(path, filepath.Join(path, "colors.toml"), filepath.Join(path, overlayFile))
	}
	return s.read(path, path)
}

// read merges the files that exist, later ones overriding earlier ones.
func (s *themeSource) read(name string, paths ...string) (Theme, error) {
	p := palette{}
	found := false
	for _, path := range paths {
		st := stamp(path)
		s.files = append(s.files, st)
		if st.info == nil {
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return defaultTheme, fmt.Errorf("theme: %w", err)
		}
		found = true
		for k, v := range parsePalette(b) {
			p[k] = v
		}
	}
	if !found {
		return defaultTheme, fmt.Errorf("theme: %s not found", paths[0])
	}
	return themeFromPalette(name, p), nil
}

// changed reports whether the theme's files differ from when it was loaded.
// None of them existing is a switch in progress (Omarchy removes the theme
// directory, then moves the new one in): wait for it to finish.
func (s *themeSource) changed() bool {
	diff, present := false, false
	for _, f := range s.files {
		now := stamp(f.path)
		if now.info != nil {
			present = true
		}
		if (now.info == nil) != (f.info == nil) ||
			now.info != nil && (!os.SameFile(now.info, f.info) || !now.info.ModTime().Equal(f.info.ModTime()) || now.info.Size() != f.info.Size()) {
			diff = true
		}
	}
	return diff && present
}
