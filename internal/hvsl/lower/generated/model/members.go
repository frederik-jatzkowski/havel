package generatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Let sets the variable to zero each time it is reached. Variables of HVIL have unspecified contents.
func Let(_ Context, span Span, name string, t ast.Type) Items {
	b := start(span, 0)
	b.items = append(b.items, NewItemLocal(Local{Value: ast.MakeVariable(span, name, t)}))
	b.clear(name, t, nil)

	return b.code()
}

// clear writes zero to each part that is not a composite.
func (b *builder) clear(variable string, t ast.Type, path []uint64) {
	composite, ok := t.Case().(ast.CompositeType)
	if !ok {
		b.assign(ast.MakeVariableWrite(b.span, variable, lean.ListFromSlice(path)), ast.MakeLiteral(b.span, 0))

		return
	}

	for i, field := range composite.Fields.ToSlice() {
		b.clear(variable, field, append(path[:len(path):len(path)], uint64(i)))
	}
}

// Return writes the result to the address that the caller provided. What follows cannot be reached, but HVIL needs a
// block for it.
func Return(_ Context, span Span, id uint64, value lean.Option[Value]) Items {
	b := start(span, id)
	if value.IsSome() {
		b.use(value.Get())
		b.storeTo(ast.MakeVariableRead(span, resultParameter, lean.Nil[uint64]()), value.Get())
	}

	b.terminate(ast.MakeReturn(span))
	b.label("unreachable")

	return b.code()
}

func Discard(_ Context, value Value) Items {
	b := start(noSpan(), 0)
	b.use(value)

	return b.code()
}

func Dump(_ Context, span Span, value Value) Items {
	b := start(span, 0)
	b.emit(ast.MakeDebugDump(span, b.use(value)))

	return b.code()
}

func If(_ Context, span Span, id uint64, condition Value, then, otherwise lean.List[Item]) Items {
	b := start(span, id)
	b.terminate(ast.MakeIf(span, b.use(condition), b.target("then"), b.target("else")))
	b.label("then")
	b.append(then)
	b.jump("end")
	b.label("else")
	b.append(otherwise)
	b.jump("end")
	b.label("end")

	return b.code()
}

func For(_ Context, span Span, id uint64, condition Value, step, body lean.List[Item]) Items {
	b := start(span, id)
	b.jump("condition")
	b.label("condition")
	b.terminate(ast.MakeIf(span, b.use(condition), b.target("body"), b.target("end")))
	b.label("body")
	b.append(body)
	b.append(step)
	b.jump("condition")
	b.label("end")

	return b.code()
}
