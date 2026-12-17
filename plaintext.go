package main

import (
	"html"
	"regexp"
	"strings"
)

// Tezenis HTML (product descriptions, promotions) is never passed through
// to a page. plainText turns it into text: tags dropped, entities decoded,
// paragraph and line breaks kept as newlines, other whitespace collapsed.
// The result is still escaped by html/template like any other text, so
// nothing in it can become markup.
var (
	breakTags  = regexp.MustCompile(`(?i)<\s*(br|/p|/div|/li|/h[1-6])\b[^>]*>`)
	anyTag     = regexp.MustCompile(`<[^>]*>`)
	spaces     = regexp.MustCompile(`[ \t\r\f\v\x{00a0}]+`)
	blankLines = regexp.MustCompile(`\n\s*\n+`)
)

func plainText(s string) string {
	s = breakTags.ReplaceAllString(s, "\n")
	s = anyTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	// A "<" left by unescaping cannot open a tag here: the output is plain
	// text and the templates escape it.
	s = spaces.ReplaceAllString(s, " ")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	s = strings.Join(lines, "\n")
	s = blankLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}
