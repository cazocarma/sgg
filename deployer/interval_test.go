package main

import (
	"testing"
	"time"
)

func TestParseInterval(t *testing.T) {
	cases := map[string]time.Duration{
		"":     300 * time.Second,
		"600":  600 * time.Second,
		"10":   60 * time.Second, // mínimo 60
		"abc":  300 * time.Second,
	}
	for in, want := range cases {
		if got := parseInterval(in); got != want {
			t.Errorf("parseInterval(%q)=%v want %v", in, got, want)
		}
	}
}
