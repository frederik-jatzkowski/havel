package expandedmodel

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/identified/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
)

type Context struct{}

func InitialContext(_ identifiedmodel.Program) Context { return Context{} }

// Code is the expansion of one instruction.
type Code = lean.Result[lean.List[mir.Instruction], build.Diagnostics]

// builder collects the expansion of one instruction. All parts have its position.
type builder struct {
	Span lean.Option[build.SourceSpan]
	ID   uint64
	Code []mir.Instruction
}

func start(span lean.Option[build.SourceSpan], id uint64) *builder {
	return &builder{Span: span, ID: id, Code: nil}
}

func (b *builder) add(instruction mir.Instruction) { b.Code = append(b.Code, instruction) }

func (b *builder) done() Code {
	return lean.Ok[lean.List[mir.Instruction], build.Diagnostics](lean.ListFromSlice(b.Code))
}

// fresh names a register after the instruction and the role that the register has in it.
func (b *builder) fresh(role string) string { return strconv.FormatUint(b.ID, 10) + "." + role }

func named(register string) string { return "$" + register }

// read returns the register with the contents of a place.
func (b *builder) read(place identifiedmodel.Place, role string) string {
	switch node := place.Case().(type) {
	case identifiedmodel.RegisterPlace:
		return named(node.Name)
	case identifiedmodel.VariablePlace:
		address, value := b.fresh(role+"_address"), b.fresh(role)
		b.add(mir.MakeAddress(b.Span, address, node.Variable))
		b.add(mir.MakeLoad(b.Span, value, node.Size, address))

		return value
	}

	return ""
}

// write lets add define the register with the result, and then stores it if the target is a variable.
func (b *builder) write(target identifiedmodel.Place, add func(result string)) {
	switch node := target.Case().(type) {
	case identifiedmodel.RegisterPlace:
		add(named(node.Name))
	case identifiedmodel.VariablePlace:
		address, value := b.fresh("target_address"), b.fresh("result")
		add(value)
		b.add(mir.MakeAddress(b.Span, address, node.Variable))
		b.add(mir.MakeStore(b.Span, node.Size, address, value))
	}
}

func (b *builder) literal(value uint64, role string) string {
	register := b.fresh(role)
	b.add(mir.MakeLiteral(b.Span, register, 8, value))

	return register
}

func sizeOf(place identifiedmodel.Place) uint64 {
	switch node := place.Case().(type) {
	case identifiedmodel.RegisterPlace:
		return node.Size
	case identifiedmodel.VariablePlace:
		return node.Size
	}

	return 0
}
