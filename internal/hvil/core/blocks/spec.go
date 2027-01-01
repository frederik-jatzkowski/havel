//go:build gosetta

package blocks

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blocks/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blockscope"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functions"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functions/model"
)

func Spec() *gosetta.AttrSpec {
	table := blockscope.Spec()
	f := gosetta.Attributes().PassFactory(blockstree.Spec(), functions.Spec())

	return f.Pass(f.Rules(
		f.For[functionsmodel.Block]().FromDeclaration(table),
		f.For[functionsmodel.Label]().FromReference(table, functionsmodel.Label.UseName),
	))
}
