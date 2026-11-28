package store

import (
	"strings"
	"testing"
)

func TestCleanOverlayTitle(t *testing.T) {
	fourteen := "Fix postal login redirect bug tonight please ship patch today now quickly always here"
	fourteenWhen := "Fix the login redirect bug when users return tonight please ship today now here"
	earlyWhen := "Fix when the login redirect bug tonight please ship patch today now quickly always here extra"
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "dangling in the",
			in:   "To investigate and fix the login redirect bug in the",
			want: "investigate and fix the login redirect bug",
		},
		{
			name: "title quotes period",
			in:   `Title: "Fix the checkout error."`,
			want: "Fix the checkout error",
		},
		{
			name: "curly quotes period",
			in:   "Title: “Fix the checkout error.”",
			want: "Fix the checkout error",
		},
		{
			name: "guillemets",
			in:   "«Fix the checkout error»",
			want: "Fix the checkout error",
		},
		{
			name: "leading to",
			in:   "To Fix the login redirect",
			want: "Fix the login redirect",
		},
		{
			name: "leading to colon",
			in:   "To: Add webhook handler retry logic",
			want: "Add webhook handler retry logic",
		},
		{
			name: "repeated to",
			in:   "To To: Fix the login redirect",
			want: "Fix the login redirect",
		},
		{
			name: "trailing dangling",
			in:   "Update the webhook handler with",
			want: "Update the webhook handler",
		},
		{
			name: "cut at when",
			in:   "Fix the login redirect bug in the postal app when a user signs in from a mobile device and gets sent to the wrong page",
			want: "Fix the login redirect bug in the postal app",
		},
		{
			name: "cut at comma",
			in:   "Fix the checkout bug, please ship the patch tonight now quickly always today extra here soon",
			want: "Fix the checkout bug",
		},
		{
			name: "early when keeps fourteen",
			in:   earlyWhen,
			want: "Fix when the login redirect bug tonight please ship patch today now quickly always",
		},
		{
			name: "under three",
			in:   "To the",
			want: "",
		},
		{
			name: "two words",
			in:   "Hi there",
			want: "",
		},
		{
			name: "three words",
			in:   "Fix the bug",
			want: "Fix the bug",
		},
		{
			name: "short unchanged",
			in:   "Fix Postal mobile login redirect bug",
			want: "Fix Postal mobile login redirect bug",
		},
		{
			name: "when kept under cap",
			in:   "Fix the bug when users return",
			want: "Fix the bug when users return",
		},
		{
			name: "fourteen kept",
			in:   fourteen,
			want: fourteen,
		},
		{
			name: "fourteen with when kept",
			in:   fourteenWhen,
			want: fourteenWhen,
		},
		{
			name: "fifteenth dropped",
			in:   "Rewrite postal login redirect bug tonight please ship patch today now quickly always in. production",
			want: "Rewrite postal login redirect bug tonight please ship patch today now quickly always",
		},
		{
			name: "first line",
			in:   "Fix the checkout error.\nIgnore this second sentence entirely please",
			want: "Fix the checkout error",
		},
	}
	if n := len(strings.Fields(fourteen)); n != 14 {
		t.Fatalf("fourteen fixture has %d words", n)
	}
	if n := len(strings.Fields(fourteenWhen)); n != 14 {
		t.Fatalf("fourteen when fixture has %d words", n)
	}
	if n := len(strings.Fields("Fix when the login redirect bug tonight please ship patch today now quickly always")); n != 14 {
		t.Fatalf("early when result has %d words", n)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanOverlayTitle(tt.in)
			if got != tt.want {
				t.Fatalf("CleanOverlayTitle(%q) = %q want %q", tt.in, got, tt.want)
			}
			if got == "" {
				return
			}
			fields := strings.Fields(got)
			if len(fields) < 3 || len(fields) > 14 {
				t.Fatalf("word count %d for %q", len(fields), got)
			}
			last := strings.ToLower(strings.TrimRight(fields[len(fields)-1], ".,;:…-–—−"))
			if _, ok := titleDanglingWords[last]; ok {
				t.Fatalf("ends on dangling %q in %q", last, got)
			}
		})
	}

	for word := range titleDanglingWords {
		in := "Fix the checkout " + word
		got := CleanOverlayTitle(in)
		if got != "Fix the checkout" {
			t.Fatalf("dangling %q: got %q", word, got)
		}
	}
}
