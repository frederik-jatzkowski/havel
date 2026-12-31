//go:build gosetta

package located

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/located/locate"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/located/tree"
)

// Spec publishes the addresses of the labels as an index.
func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(locatedtree.Spec(), addressed.Spec())

	return f.Pass(f.Rules(
		f.For[addressedmodel.Label]().Compute(locate.Label).IndexBy(addressedmodel.Label.UseKey),
	))
}
