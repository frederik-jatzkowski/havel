//go:build gosetta

// Package virtualmachine is the backend for the bytecode VM, from MIR to the encoded program.
package virtualmachine

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(lower.Spec(), core.Spec())
}
