package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/numbered/model"
)

type Context struct{}

func InitialContext(_ numberedmodel.Program) Context { return Context{} }

type Span = lean.Option[build.SourceSpan]

// Argument is one argument of an operation. Kind tells which of the other fields are set.
type Argument struct {
	Kind   Kind
	Span   Span
	Read   ast.Read
	Type   ast.Type
	Number uint64
	Path   lean.List[uint64]
}

type Kind string

const (
	Value  Kind = "value"
	Type   Kind = "type"
	Number Kind = "number"
	Self   Kind = "self"
)

func ReadArgument(_ Context, span Span, read ast.Read) lean.Result[Argument, build.Diagnostics] {
	return lean.Ok[Argument, build.Diagnostics](Argument{Kind: Value, Span: span, Read: read})
}

func TypeArgument(_ Context, span Span, value ast.Type) lean.Result[Argument, build.Diagnostics] {
	return lean.Ok[Argument, build.Diagnostics](Argument{Kind: Type, Span: span, Type: value})
}

func NumberArgument(_ Context, span Span, value uint64) lean.Result[Argument, build.Diagnostics] {
	return lean.Ok[Argument, build.Diagnostics](Argument{Kind: Number, Span: span, Number: value})
}

func SelfArgument(_ Context, span Span, path lean.List[uint64]) lean.Result[Argument, build.Diagnostics] {
	return lean.Ok[Argument, build.Diagnostics](Argument{Kind: Self, Span: span, Path: path})
}

func ByteType(_ Context, node numberedmodel.ByteType) lean.Result[ast.Type, build.Diagnostics] {
	return lean.Ok[ast.Type, build.Diagnostics](ast.MakeScalarType(node.Span, 1))
}
