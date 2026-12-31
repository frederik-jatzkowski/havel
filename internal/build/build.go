// Package build holds the settings, diagnostics and spans that all pipelines share.
package build

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

// Settings configures a pipeline. There are no options yet.
type Settings struct{}

// SourceSpan is a half-open range of bytes. Path stays empty, because passes don't know the file.
type SourceSpan struct {
	Path  string
	Start uint
	End   uint
}

type Diagnostic struct {
	Stage   string
	Code    string
	Message string
	Span    lean.Option[SourceSpan]
}

type Diagnostics = lean.List[Diagnostic]

func NewDiagnostic(stage, code, message string, span lean.Option[SourceSpan]) Diagnostic {
	return Diagnostic{Stage: stage, Code: code, Message: message, Span: span}
}

// Failure returns the diagnostics of a helper that fails with a single error.
func Failure(stage, code, message string, span lean.Option[SourceSpan]) Diagnostics {
	return lean.Cons(NewDiagnostic(stage, code, message, span), Diagnostics{})
}
