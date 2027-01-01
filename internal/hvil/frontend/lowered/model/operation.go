package loweredmodel

import (
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/numbered/model"
)

// Name is the word after the family. It gives an operation its position.
type Name struct {
	Text string
	Span Span
}

func OperationName(_ Context, node numberedmodel.NameNode) lean.Result[Name, build.Diagnostics] {
	return lean.Ok[Name, build.Diagnostics](Name{Text: node.Text, Span: node.Span})
}

func Mem(_ Context, _ numberedmodel.MemFamily) lean.Result[string, build.Diagnostics] {
	return lean.Ok[string, build.Diagnostics]("mem")
}

func Alu(_ Context, _ numberedmodel.AluFamily) lean.Result[string, build.Diagnostics] {
	return lean.Ok[string, build.Diagnostics]("alu")
}

func Call(_ Context, _ numberedmodel.CallFamily) lean.Result[string, build.Diagnostics] {
	return lean.Ok[string, build.Diagnostics]("call")
}

func Debug(_ Context, _ numberedmodel.DebugFamily) lean.Result[string, build.Diagnostics] {
	return lean.Ok[string, build.Diagnostics]("debug")
}

// operation is an operation whose meaning is not known yet.
type operation struct {
	Name      string
	Span      Span
	Callee    lean.Option[ast.Read]
	Arguments []Argument
}

