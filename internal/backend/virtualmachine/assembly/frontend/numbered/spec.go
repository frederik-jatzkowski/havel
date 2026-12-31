//go:build gosetta

package numbered

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/numbered/convert"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/numbered/tree"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/syntax"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(numberedtree.Spec(), syntax.Spec())

	return f.Pass(f.Rules(
		f.For[syntax.NumberNode]().Compute(convert.Number),
	))
}
