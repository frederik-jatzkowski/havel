package generatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified/model"
)

func noSpan() Span { return lean.None[build.SourceSpan]() }

func scalar(size uint64) ast.Type { return ast.MakeScalarType(noSpan(), size) }

func ref() ast.Type { return ast.MakeRefType(noSpan()) }

func boolean() ast.Type { return scalar(1) }

// index is the type of sizes and numbers of elements.
func index() ast.Type { return scalar(8) }

func isComposite(t ast.Type) bool {
	_, ok := t.Case().(ast.CompositeType)

	return ok
}

func ScalarType(_ Context, node identifiedmodel.ScalarType) lean.Result[ast.Type, build.Diagnostics] {
	return lean.Ok[ast.Type, build.Diagnostics](scalar(node.Size))
}

func RefType(_ Context, _ identifiedmodel.RefType) lean.Result[ast.Type, build.Diagnostics] {
	return lean.Ok[ast.Type, build.Diagnostics](ref())
}

func CompositeType(_ Context, fields lean.List[ast.Type]) lean.Result[ast.Type, build.Diagnostics] {
	return lean.Ok[ast.Type, build.Diagnostics](ast.MakeCompositeType(noSpan(), fields))
}
