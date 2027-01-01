//go:build gosetta

package structure

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/declared"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/structure/model"
)

// Spec checks the rules that need no types of expressions.
func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(resolved.Spec())

	return f.Pass(
		f.Check(structuremodel.NamedType, declared.Spec()),
		f.Check(structuremodel.VariableRead, declared.Spec()),
		f.Check(structuremodel.VariableName, declared.Spec()),
		f.Check(structuremodel.CallLocal, declared.Spec()),
		f.Check(structuremodel.Struct),
		f.Check(structuremodel.Function),
		f.Check(structuremodel.Finite),
		f.Check(structuremodel.Main),
	)
}
