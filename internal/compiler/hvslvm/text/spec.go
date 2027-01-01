//go:build gosetta

// Package text is the whole compiler, from HVSL text to bytecode.
package text

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine"
	"github.com/frederik-jatzkowski/havel/internal/build"
	hvilcore "github.com/frederik-jatzkowski/havel/internal/hvil/core"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(frontend.Spec(), core.Spec(), lower.Spec(), hvilcore.Spec(), virtualmachine.Spec())
}
