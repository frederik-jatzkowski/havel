// Package assembly turns assembly text or an assembly AST into bytecode.
package assembly

import (
	"github.com/alecthomas/participle/v2/lexer"
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/core/image"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/text"
	textinspect "github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/text/inspect"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

//go:generate go tool gosetta generate github.com/frederik-jatzkowski/havel/internal/...

// Assemble assembles the text of a file. The path is only used for positions.
func Assemble(path string, content []byte) (*bytecode.P, error) {
	return Finish(text.Run(build.Settings{}, lean.ByteArrayFromBytes(content)), build.NewSource(path, content))
}

// Inspect assembles like Assemble and passes the result of every pass to observe.
func Inspect(path string, content []byte, observe inspect.Observer) (*bytecode.P, error) {
	return Finish(textinspect.Run(build.Settings{}, lean.ByteArrayFromBytes(content), observe), build.NewSource(path, content))
}

// AssembleAST assembles a program that a compiler produced. Its spans refer to the given source.
func AssembleAST(program ast.Program, source build.Source) (*bytecode.P, error) {
	return Finish(core.Run(build.Settings{}, program), source)
}

// Finish converts the result of a pipeline that ends with the core of the assembler.
func Finish(result lean.Result[image.Image, build.Diagnostics], source build.Source) (*bytecode.P, error) {
	if result.IsErr() {
		return nil, source.Error(result.Error().Get())
	}

	encoded := result.Value().Get()

	return &bytecode.P{
		StaticData: lean.FoldList(encoded.Static, []byte{}, func(b byte, data []byte) []byte { return append(data, b) }),
		Instructions: lean.FoldList(encoded.Words, nil, func(word image.Word, all []bytecode.I) []bytecode.I {
			return append(all, bytecode.I(word.Value))
		}),
		Positions: lean.FoldList(encoded.Words, nil, func(word image.Word, all []lexer.Position) []lexer.Position {
			return append(all, source.Position(word.Span))
		}),
	}, nil
}
