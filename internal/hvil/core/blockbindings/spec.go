//go:build gosetta

// Package blockbindings runs blockscope without replacing the program that later passes work on.
package blockbindings

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blockscope"
)

func Spec() *gosetta.AnalysisPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().AnalysisFactory(build.Types()).Analysis(blockscope.Spec())
}