// Operation chooses the operation for a family and a name and checks the form of its arguments.
func Operation(
	_ Context,
	family string,
	name Name,
	callee lean.Option[ast.Read],
	arguments lean.List[Argument],
) lean.Result[ast.Operation, build.Diagnostics] {
	op := operation{Name: family + "." + name.Text, Span: name.Span, Callee: callee, Arguments: arguments.ToSlice()}

	switch op.Name {
	case "call.local":
		return op.callLocal()
	case "call.dyn":
		return op.callDyn()
	case "mem.element_ptr":
		return op.elementPtr()
	case "mem.ptr":
		return op.memPtr()
	case "call.ptr":
		return op.callPtr()
	case "mem.sizeof":
		return op.expect(ast.MakeMemSizeof(op.Span, op.at(0).Type), Type)
	case "mem.copy":
		return op.expect(ast.MakeMemCopy(op.Span, op.at(0).Read, op.at(1).Read, op.at(2).Read), Value, Value, Value)
	case "mem.store":
		return op.expect(ast.MakeMemStore(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	case "mem.alloc":
		return op.expect(ast.MakeMemAlloc(op.Span, op.at(0).Read), Value)
	case "mem.free":
		return op.expect(ast.MakeMemFree(op.Span, op.at(0).Read), Value)
	case "mem.load":
		return op.expect(ast.MakeMemLoad(op.Span, op.at(0).Read), Value)
	case "debug.dump":
		return op.expect(ast.MakeDebugDump(op.Span, op.at(0).Read), Value)
	case "alu.move":
		return op.expect(ast.MakeAluMove(op.Span, op.at(0).Read), Value)
	case "alu.add_u":
		return op.expect(ast.MakeAluAddU(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	case "alu.sub_u":
		return op.expect(ast.MakeAluSubU(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	case "alu.mul_u":
		return op.expect(ast.MakeAluMulU(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	case "alu.div_u":
		return op.expect(ast.MakeAluDivU(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	case "alu.mod_u":
		return op.expect(ast.MakeAluModU(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	case "alu.eq":
		return op.expect(ast.MakeAluEq(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	case "alu.lt_u":
		return op.expect(ast.MakeAluLtU(op.Span, op.at(0).Read, op.at(1).Read), Value, Value)
	}

	return op.fail("unknown", "unknown operation "+op.Name)
}

func (op operation) callLocal() lean.Result[ast.Operation, build.Diagnostics] {
	callee, isVariable := op.Callee.UnwrapOr(ast.Read{}).Case().(ast.VariableRead)
	if !op.Callee.IsSome() || !isVariable || !callee.Path.IsEmpty() {
		return op.fail("callee", "call.local needs the name of a function")
	}

	if !op.onlyValues() {
		return op.wrongOperands("any number of values")
	}

	return ok(ast.MakeCallLocal(op.Span, callee.Name, op.values()))
}

func (op operation) callDyn() lean.Result[ast.Operation, build.Diagnostics] {
	if !op.Callee.IsSome() {
		return op.fail("callee", "call.dyn needs a register or variable with a function pointer")
	}

	if !op.onlyValues() {
		return op.wrongOperands("any number of values")
	}

	return ok(ast.MakeCallDyn(op.Span, op.Callee.Get(), op.values()))
}

func (op operation) memPtr() lean.Result[ast.Operation, build.Diagnostics] {
	variable, isVariable := op.at(0).Read.Case().(ast.VariableRead)
	if op.matches(Value) && !isVariable {
		return op.fail("operands", "mem.ptr needs a variable, because registers have no address")
	}

	return op.expect(ast.MakeMemPtr(op.Span, variable.Name, variable.Path), Value)
}

func (op operation) callPtr() lean.Result[ast.Operation, build.Diagnostics] {
	function, isVariable := op.at(0).Read.Case().(ast.VariableRead)
	if op.matches(Value) && (!isVariable || !function.Path.IsEmpty()) {
		return op.fail("operands", "call.ptr needs the name of a function")
	}

	return op.expect(ast.MakeCallPtr(op.Span, function.Name), Value)
}

func (op operation) elementPtr() lean.Result[ast.Operation, build.Diagnostics] {
	pointer, element, index := op.at(0), op.at(1), op.at(2)

	switch {
	case op.matches(Value, Type, Number), op.matches(Value, Type, Number, Self):
		return ok(ast.MakeMemElementPtr(op.Span, pointer.Read, element.Type,
			ast.MakeNumberIndex(index.Span, index.Number), op.at(3).Path))
	case op.matches(Value, Type, Value), op.matches(Value, Type, Value, Self):
		return ok(ast.MakeMemElementPtr(op.Span, pointer.Read, element.Type,
			ast.MakeReadIndex(index.Span, index.Read), op.at(3).Path))
	}

	return op.wrongOperands("(value, type, number or value) and optionally self")
}

// at returns an empty argument if there are too few. The form is checked separately.
func (op operation) at(index int) Argument {
	if index < len(op.Arguments) {
		return op.Arguments[index]
	}

	return Argument{}
}

func (op operation) expect(result ast.Operation, kinds ...Kind) lean.Result[ast.Operation, build.Diagnostics] {
	if op.Callee.IsSome() {
		return op.fail("callee", op.Name+" does not take a name after it")
	}

	if !op.matches(kinds...) {
		return op.wrongOperands(describe(kinds))
	}

	return ok(result)
}

func (op operation) matches(kinds ...Kind) bool {
	return !op.Callee.IsSome() && describe(kinds) == describe(op.kinds())
}

func (op operation) onlyValues() bool {
	for _, argument := range op.Arguments {
		if argument.Kind != Value {
			return false
		}
	}

	return true
}

func (op operation) values() lean.List[ast.Read] {
	values := make([]ast.Read, 0, len(op.Arguments))
	for _, argument := range op.Arguments {
		values = append(values, argument.Read)
	}

	return lean.ListFromSlice(values)
}

func (op operation) kinds() []Kind {
	kinds := make([]Kind, 0, len(op.Arguments))
	for _, argument := range op.Arguments {
		kinds = append(kinds, argument.Kind)
	}

	return kinds
}

func (op operation) wrongOperands(expected string) lean.Result[ast.Operation, build.Diagnostics] {
	if op.Callee.IsSome() && op.Name == "mem.element_ptr" {
		return op.fail("callee", op.Name+" does not take a name after it")
	}

	return op.fail("operands", "wrong operands for "+op.Name+": expected "+expected+" but got "+describe(op.kinds()))
}

func (op operation) fail(code, message string) lean.Result[ast.Operation, build.Diagnostics] {
	return lean.Err[ast.Operation](build.Failure("operations", "operations."+code, message, op.Span))
}

func ok(result ast.Operation) lean.Result[ast.Operation, build.Diagnostics] {
	return lean.Ok[ast.Operation, build.Diagnostics](result)
}

func describe(kinds []Kind) string {
	words := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		words = append(words, string(kind))
	}

	return "(" + strings.Join(words, ", ") + ")"
}
