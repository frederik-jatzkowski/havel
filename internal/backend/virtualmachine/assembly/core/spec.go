//go:build gosetta

// Package core assembles an AST. Compilers that end in assembly run it as their last step.
package core

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/addressed"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/bindings"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/checked"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/encoded"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/located"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
		checked.Spec(),
		bindings.Spec(), resolved.Spec(),
		addressed.Spec(), located.Spec(),
		encoded.Spec(),
	)
}
