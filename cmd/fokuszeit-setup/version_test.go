package main

import "testing"

func TestVersionOlder(t *testing.T) {
	cases := []struct {
		incoming, installed string
		older               bool
	}{
		{"1.3.0", "1.4.0", true},
		{"1.4.0", "1.3.0", false},
		{"1.4.0", "1.4.0", false},
		{"1.4.2", "1.4.0", false},
		{"0.1.0", "100.0.0", true},
		{"bad", "1.0.0", false},
	}
	for _, c := range cases {
		if versionOlder(c.incoming, c.installed) != c.older {
			t.Fatalf("incorrect result for %q %q", c.incoming, c.installed)
		}
	}
}
