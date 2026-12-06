package main

import "testing"

// The parts that are not known are left out.
func TestDescribe(t *testing.T) {
	tests := []struct{ built, commit, want string }{
		{"", "", "0.2.0"},
		{"2026-12-04 14:32", "", "0.2.0 · 2026-12-04 14:32"},
		{"", "27c3251", "0.2.0 · 27c3251"},
		{"2026-12-04 14:32", "27c3251+", "0.2.0 · 2026-12-04 14:32 · 27c3251+"},
	}
	for _, c := range tests {
		if got := describe("0.2.0", c.built, c.commit); got != c.want {
			t.Errorf("describe(%q, %q) = %q, want %q", c.built, c.commit, got, c.want)
		}
	}
}
