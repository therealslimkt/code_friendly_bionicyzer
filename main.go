// / 2>/dev/null ; gorun "$0" "$@" ; exit $?
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// Opening/closing fence of a fenced code block: up to 3 spaces of
	// indent, then 3+ backticks or tildes.
	fenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")

	// Structural prefix of a line (blockquote markers, list bullet, ATX
	// heading marker). Emitted verbatim so the marker keeps its meaning.
	blockPrefixRe = regexp.MustCompile(`^([\t ]*(?:>[\t ]*)*(?:[-*+][\t ]+|\d+[.)][\t ]+|#{1,6}[\t ]+)?)`)

	// Spans that must survive untouched: images, links, inline code, raw
	// HTML/autolinks and text that is already emphasised. Images are listed
	// before links so ![alt](url) matches as an image rather than as a link
	// preceded by "!", and longer emphasis runs are listed before shorter
	// ones so *** is not consumed as ** followed by *.
	protectedRe = regexp.MustCompile(
		"!\\[[^\\]]*\\]\\([^)]*\\)" + // ![alt](src)
			"|\\[[^\\]]*\\]\\([^)]*\\)" + // [text](href)
			"|!?\\[[^\\]]*\\]\\[[^\\]]*\\]" + // reference links/images
			"|`+[^`]*`+" + // inline code span
			"|<[^<>]+>" + // html tag or autolink
			"|\\*\\*\\*[^*]+\\*\\*\\*" + // ***bold italic***
			"|\\*\\*[^*]+\\*\\*" + // **bold**
			"|\\*[^*\\s][^*]*\\*" + // *italic*
			"|___[^_]+___" + // ___bold italic___
			"|__[^_]+__" + // __bold__
			"|\\b_[^_]+_\\b", // _italic_ (not intra_word underscores)
	)
)

// bionic transforms one line of markdown, leaving protected spans alone.
func bionic(line string) string {
	prefix := blockPrefixRe.FindString(line)
	rest := line[len(prefix):]

	var b strings.Builder
	b.WriteString(prefix)

	last := 0
	for _, m := range protectedSpans(rest) {
		if m[0] > last {
			b.WriteString(bionicText(rest[last:m[0]]))
		}
		b.WriteString(rest[m[0]:m[1]])
		last = m[1]
	}
	b.WriteString(bionicText(rest[last:]))

	return b.String()
}

// protectedSpans finds the regions of text that must not be transformed.
// Each regex match is widened to cover the whole whitespace-delimited word
// it sits in, so a word that is only partly protected is left alone rather
// than being split into a protected part and a transformable remainder
// (which is what would turn "**Th**e" into "**Th****e**" on a second run).
// Overlapping spans are merged so the result is ordered and disjoint.
func protectedSpans(text string) [][]int {
	matches := protectedRe.FindAllStringIndex(text, -1)
	if matches == nil {
		return nil
	}

	spans := make([][]int, 0, len(matches))
	for _, m := range matches {
		start, end := m[0], m[1]

		for start > 0 {
			r, size := utf8.DecodeLastRuneInString(text[:start])
			if unicode.IsSpace(r) {
				break
			}
			start -= size
		}
		for end < len(text) {
			r, size := utf8.DecodeRuneInString(text[end:])
			if unicode.IsSpace(r) {
				break
			}
			end += size
		}

		if n := len(spans); n > 0 && start <= spans[n-1][1] {
			if end > spans[n-1][1] {
				spans[n-1][1] = end
			}
			continue
		}
		spans = append(spans, []int{start, end})
	}

	return spans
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
	// Read from stdin and write to stdout. bufio.Reader is used rather than
	// bufio.Scanner because research documents routinely carry paragraphs
	// well past Scanner's 64KB token ceiling.
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	filter := lineFilter()

	for {
		line, err := in.ReadString('\n')

		// A final chunk without a trailing newline is still a line; emit it
		// without inventing a newline the input did not have.
		if len(line) > 0 {
			eol := ""
			if strings.HasSuffix(line, "\n") {
				line, eol = strings.TrimSuffix(line, "\n"), "\n"
			}
			trailingCR := strings.HasSuffix(line, "\r")
			line = strings.TrimSuffix(line, "\r")
			if trailingCR {
				eol = "\r" + eol
			}
			fmt.Fprintf(out, "%s%s", filter(line), eol)
		}

		if err != nil {
			if err != io.EOF {
				fmt.Fprintln(os.Stderr, "bionicyzer:", err)
				out.Flush()
				os.Exit(1)
			}
			return
		}
	}
}
