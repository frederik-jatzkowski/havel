//go:build gosetta

package identifiedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/typed"
)

// Spec adds a number that is unique in the program. The names of new registers start with it.
func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()

	return f.From(typed.Spec(), "ID",
		f.On[typed.Literal](),
		f.On[typed.Move](),
		f.On[typed.Binary](),
		f.On[typed.Alloc](),
		f.On[typed.Free](),
		f.On[typed.Load](),
		f.On[typed.Store](),
		f.On[typed.Copy](),
		f.On[typed.AddressOf](),
		f.On[typed.FunctionAddress](),
		f.On[typed.ElementAddress](),
		f.On[typed.Call](),
		f.On[typed.Dump](),
		f.On[typed.If](),
	)
}
