// SPDX-FileCopyrightText: 2026 Jeff Mattson
// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type helpSection struct {
	title string
	rows  [][2]string // keys, what they do
}

// helpPairs are shown side by side when the terminal is wide enough,
// stacked otherwise.
var helpPairs = [][2]helpSection{
	{
		{"Threads", [][2]string{
			{"J / K, ctrl+n / ctrl+p", "next / previous thread"},
			{"n, tab", "next unread thread"},
			{"C, m", "new conversation (to:)"},
			{":archive / :archived", "hide / show archived"},
		}},
		{"Messages", [][2]string{
			{"j / k", "select message"},
			{"g / G", "oldest / newest"},
			{"ctrl+u/d", "page up / down"},
			{"/", "search (enter again: next)"},
		}},
	},
	{
		{"Writing", [][2]string{
			{"enter, i, c", "compose in this thread"},
			{"enter", "send"},
			{"alt+enter", "newline (also ctrl+j)"},
			{"ctrl+e", "edit draft in $EDITOR"},
			{"ctrl+t, a", "attach a file (tab completes)"},
			{"A", "clear attachments"},
			{"x / u", "clear draft / restore it"},
			{"ctrl+x", "drop the link preview"},
			{"esc", "leave compose (draft is kept)"},
		}},
		{"Acting on the selected message", [][2]string{
			{"r", "reply (quote)"},
			{"e, +", "react (1-6 quick picks)"},
			{"D", "delete for everyone (own)"},
			{"o", "open attachments"},
			{"R", "retry failed download"},
			{"y", "copy text"},
			{"esc", "back to newest"},
		}},
	},
}

const (
	helpIndent = 3 // rows under a section title
	helpGap    = 3 // between side-by-side sections
	helpFooter = "q quit (confirm with q or enter; ctrl+c quits at once) · ? close this help"
)

// sectionLines lays a section out in at most w columns: keys, then what
// they do, wrapped beside them; when that column would be too narrow, each
// description goes under its keys instead.
func (s helpSection) lines(w int) []string {
	keyW := 0
	for _, r := range s.rows {
		keyW = max(keyW, ansi.StringWidth(r[0]))
	}
	out := []string{" " + stHeader.Render(s.title)}
	pad := strings.Repeat(" ", helpIndent)
	descW := w - helpIndent - keyW - 2
	for _, r := range s.rows {
		if descW < 16 {
			out = append(out, pad+r[0])
			out = append(out, wrapLines(r[1], w-helpIndent-2, pad+"  ")...)
			continue
		}
		for i, l := range wrapLines(r[1], descW, "") {
			k := ""
			if i == 0 {
				k = r[0]
			}
			out = append(out, pad+padRight(k, keyW)+"  "+l)
		}
	}
	return out
}

// wrapLines word-wraps s to w columns, each line prefixed.
func wrapLines(s string, w int, prefix string) []string {
	lines := strings.Split(ansi.Wrap(s, max(1, w), ""), "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return lines
}

func widest(lines []string) int {
	w := 0
	for _, l := range lines {
		w = max(w, ansi.StringWidth(l))
	}
	return w
}

// helpLines is the help, laid out for w columns: the key sections side by
// side when they fit, else stacked; commands and footer wrapped to match.
func helpLines(w int) []string {
	const natural = 1 << 10
	lw, rw := 0, 0
	for _, p := range helpPairs {
		lw = max(lw, widest(p[0].lines(natural)))
		rw = max(rw, widest(p[1].lines(natural)))
	}
	sideBySide := lw+helpGap+rw <= w
	var keys []string
	for _, p := range helpPairs {
		if sideBySide {
			left, right := p[0].lines(lw), p[1].lines(rw)
			for i := range max(len(left), len(right)) {
				var l, r string
				if i < len(left) {
					l = left[i]
				}
				if i < len(right) {
					r = right[i]
				}
				keys = append(keys, strings.TrimRight(padRight(l, lw+helpGap)+r, " "))
			}
		} else {
			keys = append(keys, p[0].lines(w)...)
			keys = append(keys, "")
			keys = append(keys, p[1].lines(w)...)
		}
		keys = append(keys, "")
	}
	w = min(w, widest(keys)) // the rest no wider than the key sections
	out := append([]string{stHeader.Render("signal-headless — keys"), ""}, keys...)

	// Commands, wrapped between items.
	out = append(out, " "+stHeader.Render("Commands (:)"))
	pad := strings.Repeat(" ", helpIndent)
	line := ""
	for _, c := range commandHelp {
		switch {
		case line == "":
			line = c
		case helpIndent+ansi.StringWidth(line+" · "+c) <= w:
			line += " · " + c
		default:
			out = append(out, pad+line)
			line = c
		}
	}
	out = append(out, pad+line, "")
	out = append(out, wrapLines(helpFooter, w-1, " ")...)
	for i, l := range out {
		out[i] = ansi.Truncate(l, w, "…") // a narrower terminal than anything fits
	}
	return out
}

// helpBox: rounded border and one column of padding on each side.
const helpBoxW, helpBoxH = 4, 2

// helpView is what of the help fits on screen, from the scroll position.
func (m *Model) helpView() (lines []string, maxScroll int) {
	lines = helpLines(max(1, m.width-helpBoxW))
	rows := max(1, m.height-helpBoxH)
	if len(lines) <= rows {
		return lines, 0
	}
	rows-- // for the scroll hint
	maxScroll = len(lines) - rows
	m.helpScroll = min(max(m.helpScroll, 0), maxScroll)
	hint := "↓ j/k scroll · other keys close"
	if m.helpScroll == maxScroll {
		hint = "↑ j/k scroll · other keys close"
	}
	return append(lines[m.helpScroll:m.helpScroll+rows:m.helpScroll+rows], stDim.Render(ansi.Truncate(hint, m.width-helpBoxW, "…"))), maxScroll
}

func (m *Model) renderHelp() string {
	lines, _ := m.helpView()
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colAccent).Padding(0, 1).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// handleHelpKey scrolls help that doesn't fit; any other key closes it.
func (m *Model) handleHelpKey(s string) {
	_, maxScroll := m.helpView()
	if maxScroll > 0 {
		page := max(1, m.height-helpBoxH-2)
		switch s {
		case "j", "down":
			m.helpScroll++
			return
		case "k", "up":
			m.helpScroll--
			return
		case "space", "ctrl+d", "pgdown":
			m.helpScroll += page
			return
		case "ctrl+u", "pgup":
			m.helpScroll -= page
			return
		case "g", "home":
			m.helpScroll = 0
			return
		case "G", "end":
			m.helpScroll = maxScroll
			return
		}
	}
	m.mode = modeNormal
	m.helpScroll = 0
}
