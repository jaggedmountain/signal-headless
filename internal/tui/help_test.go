// SPDX-FileCopyrightText: 2026 Jeff Mattson
// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestHelpFits(t *testing.T) {
	for _, w := range []int{20, 30, 45, 55, 70, 80, 95, 100, 140} {
		for _, h := range []int{10, 20, 50} {
			m := testModel()
			m.width, m.height, m.mode = w, h, modeHelp
			out := m.renderHelp()
			if got := lipgloss.Height(out); got > h {
				t.Errorf("%dx%d: %d rows", w, h, got)
			}
			for _, l := range strings.Split(out, "\n") {
				if ansi.StringWidth(l) > w {
					t.Errorf("%dx%d: row too wide: %q", w, h, ansi.Strip(l))
					break
				}
			}
			// Both box corners on screen: the right border isn't cut off.
			if !strings.Contains(out, "╮") || !strings.Contains(out, "╯") {
				t.Errorf("%dx%d: box clipped", w, h)
			}
		}
	}
}

func TestHelpScroll(t *testing.T) {
	m := testModel()
	m.width, m.height, m.mode = 80, 15, modeHelp
	_, maxScroll := m.helpView()
	if maxScroll == 0 {
		t.Fatal("expected help to overflow 15 rows")
	}
	m.handleHelpKey("j")
	m.handleHelpKey("G")
	m.helpView()
	if m.mode != modeHelp || m.helpScroll != maxScroll {
		t.Errorf("after G: mode %v scroll %d, want %d", m.mode, m.helpScroll, maxScroll)
	}
	m.handleHelpKey("j") // past the end stays at the end
	m.helpView()
	if m.helpScroll != maxScroll {
		t.Errorf("scrolled past the end: %d", m.helpScroll)
	}
	m.handleHelpKey("q")
	if m.mode != modeNormal || m.helpScroll != 0 {
		t.Errorf("q didn't close help")
	}

	// When it fits, any key closes it (j included).
	m.width, m.height, m.mode = 120, 50, modeHelp
	m.handleHelpKey("j")
	if m.mode != modeNormal {
		t.Error("j didn't close help that fits")
	}
}
