package checkedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/types"
)

// check contains the error of a rule that the program breaks.
type check = lean.Option[build.Diagnostics]

func require(ok bool, span Span, message string) check {
	if ok {
		return lean.None[build.Diagnostics]()
	}

	return lean.Some(build.Failure("types", "types.invalid", message, span))
}

// result returns the value if all checks passed, and the first error otherwise.
func result[T any](value T, checks ...check) lean.Result[T, build.Diagnostics] {
	for _, next := range checks {
		if next.IsSome() {
			return lean.Err[T](next.Get())
		}
	}

	return lean.Ok[T, build.Diagnostics](value)
}

func hasType(value Value, wanted types.Type, span Span, role string) check {
	return require(types.Equal(value.Type, wanted), span, role+" must be "+types.String(wanted)+" but was "+types.String(value.Type))
}

func isPointer(value Value, span Span) check {
	return require(types.Target(value.Type).IsSome(), span, "expected a pointer but got "+types.String(value.Type))
}
