//go:build gosetta

// Package lower translates MIR to assembly for the bytecode VM.
package lower

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/allocated"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/emitted"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(allocated.Spec(), framed.Spec(), emitted.Spec())
}
