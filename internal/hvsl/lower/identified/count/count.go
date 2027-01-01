package count

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/typed"
)

type Step struct {
	Attribute uint64
	State     uint64
}

func Start(_ typed.Program) uint64 { return 1 }

func Next(id uint64) lean.Result[Step, build.Diagnostics] {
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: id, State: id + 1})
}
