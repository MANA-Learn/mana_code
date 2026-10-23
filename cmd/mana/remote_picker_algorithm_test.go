// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Tests from fixed Mayoi remote_test.go and remote_ui_test.go.
package main

import "testing"

func TestPickDir(t *testing.T) {
	for _, c := range []struct{ query, dir, prefix string }{
		{"/home/me/", "/home/me", ""},
		{"/home/me/pro", "/home/me", "pro"},
		{"/", "/", ""},
		{"", "/", ""},
		{"/srv", "/", "srv"},
	} {
		if dir, prefix := pickDir(c.query); dir != c.dir || prefix != c.prefix {
			t.Errorf("pickDir(%q) = %q, %q", c.query, dir, prefix)
		}
	}
}
func TestExpandHome(t *testing.T) {
	for _, c := range []struct{ query, want string }{
		{"~", "/home/me/"},
		{"~/src", "/home/me/src"},
		{"~/", "/home/me/"},
		{"/srv/~", "/srv/~"},
		{"~other", "~other"},
	} {
		if got := expandHome(c.query, "/home/me"); got != c.want {
			t.Errorf("expandHome(%q) = %q, want %q", c.query, got, c.want)
		}
	}
	if got := expandHome("~/x", ""); got != "~/x" {
		t.Errorf("without a home: %q", got)
	}
}
