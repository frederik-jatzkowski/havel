//go:build gosetta

package frontend

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/lowered"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/numbered"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend/parser"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
		parser.Spec(), numbered.Spec(), lowered.Spec(),
	)
}
