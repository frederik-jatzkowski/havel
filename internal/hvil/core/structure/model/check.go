package structuremodel

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers/model"
)

const (
	Main  = "main"
	Entry = "entry"
)

func Program(node registersmodel.Program) lean.Result[registersmodel.Program, build.Diagnostics] {
	if !lean.FoldList(node.Functions, false, orMain) {
		return lean.Err[registersmodel.Program](failure("main", "no main function defined", node.Span))
	}

	return lean.Ok[registersmodel.Program, build.Diagnostics](node)
}

func orMain(next registersmodel.Function, found bool) bool { return found || next.Name == Main }

func Function(node registersmodel.Function) lean.Result[registersmodel.Function, build.Diagnostics] {
	if !lean.FoldList(node.Blocks, false, orEntry) {
		return lean.Err[registersmodel.Function](failure("entry", "no entry block defined", node.Span))
	}

	if node.Name == Main && !node.Parameters.IsEmpty() {
		return lean.Err[registersmodel.Function](failure("main_parameters", "main must not have parameters", node.Span))
	}

	return lean.Ok[registersmodel.Function, build.Diagnostics](node)
}

func orEntry(next registersmodel.Block, found bool) bool { return found || next.Name == Entry }

func ScalarType(node registersmodel.ScalarType) lean.Result[registersmodel.ScalarType, build.Diagnostics] {
	if node.Size != 1 && node.Size != 2 && node.Size != 4 && node.Size != 8 {
		return lean.Err[registersmodel.ScalarType](failure("scalar_size",
			"invalid scalar size: "+strconv.FormatUint(node.Size, 10)+" byte", node.Span))
	}

	return lean.Ok[registersmodel.ScalarType, build.Diagnostics](node)
}

// VoidType can only come from another compiler, because text has no notation for it.
func VoidType(node registersmodel.VoidType) lean.Result[registersmodel.VoidType, build.Diagnostics] {
	return lean.Err[registersmodel.VoidType](failure("void", "void cannot be declared", node.Span))
}

func failure(code, message string, span lean.Option[build.SourceSpan]) build.Diagnostics {
	return build.Failure("structure", "structure."+code, message, span)
}
