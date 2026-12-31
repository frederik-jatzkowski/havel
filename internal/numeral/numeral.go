// Package numeral converts the number notation that all Havel languages share.
package numeral

import (
	"strconv"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
)

// Parse converts a binary (0b), hexadecimal (0x) or decimal number. Leading zeros have no meaning.
func Parse(text string, span lean.Option[build.SourceSpan]) lean.Result[uint64, build.Diagnostics] {
	digits, base := text, 10
	if rest, ok := strings.CutPrefix(text, "0b"); ok {
		digits, base = rest, 2
	} else if rest, ok := strings.CutPrefix(text, "0x"); ok {
		digits, base = rest, 16
	}

	value, err := strconv.ParseUint(digits, base, 64)
	if err != nil {
		return lean.Err[uint64](build.Failure("numbers", "numbers.range", "value out of range: "+text+" does not fit in 64 bits", span))
	}

	return lean.Ok[uint64, build.Diagnostics](value)
}
