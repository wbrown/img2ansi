package main

import (
	"testing"

	"github.com/wbrown/img2ansi"
)

func TestParseBackground(t *testing.T) {
	for _, input := range []string{"#12aBef", "12aBef"} {
		got, err := parseBackground(input)
		if err != nil || got != (img2ansi.RGB{R: 0x12, G: 0xab, B: 0xef}) {
			t.Errorf("parseBackground(%q) = %v, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "#abc", "#1234567", "#zzzzzz", "#-12345", "#12345 "} {
		if _, err := parseBackground(input); err == nil {
			t.Errorf("parseBackground(%q) should fail", input)
		}
	}
}
