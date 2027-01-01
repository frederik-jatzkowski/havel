//go:build gosetta

package blockstree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blockscope/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functions/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functions/tree"
)

// Spec adds the key of the declaration to each declaration and use.
func Spec() *gosetta.AttrTreeSpec[blockscopemodel.Key] {
	f := gosetta.Attributes().TreeFactory[blockscopemodel.Key]()

	return f.From(functionstree.Spec(), "Key",
		f.On[functionsmodel.Block](),
		f.On[functionsmodel.Label](),
	)
}
