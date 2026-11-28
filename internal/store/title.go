package store

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	titleWordCap  = 14
	titleMinWords = 3
	titleQuotes   = "\"'“”‘’«»"
)

// titleDanglingWords are dropped from the end of a model title until the
// last word is a content word. titleClauseWords start a new phrase; the
// cut keeps the words before the clause word.
var titleDanglingWords = map[string]struct{}{
	"the": {}, "a": {}, "an": {}, "in": {}, "of": {}, "to": {}, "for": {},
	"and": {}, "with": {}, "on": {}, "from": {}, "at": {}, "by": {}, "or": {},
	"as": {}, "into": {}, "onto": {}, "over": {}, "after": {}, "before": {},
	"about": {}, "up": {}, "down": {}, "off": {}, "out": {}, "via": {}, "per": {},
}

var titleClauseWords = map[string]struct{}{
	"when": {}, "while": {}, "because": {}, "after": {}, "before": {},
	"if": {}, "that": {}, "which": {}, "so": {}, "then": {},
}

// CleanOverlayTitle normalizes a model title before it is stored as an overlay.
// It matches cleanSmartTitle in internal/server/static/index.html. Raw agent
// titles are not passed through here.
//
// The result is the first line, without a leading "Title:" prefix, surrounding
// quotes, or a repeated leading "To"/"To:". Trailing punctuation is removed,
// then dangling function words are dropped from the end. More than 14 words
// are cut on the last comma, semicolon, colon, dash, or clause word inside
// that window, keeping at least 3 words when a boundary allows it. Fewer than
// 3 words becomes an empty string.
func CleanOverlayTitle(raw string) string {
	line := firstTitleLine(raw)
	line = stripTitlePrefix(line)
	line = strings.TrimSpace(line)
	line = strings.Trim(line, titleQuotes)
	line = strings.Join(strings.Fields(line), " ")
	line = stripTitlePunct(line)
	line = strings.TrimSpace(line)
	line = stripLeadingTo(line)
	line = strings.TrimSpace(line)
	if line == "" {
		return ""
	}
	words := dropDanglingTitleWords(strings.Fields(line))
	if len(words) > titleWordCap {
		words = cutTitlePhrase(words)
	}
	if len(words) < titleMinWords {
		return ""
	}
	return strings.Join(words, " ")
}

func firstTitleLine(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return s[:i]
	}
	return s
}

func stripTitlePrefix(s string) string {
	trimmed := strings.TrimLeftFunc(s, unicode.IsSpace)
	const word = "title"
	if len(trimmed) <= len(word) || !strings.EqualFold(trimmed[:len(word)], word) || trimmed[len(word)] != ':' {
		return s
	}
	return strings.TrimLeftFunc(trimmed[len(word)+1:], unicode.IsSpace)
}

func stripLeadingTo(s string) string {
	for {
		low := strings.ToLower(s)
		switch {
		case strings.HasPrefix(low, "to:"):
			s = strings.TrimLeftFunc(s[len("to:"):], unicode.IsSpace)
		case strings.HasPrefix(low, "to "):
			s = strings.TrimLeftFunc(s[len("to "):], unicode.IsSpace)
		default:
			return s
		}
	}
}

func stripTitlePunct(s string) string {
	for {
		next := strings.TrimSpace(strings.TrimRightFunc(s, isTitlePunct))
		if next == s {
			return s
		}
		s = next
	}
}

func isTitlePunct(r rune) bool {
	switch r {
	case '.', ',', ';', ':', '-', '–', '—', '−', '…':
		return true
	default:
		return false
	}
}

func wordCore(w string) string {
	return strings.ToLower(stripTitlePunct(w))
}

func dropDanglingTitleWords(words []string) []string {
	out := words
	for len(out) > 0 {
		last := out[len(out)-1]
		core := wordCore(last)
		if core == "" {
			out = out[:len(out)-1]
			continue
		}
		if _, ok := titleDanglingWords[core]; ok {
			out = out[:len(out)-1]
			continue
		}
		cleaned := stripTitlePunct(last)
		if cleaned != last {
			out = append([]string(nil), out...)
			out[len(out)-1] = cleaned
		}
		return out
	}
	return out
}

// cutTitlePhrase shortens words to at most titleWordCap. The last phrase
// boundary inside that window wins when at least titleMinWords remain before
// it. Otherwise the first titleWordCap words are kept and dangling words are
// dropped again.
func cutTitlePhrase(words []string) []string {
	window := words
	if len(window) > titleWordCap {
		window = window[:titleWordCap]
	}
	for i := len(window) - 1; i >= 1; i-- {
		core := wordCore(window[i])
		if _, ok := titleClauseWords[core]; ok && core != "" {
			left := trimTitleEdge(window[:i])
			if len(left) >= titleMinWords {
				return left
			}
			continue
		}
		if endsTitlePhrase(window[i]) {
			left := trimTitleEdge(window[:i+1])
			if len(left) >= titleMinWords {
				return left
			}
		}
	}
	return dropDanglingTitleWords(append([]string(nil), window...))
}

func trimTitleEdge(words []string) []string {
	out := append([]string(nil), words...)
	for len(out) > 0 {
		cleaned := stripTitlePunct(out[len(out)-1])
		if cleaned == "" {
			out = out[:len(out)-1]
			continue
		}
		out[len(out)-1] = cleaned
		return out
	}
	return out
}

func endsTitlePhrase(w string) bool {
	if w == "" {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(w)
	switch r {
	case ',', ';', ':', '-', '–', '—', '−':
		return true
	default:
		return false
	}
}
