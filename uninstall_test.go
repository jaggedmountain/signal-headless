// SPDX-FileCopyrightText: 2026 Jeff Mattson
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestPackageManaged(t *testing.T) {
	for exe, want := range map[string]bool{
		"/usr/bin/signal-headless":                true,
		"/usr/local/bin/signal-headless":          false,
		"/home/me/.local/bin/signal-headless":     false,
		"/opt/signal-headless/signal-headless":    false,
		`C:\Users\me\AppData\signal-headless.exe`: false,
	} {
		if got := packageManaged(exe); got != want {
			t.Errorf("packageManaged(%q) = %v", exe, got)
		}
	}
}
