// Package hvilvm compiles HVIL to bytecode for the VM.
package hvilvm

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	assemblyast "github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm/text"
	textinspect "github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm/text/inspect"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend"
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

// CompileAST compiles a program that another compiler produced. Its spans refer to the given source.
func CompileAST(program ast.Program, source build.Source) (*bytecode.P, error) {
	lowered := core.Run(build.Settings{}, program)
	if lowered.IsErr() {
		return nil, source.Error(lowered.Error().Get())
	}

	return assembly.Finish(virtualmachine.Run(build.Settings{}, lowered.Value().Get()), source)
}

// Assembly compiles the text of a file, but stops before the assembler.
func Assembly(path string, content []byte) (assemblyast.Program, error) {
	settings, source := build.Settings{}, build.NewSource(path, content)

	parsed := frontend.Run(settings, lean.ByteArrayFromBytes(content))
	if parsed.IsErr() {
		return assemblyast.Program{}, source.Error(parsed.Error().Get())
	}

	lowered := core.Run(settings, parsed.Value().Get())
	if lowered.IsErr() {
		return assemblyast.Program{}, source.Error(lowered.Error().Get())
	}

	code := lower.Run(settings, lowered.Value().Get())
	if code.IsErr() {
		return assemblyast.Program{}, source.Error(code.Error().Get())
	}

	return code.Value().Get(), nil
}
