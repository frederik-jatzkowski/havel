//go:build gosetta

package framed

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/layout"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/tree"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/machine"
)

func Spec() *gosetta.StatefulAttrSpec {
	f := gosetta.Attributes().StatefulPassFactory[layout.State](framedtree.Spec(), machine.Spec())

	return f.Pass(layout.Start, f.Rules(
		f.For[machine.Global]().Compute(layout.Global),
		f.For[machine.Variable]().Compute(layout.Variable),
		f.For[machine.Block]().Compute(layout.Block),
		f.For[machine.Function]().Compute(layout.Function),
	))
}
