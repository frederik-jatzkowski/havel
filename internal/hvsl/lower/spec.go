//go:build gosetta

// Package lower translates the typed tree to the AST of HVIL.
package lower

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/generated"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(identified.Spec(), generated.Spec())
}
