//go:build gosetta

package registerstree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registerscope/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variables/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variables/tree"
)

// Spec adds the key of the declaration to each declaration and use.
func Spec() *gosetta.AttrTreeSpec[registerscopemodel.Key] {
	f := gosetta.Attributes().TreeFactory[registerscopemodel.Key]()

	return f.From(variablestree.Spec(), "Key",
		f.On[variablesmodel.RegisterWrite](),
		f.On[variablesmodel.RegisterRead](),
	)
}
