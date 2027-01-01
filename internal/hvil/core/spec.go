//go:build gosetta

// Package core checks a program and translates it to MIR. All compilers that produce the AST share it.
package core

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blockbindings"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/blocks"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/checked"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/expanded"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functionbindings"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functions"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/identified"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registerbindings"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/registers"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/structure"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variablebindings"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/variables"
)

func Spec() *gosetta.PipelineSpec[build.Settings, build.Diagnostic] {
	return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
		functionbindings.Spec(), blockbindings.Spec(), variablebindings.Spec(), registerbindings.Spec(),
		functions.Spec(), blocks.Spec(), variables.Spec(), registers.Spec(),
		structure.Spec(), checked.Spec(),
		identified.Spec(), expanded.Spec(),
	)
}
