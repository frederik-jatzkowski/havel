//go:build gosetta

// Package core checks a program and translates it to MIR. All compilers that produce the AST share it.
package core

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/bindings"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/checked"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/expanded"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/identified"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/structure"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
		bindings.Spec(), resolved.Spec(),
		structure.Spec(), checked.Spec(),
		identified.Spec(), expanded.Spec(),
	)
}
