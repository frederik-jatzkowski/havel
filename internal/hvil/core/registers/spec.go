//go:build gosetta

package registers

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registerscope"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variables"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variables/model"
)

func Spec() *gosetta.AttrSpec {
	table := registerscope.Spec()
	f := gosetta.Attributes().PassFactory(registerstree.Spec(), variables.Spec())

	return f.Pass(f.Rules(
		f.For[variablesmodel.RegisterWrite]().FromDeclaration(table),
		f.For[variablesmodel.RegisterRead]().FromReference(table, variablesmodel.RegisterRead.UseName),
	))
}
