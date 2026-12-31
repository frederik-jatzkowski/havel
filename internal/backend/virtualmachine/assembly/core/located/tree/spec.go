//go:build gosetta

package locatedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed/tree"
)

func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()

	return f.From(addressedtree.Spec(), "Location", f.On[addressedmodel.Label]())
}
