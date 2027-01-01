package generatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified/model"
)

const (
	entry = "entry"
	// resultParameter contains the address to which a function writes its result.
	resultParameter = "result"
)

// Program adds the main function of HVIL, which only calls the one of HVSL. A return in the main function of HVIL ends
// the program, even if the program itself called the function.
func Program(_ Context, span Span, main string, functions lean.List[ast.Function]) lean.Result[ast.Program, build.Diagnostics] {
	call := ast.MakeInstruction(span, lean.None[ast.Write](), ast.MakeCallLocal(span, main, lean.Nil[ast.Read]()))
	block := ast.MakeBlock(span, entry, lean.Cons(call, lean.Nil[ast.Instruction]()), ast.MakeReturn(span))
	first := ast.MakeFunction(span, "main", lean.Nil[ast.Variable](), lean.Nil[ast.Variable](), lean.Cons(block, lean.Nil[ast.Block]()))

	return lean.Ok[ast.Program, build.Diagnostics](ast.MakeProgram(span, lean.Nil[ast.Global](), lean.Cons(first, functions)))
}

// Function divides the code into blocks. The last block returns, which also covers a function that reaches its end.
func Function(
	_ Context,
	span Span,
	name string,
	parameters lean.List[ast.Variable],
	result lean.Option[identifiedmodel.Type],
	items lean.List[Item],
) lean.Result[ast.Function, build.Diagnostics] {
	if result.IsSome() {
		parameters = lean.Cons(ast.MakeVariable(span, resultParameter, ref()), parameters)
	}

	current, instructions := Label{Span: span, Name: entry}, []ast.Instruction{}
	locals, blocks := []ast.Variable{}, []ast.Block{}
	end := func(terminator ast.Terminator) {
		blocks = append(blocks, ast.MakeBlock(current.Span, current.Name, lean.ListFromSlice(instructions), terminator))
		instructions = nil
	}

	for _, item := range items.ToSlice() {
		switch node := item.Case().(type) {
		case Instruction:
			instructions = append(instructions, node.Value)
		case Terminator:
			end(node.Value)
		case Label:
			current = node
		case Local:
			locals = append(locals, node.Value)
		}
	}

	end(ast.MakeReturn(span))

	return lean.Ok[ast.Function, build.Diagnostics](
		ast.MakeFunction(span, name, parameters, lean.ListFromSlice(locals), lean.ListFromSlice(blocks)))
}
