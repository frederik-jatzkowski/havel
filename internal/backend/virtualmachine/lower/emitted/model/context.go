package emittedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/model"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

const (
	mainFunction = "main"
	entryBlock   = "entry"
)

type Span = lean.Option[build.SourceSpan]

// Context contains the offsets that the current code refers to.
type Context struct {
	Globals   lean.OrderedMap[string, uint64]
	Function  string
	Variables lean.OrderedMap[string, uint64]
	FrameSize uint64
	SaveArea  uint64
}

func InitialContext(program framedmodel.Program) Context {
	return Context{Globals: lean.FoldList(program.Globals, lean.OrderedMap[string, uint64]{}, addGlobal)}
}

func addGlobal(next framedmodel.Global, all lean.OrderedMap[string, uint64]) lean.OrderedMap[string, uint64] {
	return all.Insert(next.Name, next.Offset)
}

func addVariable(next framedmodel.Variable, all lean.OrderedMap[string, uint64]) lean.OrderedMap[string, uint64] {
	return all.Insert(next.Name, next.Offset)
}

func InFunction(c Context, node framedmodel.Function) lean.Result[Context, build.Diagnostics] {
	parameters := lean.FoldList(node.Parameters, lean.OrderedMap[string, uint64]{}, addVariable)

	return lean.Ok[Context, build.Diagnostics](Context{
		Globals:   c.Globals,
		Function:  node.Name,
		Variables: lean.FoldList(node.Locals, parameters, addVariable),
		FrameSize: node.Offset,
		SaveArea:  0,
	})
}

func InBlock(c Context, node framedmodel.Block) lean.Result[Context, build.Diagnostics] {
	c.SaveArea = node.Offset

	return lean.Ok[Context, build.Diagnostics](c)
}

func label(function, block string) string { return function + "." + block }

// Program starts with a call of main. In contrast to a jump, its distance has no limit.
func Program(
	_ Context,
	static lean.List[ast.Datum],
	functions lean.List[ast.Item],
) lean.Result[ast.Program, build.Diagnostics] {
	none := lean.None[build.SourceSpan]()
	code := lean.Cons(ast.MakeLoadLabel(none, pointer, label(mainFunction, entryBlock)), lean.Cons(ast.MakeCall(none, pointer, 0), functions))

	return lean.Ok[ast.Program, build.Diagnostics](ast.MakeProgram(static, code))
}

func Global(c Context, node framedmodel.Global) lean.Result[lean.List[ast.Datum], build.Diagnostics] {
	return lean.Ok[lean.List[ast.Datum], build.Diagnostics](lean.ListFromSlice(c.data(node)))
}

func (c Context) data(node framedmodel.Global) []ast.Datum {
	switch initial := node.Initial.Get().Case().(type) {
	case framedmodel.Number:
		if node.Initial.IsSome() {
			return []ast.Datum{ast.MakeNumber(node.Span, node.Size, initial.Value)}
		}
	case framedmodel.GlobalAddress:
		// Static data has the handle 0, so the pointer is equal to the offset.
		return []ast.Datum{ast.MakeNumber(node.Span, 8, c.Globals.Find(initial.Global).Get())}
	case framedmodel.FunctionPointer:
		return []ast.Datum{ast.MakeLabelAddress(node.Span, label(initial.Function, entryBlock))}
	}

	var zeros []ast.Datum
	for rest := node.Size; rest > 0; {
		size := uint64(1)
		if rest >= 8 {
			size = 8
		}

		zeros, rest = append(zeros, ast.MakeNumber(node.Span, size, 0)), rest-size
	}

	return zeros
}

// Code is the assembly for one node.
type Code = lean.Result[lean.List[ast.Item], build.Diagnostics]

// Label marks the start of a block.
func Label(c Context, node framedmodel.Block) lean.Result[ast.Item, build.Diagnostics] {
	return lean.Ok[ast.Item, build.Diagnostics](ast.MakeLabel(node.Span, label(c.Function, node.Name)))
}

// The scratch registers of the calling convention. Their values are lost after each instruction.
const (
	first   bytecode.R = 24 // the first operand or the result
	second  bytecode.R = 25
	third   bytecode.R = 26
	distant bytecode.R = 30 // the rest of an offset that doesn't fit in an instruction
	pointer bytecode.R = 31 // an address in the save area or frame header, or of a function
)
