// Package hvslvm compiles HVSL to bytecode for the VM.
package hvslvm

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	assemblyast "github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	backend "github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvslvm/text"
	textinspect "github.com/frederik-jatzkowski/havel/internal/compiler/hvslvm/text/inspect"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	hvilcore "github.com/frederik-jatzkowski/havel/internal/hvil/core"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

// Compile compiles the text of a file. The path is only used for positions.
func Compile(path string, content []byte) (*bytecode.P, error) {
	return assembly.Finish(text.Run(build.Settings{}, lean.ByteArrayFromBytes(content)), build.NewSource(path, content))
}

// Inspect compiles like Compile and passes the result of every pass to observe.
func Inspect(path string, content []byte, observe inspect.Observer) (*bytecode.P, error) {
	return assembly.Finish(textinspect.Run(build.Settings{}, lean.ByteArrayFromBytes(content), observe), build.NewSource(path, content))
}

// HVIL compiles the text of a file to HVIL. All names in the result are valid in HVIL text.
func HVIL(path string, content []byte) (ast.Program, error) {
	settings, source := build.Settings{}, build.NewSource(path, content)

	parsed := frontend.Run(settings, lean.ByteArrayFromBytes(content))
	if parsed.IsErr() {
		return ast.Program{}, source.Error(parsed.Error().Get())
	}

	typed := core.Run(settings, parsed.Value().Get())
	if typed.IsErr() {
		return ast.Program{}, source.Error(typed.Error().Get())
	}

	lowered := lower.Run(settings, typed.Value().Get())
	if lowered.IsErr() {
		return ast.Program{}, source.Error(lowered.Error().Get())
	}

	return lowered.Value().Get(), nil
}

// Assembly compiles the text of a file, but stops before the assembler.
func Assembly(path string, content []byte) (assemblyast.Program, error) {
	settings, source := build.Settings{}, build.NewSource(path, content)

	program, err := HVIL(path, content)
	if err != nil {
		return assemblyast.Program{}, err
	}

	lowered := hvilcore.Run(settings, program)
	if lowered.IsErr() {
		return assemblyast.Program{}, source.Error(lowered.Error().Get())
	}

	code := backend.Run(settings, lowered.Value().Get())
	if code.IsErr() {
		return assemblyast.Program{}, source.Error(code.Error().Get())
	}

	return code.Value().Get(), nil
}
