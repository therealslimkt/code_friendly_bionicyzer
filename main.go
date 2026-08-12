// / 2>/dev/null ; gorun "$0" "$@" ; exit $?
package main

import (
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"

	"github.com/bitfield/script"
)

var (
	// Opening/closing fence of a fenced code block: up to 3 spaces of
	// indent, then 3+ backticks or tildes.
	fenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")

	// Structural prefix of a line (blockquote markers, list bullet, ATX
	// heading marker). Emitted verbatim so the marker keeps its meaning.
	blockPrefixRe = regexp.MustCompile(`^([\t ]*(?:>[\t ]*)*(?:[-*+][\t ]+|\d+[.)][\t ]+|#{1,6}[\t ]+)?)`)

	// Spans that must survive untouched: images, links, inline code and
	// raw HTML/autolinks. Images are listed first so ![alt](url) matches
	// as an image rather than as a link preceded by "!".
	protectedRe = regexp.MustCompile(
		"!\\[[^\\]]*\\]\\([^)]*\\)" + // ![alt](src)
			"|\\[[^\\]]*\\]\\([^)]*\\)" + // [text](href)
			"|!?\\[[^\\]]*\\]\\[[^\\]]*\\]" + // reference links/images
			"|`+[^`]*`+" + // inline code span
			"|<[^<>]+>", // html tag or autolink
	)
)

// bionic transforms one line of markdown, leaving protected spans alone.
func bionic(line string) string {
	prefix := blockPrefixRe.FindString(line)
	rest := line[len(prefix):]

	var b strings.Builder
	b.WriteString(prefix)

	last := 0
	for _, m := range protectedRe.FindAllStringIndex(rest, -1) {
		b.WriteString(bionicText(rest[last:m[0]]))
		b.WriteString(rest[m[0]:m[1]])
		last = m[1]
	}
	b.WriteString(bionicText(rest[last:]))

	return b.String()
}

// bionicText transforms every word in text, preserving whitespace runs so
// that indentation, table alignment and hard line breaks are kept intact.
func bionicText(text string) string {
	var out, word strings.Builder

	flush := func() {
		if word.Len() > 0 {
			out.WriteString(transformWord(word.String()))
			word.Reset()
		}
	}

	for _, r := range text {
		if unicode.IsSpace(r) {
			flush()
			out.WriteRune(r)
			continue
		}
		word.WriteRune(r)
	}
	flush()

	return out.String()
}

func boldChars(text string, num int) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return text
	}

	// Check if first character is alphanumeric
	if !unicode.IsLetter(runes[0]) && !unicode.IsNumber(runes[0]) {
		// strings starting with `,",( are unchanged
		return text
	}

	// Already emphasised text is left as-is.
	if strings.Contains(text, "**") {
		return text
	}

	n := num
	if n < 1 {
		// n can be 0 for a single char like: a
		n = 1
	}
	if n > len(runes) {
		n = len(runes)
	}

	return fmt.Sprintf("**%s**%s", string(runes[:n]), string(runes[n:]))
}

func transformWord(s string) string {
	textLen := len([]rune(s))

	if textLen/2 > 7 {
		// bold at max 7 characters
		return boldChars(s, 7)
	}
	if textLen%2 == 0 {
		// even
		return boldChars(s, textLen/2)
	}

	// odd
	return boldChars(s, (textLen+1)/2)
}

// lineFilter returns a stateful filter that tracks block context across
// lines, so code blocks and YAML front matter pass through verbatim.
func lineFilter() func(string) string {
	var (
		fence       string // open fence marker, empty when not in a fenced block
		inFront     bool   // inside YAML front matter
		inIndented  bool   // inside an indented (4-space) code block
		prevBlank   = true // start of document counts as a blank line
		seenContent bool
	)

	return func(line string) string {
		trimmed := strings.TrimSpace(line)
		blank := trimmed == ""

		defer func() {
			prevBlank = blank
			if !blank {
				seenContent = true
			}
		}()

		// YAML front matter: --- on the very first line, up to the next ---.
		if inFront {
			if trimmed == "---" || trimmed == "..." {
				inFront = false
			}
			return line
		}
		if !seenContent && trimmed == "---" {
			inFront = true
			return line
		}

		// Fenced code blocks.
		if fence != "" {
			if m := fenceRe.FindStringSubmatch(line); m != nil &&
				m[1][0] == fence[0] && len(m[1]) >= len(fence) {
				fence = ""
			}
			return line
		}
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			fence = m[1]
			return line
		}

		// Indented code blocks: 4+ spaces (or a tab) opening after a blank
		// line. Blank lines inside such a block do not end it.
		indented := strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")
		if inIndented {
			if blank || indented {
				return line
			}
			inIndented = false
		} else if indented && prevBlank {
			inIndented = true
			return line
		}

		if blank {
			return line
		}

		return bionic(line)
	}
}

func main() {
	// read from stdin and write to stdout
	filter := lineFilter()
	script.Stdin().FilterScan(func(line string, w io.Writer) {
		fmt.Fprintf(w, "%s\n", filter(line))
	}).Stdout()
}
