//go:build gosetta

package variablestree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blocks/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blocks/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variablescope/model"
)

// Spec adds the key of the declaration to each declaration and use.
func Spec() *gosetta.AttrTreeSpec[variablescopemodel.Key] {
	f := gosetta.Attributes().TreeFactory[variablescopemodel.Key]()

	return f.From(blockstree.Spec(), "Key",
		f.On[blocksmodel.Global](),
		f.On[blocksmodel.Variable](),
		f.On[blocksmodel.VariableWrite](),
		f.On[blocksmodel.VariableRead](),
		f.On[blocksmodel.MemPtr](),
	)
}
