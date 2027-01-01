// Package ir contains the values that the typed tree and MIR share.
package ir

// Variable is a place in memory: a global, parameter or local, and an offset in bytes inside it.
// Its name is unique together with Global, because names are already resolved.
type Variable struct {
	Global bool
	Name   string
	Offset uint64
}

// Operator is the function of a binary instruction.
type Operator string

const (
	Add      Operator = "add"
	Sub      Operator = "sub"
	Mul      Operator = "mul"
	Div      Operator = "div"
	Mod      Operator = "mod"
	Equal    Operator = "equal"
	LessThan Operator = "less_than"
)

// PointerSize is the size of refs, function pointers, sizes and indices.
const PointerSize = 8
