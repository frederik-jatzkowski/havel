//go:build gosetta

// Package text is the whole assembler, from text to the encoded program.
package text

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(frontend.Spec(), core.Spec())
}
