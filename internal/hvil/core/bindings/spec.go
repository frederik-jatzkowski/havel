//go:build gosetta

// Package bindings runs scope without replacing the program that later passes work on.
package bindings

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/scope"
)

func Spec() *gosetta.AnalysisPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().AnalysisFactory(build.Types()).Analysis(scope.Spec())
}
