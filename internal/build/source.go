package build

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/alecthomas/participle/v2/lexer"
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

// Source converts the spans of a file to positions.
type Source struct {
	path  string
	text  []byte
	lines []int // offset of the first byte of each line
}

func NewSource(path string, text []byte) Source {
	lines := []int{0}
	for i, b := range text {
		if b == '\n' {
			lines = append(lines, i+1)
		}
	}

	return Source{path: path, text: text, lines: lines}
}

// Position returns the start of a span. Without a span, only the file is known.
func (s Source) Position(span lean.Option[SourceSpan]) lexer.Position {
	if !span.IsSome() {
		return lexer.Position{Filename: s.path}
	}

	offset := min(int(span.Get().Start), len(s.text))
	line := sort.SearchInts(s.lines, offset+1) - 1

	return lexer.Position{
		Filename: s.path,
		Offset:   offset,
		Line:     line + 1,
		Column:   utf8.RuneCount(s.text[s.lines[line]:offset]) + 1,
	}
}

// Error joins diagnostics to one error with a line for each.
func (s Source) Error(diagnostics Diagnostics) error {
	var messages bytes.Buffer

	lean.FoldList(diagnostics, &messages, func(d Diagnostic, out *bytes.Buffer) *bytes.Buffer {
		if out.Len() > 0 {
			out.WriteByte('\n')
		}

		if !d.Span.IsSome() {
			fmt.Fprintf(out, "%s: %s: %s", s.path, d.Stage, d.Message)
		} else {
			fmt.Fprintf(out, "%s: %s: %s", s.Position(d.Span), d.Stage, d.Message)
		}

		return out
	})

	return errors.New(messages.String())
}
