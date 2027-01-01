// Package kind distinguishes what a name can refer to.
package kind

type Kind string

const (
	Type     Kind = "type"
	Function Kind = "function"
	Variable Kind = "variable"
)
