//go:build gosetta

package structure

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/structure/model"
)

// Spec checks the rules that need no types.
func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(registers.Spec())

	return f.Pass(
		f.Check(structuremodel.Program),
		f.Check(structuremodel.Function),
		f.Check(structuremodel.ScalarType),
		f.Check(structuremodel.VoidType),
	)
}
