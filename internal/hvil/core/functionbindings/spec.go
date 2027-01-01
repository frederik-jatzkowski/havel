//go:build gosetta

// Package functionbindings runs functionscope without replacing the program that later passes work on.
package functionbindings

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functionscope"
)

func Spec() *gosetta.AnalysisPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().AnalysisFactory(build.Types()).Analysis(functionscope.Spec())
}
