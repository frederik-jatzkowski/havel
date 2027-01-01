//go:build gosetta

package identified

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified/count"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/typed"
)

func Spec() *gosetta.StatefulAttrSpec {
	f := gosetta.Attributes().StatefulPassFactory[uint64](identifiedtree.Spec(), typed.Spec())

	return f.Pass(count.Start, f.Rule(count.Next))
}
