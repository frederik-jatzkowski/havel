//go:build gosetta

package identifiedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/typed"
)

// Spec adds a number that is unique in the program. The names of registers, temporaries and blocks contain it.
func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()

	return f.From(typed.Spec(), "ID",
		f.On[typed.Return](),
		f.On[typed.If](),
		f.On[typed.For](),
		f.On[typed.Read](),
		f.On[typed.Number](),
		f.On[typed.Binary](),
		f.On[typed.Not](),
		f.On[typed.Alloc](),
		f.On[typed.AddressOf](),
		f.On[typed.ElementAddress](),
		f.On[typed.Load](),
		f.On[typed.Store](),
		f.On[typed.Call](),
	)
}
