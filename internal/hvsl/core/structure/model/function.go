package structuremodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
)

// MainName is the function where execution starts.
const MainName = "main"

func Main(program resolvedmodel.Program) lean.Result[resolvedmodel.Program, build.Diagnostics] {
	return require(program, lean.FoldList(program.Declarations, false, orMain), "main", "no main function defined", program.Span)
}

func orMain(next resolvedmodel.Declaration, found bool) bool {
	function, ok := next.Case().(resolvedmodel.Function)

	return found || ok && function.Name == MainName
}

func Function(node resolvedmodel.Function) lean.Result[resolvedmodel.Function, build.Diagnostics] {
	if node.Name == MainName && (!node.Signature.Parameters.IsEmpty() || node.Signature.Result.IsSome()) {
		return require(node, false, "main_signature", "main must have no parameters and no result", node.Span)
	}

	return require(node, !node.Signature.Result.IsSome() || endsIn(node.Members), "end",
		"the end of function "+node.Name+" can be reached without a return", node.Span)
}

// endsIn reports whether the last member is terminating. It looks only at the form of the program.
func endsIn(members lean.List[resolvedmodel.Member]) bool {
	return lean.FoldList(members, false, func(next resolvedmodel.Member, _ bool) bool { return terminating(next) })
}

func terminating(member resolvedmodel.Member) bool {
	switch node := member.Case().(type) {
	case resolvedmodel.Return:
		return true
	case resolvedmodel.If:
		return node.Else.IsSome() && endsIn(node.Then.Members) && endsIn(node.Else.Get().Members)
	case resolvedmodel.For:
		_, always := node.Condition.Case().(resolvedmodel.LiteralTrue)

		return always
	}

	return false
}
