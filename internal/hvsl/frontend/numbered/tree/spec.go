//go:build gosetta

package numberedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/cst"
)

func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()

	return f.From(cst.Spec(), "Value", f.On[cst.NumberNode]())
}
