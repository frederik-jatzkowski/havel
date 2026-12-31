package locate

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/located/model"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Label(node locatedmodel.Label) lean.Result[uint64, build.Diagnostics] {
	return lean.Ok[uint64, build.Diagnostics](node.Address)
}
