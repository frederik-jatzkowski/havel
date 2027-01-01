package emittedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/layout"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/place"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

// builder collects the assembly for one node. All items have its position.
type builder struct {
	Context Context
	Span    Span
	Items   []ast.Item
}

func (c Context) start(span Span) *builder { return &builder{Context: c, Span: span, Items: nil} }

func (b *builder) add(item ast.Item) { b.Items = append(b.Items, item) }

func (b *builder) done() Code {
	return lean.Ok[lean.List[ast.Item], build.Diagnostics](lean.ListFromSlice(b.Items))
}

func (b *builder) one(op bytecode.OP, x bytecode.R) { b.add(ast.MakeOneRegister(b.Span, op, x)) }

func (b *builder) two(op bytecode.OP, x, y bytecode.R) { b.add(ast.MakeTwoRegisters(b.Span, op, x, y)) }

func (b *builder) three(op bytecode.OP, x, y, z bytecode.R) {
	b.add(ast.MakeThreeRegisters(b.Span, op, x, y, z))
}

func (b *builder) literal(size uint64, register bytecode.R, value uint64) {
	b.add(ast.MakeLiteral(b.Span, size, register, value))
}

// address calculates an address in the frame or in static data.
func (b *builder) address(op bytecode.OP, register bytecode.R, offset uint64) {
	near := min(offset, layout.Limit)
	b.add(ast.MakeRegisterImmediate(b.Span, op, register, near))

	if near < offset {
		b.literal(8, distant, offset-near)
		b.three(bytecode.OPAluAddU64, register, register, distant)
	}
}

func (b *builder) variable(register bytecode.R, variable ir.Variable) {
	if variable.Global {
		b.address(bytecode.OPStaticPtr, register, b.Context.Globals.Find(variable.Name).Get()+variable.Offset)
	} else {
		b.address(bytecode.OPStackPtr, register, b.Context.Variables.Find(variable.Name).Get()+variable.Offset)
	}
}

func (b *builder) saveSlot(slot uint64, register bytecode.R) {
	b.address(bytecode.OPStackPtr, pointer, b.Context.SaveArea+slot*place.SlotSize)
	b.two(bytecode.OPStore64, pointer, register)
}

func (b *builder) loadSlot(slot uint64, register bytecode.R) {
	b.address(bytecode.OPStackPtr, pointer, b.Context.SaveArea+slot*place.SlotSize)
	b.two(bytecode.OPLoad64, register, pointer)
}

// read returns the hardware register with a value. Spilled values are loaded into the given scratch register.
func (b *builder) read(from place.Place, scratch bytecode.R) bytecode.R {
	if !from.Spilled {
		return from.Register
	}

	b.loadSlot(from.Slot, scratch)

	return scratch
}

// write lets add set the register with the result, and then stores it if it is spilled.
func (b *builder) write(to place.Place, add func(result bytecode.R)) {
	if !to.Spilled {
		add(to.Register)

		return
	}

	add(first)
	b.saveSlot(to.Slot, first)
}

// sized returns the variant of an operation for a size of 1, 2, 4 or 8 bytes. The four variants follow each other.
func sized(op bytecode.OP, size uint64) bytecode.OP {
	switch size {
	case 2:
		return op + 1
	case 4:
		return op + 2
	case 8:
		return op + 3
	}

	return op
}
