//go:build gosetta

package numbered

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/cst"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/numbered/convert"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/numbered/tree"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), cst.Spec())

	return f.Pass(f.Rules(
		f.For[cst.NumberNode]().Compute(convert.Number),
	))
}
