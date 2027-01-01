// Package generatedmodel contains the rules that translate to HVIL.
//
//golean:generate:enum Item { Instruction default, Terminator, Label, Local }
package generatedmodel

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified/model"
)

type Context struct{}

func InitialContext(_ identifiedmodel.Program) Context { return Context{} }

type Span = lean.Option[build.SourceSpan]

// Item is a part of a function before it is divided into blocks.
//
// Instruction contains exactly one instruction, in the order of execution.
type Instruction struct{ Value ast.Instruction }

// Terminator ends the current block. A Label must follow, except at the end of the function.
type Terminator struct{ Value ast.Terminator }

// Label starts a block.
type Label struct {
	Span Span
	Name string
}

// Local declares a variable. It can occur anywhere.
type Local struct{ Value ast.Variable }

type Items = lean.Result[lean.List[Item], build.Diagnostics]

// Value is the code of an expression and the place of its result. A composite is always in a temporary variable of its
// own, and everything else in a register. Nothing can therefore change the result before it is used.
type Value struct {
	Code lean.List[Item]
	// Type is void if there is no result.
	Type   ast.Type
	Result ast.Read
}

// builder collects the code of one node. All parts have its position.
type builder struct {
	span  Span
	id    uint64
	items []Item
}

func start(span Span, id uint64) *builder { return &builder{span: span, id: id, items: nil} }

func (b *builder) append(code lean.List[Item]) { b.items = append(b.items, code.ToSlice()...) }

// use adds the code of an operand and returns the place of its result.
func (b *builder) use(value Value) ast.Read {
	b.append(value.Code)

	return value.Result
}

func (b *builder) emit(operation ast.Operation) {
	b.items = append(b.items, NewItemInstruction(Instruction{Value: ast.MakeInstruction(b.span, lean.None[ast.Write](), operation)}))
}

func (b *builder) assign(target ast.Write, operation ast.Operation) {
	b.items = append(b.items, NewItemInstruction(Instruction{Value: ast.MakeInstruction(b.span, lean.Some(target), operation)}))
}

// define writes the result of an operation to a new register. The role must be unique in the node.
func (b *builder) define(role string, t ast.Type, operation ast.Operation) ast.Read {
	name := b.name("r", role)
	b.assign(ast.MakeRegisterWrite(b.span, name, t), operation)

	return ast.MakeRegisterRead(b.span, name)
}

// temporary declares a new variable. A node has at most one.
func (b *builder) temporary(t ast.Type) string {
	name := b.name("t", "")
	b.items = append(b.items, NewItemLocal(Local{Value: ast.MakeVariable(b.span, name, t)}))

	return name
}

func (b *builder) terminate(terminator ast.Terminator) {
	b.items = append(b.items, NewItemTerminator(Terminator{Value: terminator}))
}

func (b *builder) label(role string) {
	b.items = append(b.items, NewItemLabel(Label{Span: b.span, Name: b.name("b", role)}))
}

func (b *builder) target(role string) ast.Label { return ast.MakeLabel(b.span, b.name("b", role)) }

func (b *builder) jump(role string) { b.terminate(ast.MakeGoto(b.span, b.target(role))) }

// name returns a name that is valid in HVIL and contains the ID of the node.
func (b *builder) name(prefix, role string) string {
	name := prefix + strconv.FormatUint(b.id, 10)
	if role == "" {
		return name
	}

	return name + "_" + role
}

func (b *builder) addressOf(variable, role string) ast.Read {
	return b.define(role, ref(), ast.MakeMemPtr(b.span, variable, lean.Nil[uint64]()))
}

// addressOfResult returns the address of a composite value.
func (b *builder) addressOfResult(composite ast.Read, role string) ast.Read {
	variable, _ := composite.Case().(ast.VariableRead)

	return b.addressOf(variable.Name, role)
}

func (b *builder) sizeOf(t ast.Type) ast.Read {
	return b.define("size", index(), ast.MakeMemSizeof(b.span, t))
}

func (b *builder) copy(destination, source ast.Read, t ast.Type) {
	size := b.sizeOf(t)
	b.emit(ast.MakeMemCopy(b.span, destination, source, size))
}

// storeTo writes a value to an address.
func (b *builder) storeTo(address ast.Read, value Value) {
	if isComposite(value.Type) {
		b.copy(address, b.addressOfResult(value.Result, "source"), value.Type)
	} else {
		b.emit(ast.MakeMemStore(b.span, address, value.Result))
	}
}

func (b *builder) code() Items {
	return lean.Ok[lean.List[Item], build.Diagnostics](lean.ListFromSlice(b.items))
}

func (b *builder) value(t ast.Type, result ast.Read) lean.Result[Value, build.Diagnostics] {
	return lean.Ok[Value, build.Diagnostics](Value{Code: lean.ListFromSlice(b.items), Type: t, Result: result})
}

// void is the result of an expression without a value.
func (b *builder) void() lean.Result[Value, build.Diagnostics] {
	return b.value(ast.MakeVoidType(b.span), ast.Read{})
}
