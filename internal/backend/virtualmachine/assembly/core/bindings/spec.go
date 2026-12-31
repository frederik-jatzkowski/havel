//go:build gosetta

// Package bindings collects the labels without replacing the program that later passes work on.
package bindings

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/labels"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.AnalysisPipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().AnalysisFactory(build.Types()).Analysis(labels.Spec())
}
