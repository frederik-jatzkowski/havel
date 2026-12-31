package convert

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/numbered/model"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/numeral"
)

func Number(node numberedmodel.NumberNode) lean.Result[uint64, build.Diagnostics] {
	return numeral.Parse(node.Text, node.Span)
}
