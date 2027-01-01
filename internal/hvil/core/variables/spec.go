//go:build gosetta

package variables

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blocks"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blocks/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variables/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variablescope"
)

func Spec() *gosetta.AttrSpec {
	table := variablescope.Spec()
	f := gosetta.Attributes().PassFactory(variablestree.Spec(), blocks.Spec())

	return f.Pass(f.Rules(
		f.For[blocksmodel.Global]().FromDeclaration(table),
		f.For[blocksmodel.Variable]().FromDeclaration(table),
		f.For[blocksmodel.VariableWrite]().FromReference(table, blocksmodel.VariableWrite.UseName),
		f.For[blocksmodel.VariableRead]().FromReference(table, blocksmodel.VariableRead.UseName),
		f.For[blocksmodel.MemPtr]().FromReference(table, blocksmodel.MemPtr.UseVariable),
	))
}
