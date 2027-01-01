// Package ir contains the values that the typed tree uses in its nodes.
package ir

// Operator is the function of an operation with two operands.
type Operator string

const (
	Add            Operator = "add"
	Sub            Operator = "sub"
	Mul            Operator = "mul"
	Div            Operator = "div"
	Mod            Operator = "mod"
	Equal          Operator = "equal"
	LessThan       Operator = "less_than"
	LessOrEqual    Operator = "less_or_equal"
	GreaterThan    Operator = "greater_than"
	GreaterOrEqual Operator = "greater_or_equal"
)
