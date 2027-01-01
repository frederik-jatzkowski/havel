package loweredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend/numbered/model"
)

// Name is the name of an operation or field.
type Name struct {
	Text string
	Span Span
}

func OperationName(_ Context, node numberedmodel.NameNode) lean.Result[Name, build.Diagnostics] {
	return ok(Name{Text: node.Text, Span: node.Span})
}

func Mem(_ Context, _ numberedmodel.MemFamily) lean.Result[string, build.Diagnostics] {
	return ok("mem")
}

func Alu(_ Context, _ numberedmodel.AluFamily) lean.Result[string, build.Diagnostics] {
	return ok("alu")
}

// Debug chooses an operation that can only be a statement.
func Debug(_ Context, name Name, operands Operands) lean.Result[ast.Evaluation, build.Diagnostics] {
	r := read(operands)

	if name.Text != "dump" {
		return unknown[ast.Evaluation]("debug", name)
	}

	value := r.expression()

	return finish(r, ast.MakeDebugDump(name.Span, value))
}

func Literal(_ Context, name Name, operands Operands) lean.Result[ast.Expression, build.Diagnostics] {
	r := read(operands)

	switch name.Text {
	case "true", "false":
		if operands.Given {
			r.fail(operands.Start, "literal."+name.Text+" has no operands")
		}

		if name.Text == "true" {
			return r.result(ast.MakeLiteralTrue(name.Span))
		}

		return r.result(ast.MakeLiteralFalse(name.Span))
	case "uint":
		if !operands.Given {
			r.fail(operands.Start, "literal.uint needs operands")
		}

		value, bits := r.number(), r.number()

		return finish(r, ast.MakeLiteralUint(name.Span, value, bits))
	}

	return unknown[ast.Expression]("literal", name)
}

func Call(_ Context, name Name, callee string, operands Operands) lean.Result[ast.Expression, build.Diagnostics] {
	if name.Text != "local" {
		return unknown[ast.Expression]("call", name)
	}

	r, arguments := read(operands), []ast.Expression{}
	for r.hasMore() {
		arguments = append(arguments, r.expression())
	}

	return finish(r, ast.MakeCallLocal(name.Span, callee, lean.ListFromSlice(arguments)))
}

// Operation chooses the operation for a family and a name, and checks the form of its operands.
func Operation(_ Context, family string, name Name, operands Operands) lean.Result[ast.Expression, build.Diagnostics] {
	r := read(operands)

	switch family + "." + name.Text {
	case "alu.add":
		return r.binary(name, ast.MakeAluAdd)
	case "alu.sub":
		return r.binary(name, ast.MakeAluSub)
	case "alu.mul":
		return r.binary(name, ast.MakeAluMul)
	case "alu.div":
		return r.binary(name, ast.MakeAluDiv)
	case "alu.mod":
		return r.binary(name, ast.MakeAluMod)
	case "alu.eq":
		return r.binary(name, ast.MakeAluEq)
	case "alu.lt":
		return r.binary(name, ast.MakeAluLt)
	case "alu.leq":
		return r.binary(name, ast.MakeAluLeq)
	case "alu.gt":
		return r.binary(name, ast.MakeAluGt)
	case "alu.geq":
		return r.binary(name, ast.MakeAluGeq)
	case "mem.store":
		return r.binary(name, ast.MakeMemStore)
	case "alu.not":
		return r.unary(name, ast.MakeAluNot)
	case "mem.free":
		return r.unary(name, ast.MakeMemFree)
	case "mem.load":
		return r.unary(name, ast.MakeMemLoad)
	case "mem.alloc":
		element, count := r.typ(), lean.None[ast.Expression]()
		if r.hasMore() {
			count = lean.Some(r.expression())
		}

		return finish(r, ast.MakeMemAlloc(name.Span, element, count))
	case "mem.ptr":
		variable := r.variable()

		return finish(r, ast.MakeMemPtr(name.Span, variable))
	case "mem.cast":
		value, target := r.expression(), r.typ()

		return finish(r, ast.MakeMemCast(name.Span, value, target))
	case "mem.gep":
		value, index, path := r.element()

		return finish(r, ast.MakeMemGep(name.Span, value, index, path))
	}

	return unknown[ast.Expression](family, name)
}

func unknown[T any](family string, name Name) lean.Result[T, build.Diagnostics] {
	return lean.Err[T](build.Failure("operations", "operations.unknown", "unknown operation "+family+"."+name.Text, name.Span))
}
