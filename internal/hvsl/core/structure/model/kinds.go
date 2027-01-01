package structuremodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/declared/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/kind"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/scope/model"
)

type Span = lean.Option[build.SourceSpan]

type Kinds = declaredmodel.AttributeIndex

func NamedType(node resolvedmodel.NamedType, kinds Kinds) lean.Result[resolvedmodel.NamedType, build.Diagnostics] {
	return refersTo(node, kinds, node.Key, kind.Type, node.Name, node.Span)
}

func VariableRead(node resolvedmodel.VariableRead, kinds Kinds) lean.Result[resolvedmodel.VariableRead, build.Diagnostics] {
	return refersTo(node, kinds, node.Key, kind.Variable, node.Name, node.Span)
}

func VariableName(node resolvedmodel.VariableName, kinds Kinds) lean.Result[resolvedmodel.VariableName, build.Diagnostics] {
	return refersTo(node, kinds, node.Key, kind.Variable, node.Name, node.Span)
}

func CallLocal(node resolvedmodel.CallLocal, kinds Kinds) lean.Result[resolvedmodel.CallLocal, build.Diagnostics] {
	return refersTo(node, kinds, node.Key, kind.Function, node.Function, node.Span)
}

func refersTo[T any](node T, kinds Kinds, key scopemodel.Key, wanted kind.Kind, name string, span Span) lean.Result[T, build.Diagnostics] {
	found := kinds.Lookup(key).UnwrapOr("")

	return require(node, found == wanted, "kind", name+" is a "+string(found)+" and not a "+string(wanted), span)
}

func require[T any](node T, ok bool, code, message string, span Span) lean.Result[T, build.Diagnostics] {
	if !ok {
		return lean.Err[T](build.Failure("structure", "structure."+code, message, span))
	}

	return lean.Ok[T, build.Diagnostics](node)
}
