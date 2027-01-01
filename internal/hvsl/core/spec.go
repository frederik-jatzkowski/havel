//go:build gosetta

// Package core checks a program and translates it to the typed tree.
package core

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/bindings"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/checked"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/declarations"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/structure"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
		bindings.Spec(), resolved.Spec(), declarations.Spec(), structure.Spec(), checked.Spec(),
	)
}
