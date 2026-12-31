package assembly_test

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/ast"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly/frontend"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hviltest"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

func TestAssemble(t *testing.T) {
	hviltest.Run(t, "./testdata", "src.hasm", assembly.Assemble)
}

// TestPrint assembles each fixture again from its printed form.
func TestPrint(t *testing.T) {
	require.NoError(t, filepath.WalkDir("testdata", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".hasm" {
			return err
		}

		source, err := os.ReadFile(path)
		require.NoError(t, err)

		expected, err := assembly.Assemble(path, source)
		if err != nil {
			return nil
		}

		program := frontend.Run(build.Settings{}, lean.ByteArrayFromBytes(source)).Value().Get()
		actual, err := assembly.Assemble(path, []byte(assembly.Print(program)))
		require.NoError(t, err, path)
		assert.Equal(t, expected.Instructions, actual.Instructions, path)
		assert.Equal(t, expected.StaticData, actual.StaticData, path)

		return nil
	}))
}

var noSpan = lean.None[build.SourceSpan]()

func assembleItems(items ...ast.Item) (*bytecode.P, error) {
	program := ast.MakeProgram(lean.List[ast.Datum]{}, lean.ListFromSlice(items))

	return assembly.AssembleAST(program, build.NewSource("generated", nil))
}

func TestAssembleAST(t *testing.T) {
	program, err := assembleItems(
		ast.MakeJump(noSpan, "a label that text cannot express"),
		ast.MakeLiteral(noSpan, 1, 2, 1),
		ast.MakeLabel(noSpan, "a label that text cannot express"),
		ast.MakeLiteral(noSpan, 2, 2, 513),
		ast.MakeOneRegister(noSpan, bytecode.OPExit, 2),
	)
	require.NoError(t, err)

	vm := virtualmachine.New(1024, nil, io.Discard, io.Discard)
	require.NoError(t, vm.Execute(program))
	assert.Equal(t, 513, vm.ExitCode())
}

func TestAssembleAST_invalid(t *testing.T) {
	for message, item := range map[string]ast.Item{
		"instruction exit does not have this form":          ast.MakeNoOperands(noSpan, bytecode.OPExit),
		"instruction alloc does not have this form":         ast.MakeOneRegister(noSpan, bytecode.OPAlloc, 2),
		"instruction copy does not have this form":          ast.MakeTwoRegisters(noSpan, bytecode.OPCopy, 2, 2),
		"instruction free does not have this form":          ast.MakeThreeRegisters(noSpan, bytecode.OPFree, 2, 2, 2),
		"instruction jump_relative does not have this form": ast.MakeRegisterImmediate(noSpan, bytecode.OPJumpRelative, 2, 0),
		"invalid size of 3 byte":                            ast.MakeLiteral(noSpan, 3, 2, 0),
		"unresolved name \"x\"":                             ast.MakeJump(noSpan, "x"),
	} {
		_, err := assembleItems(item)
		require.ErrorContains(t, err, "generated: ")
		require.ErrorContains(t, err, message)
	}

	for _, item := range []ast.Item{
		ast.MakeOneRegister(noSpan, bytecode.OPExit, 32),
		ast.MakeRegisterImmediate(noSpan, bytecode.OPStackPtr, 32, 0),
		ast.MakeTwoRegisters(noSpan, bytecode.OPAlloc, 2, 32),
		ast.MakeThreeRegisters(noSpan, bytecode.OPCopy, 2, 2, 32),
		ast.MakeLiteral(noSpan, 1, 32, 0),
		ast.MakeJumpIf(noSpan, 32, "x"),
		ast.MakeLoadLabel(noSpan, 32, "x"),
		ast.MakeCall(noSpan, 32, 0),
	} {
		_, err := assembleItems(item)
		require.ErrorContains(t, err, "register does not exist")
	}
}

func TestAssemble_jumpDistance(t *testing.T) {
	// A 64 bit literal has three words, so that fewer instructions are needed.
	filler := func(words int) string {
		return strings.Repeat("  lit64 r2 0\n", words/3) + strings.Repeat("  debug_stack_push\n", words%3)
	}

	forward := func(words int) string {
		return ".code\n  jump_to_label x\n" + filler(words-1) + "x:\n"
	}
	backward := func(words int) string {
		return ".code\nx:\n" + filler(words) + "  jump_to_label x\n"
	}

	program, err := assembly.Assemble("src.hasm", []byte(forward(32767)))
	require.NoError(t, err)
	assert.Equal(t, bytecode.I(0x7fff0002), program.Instructions[0])

	program, err = assembly.Assemble("src.hasm", []byte(backward(32768)))
	require.NoError(t, err)
	assert.Equal(t, bytecode.I(0x80000002), program.Instructions[32768])

	_, err = assembly.Assemble("src.hasm", []byte(forward(32768)))
	require.ErrorContains(t, err, "src.hasm:2:3: encoding: jump of 32768 words is out of range")

	_, err = assembly.Assemble("src.hasm", []byte(backward(32769)))
	require.ErrorContains(t, err, "encoding: jump of -32769 words is out of range")
}

func TestAssemble_largestOffsets(t *testing.T) {
	program, err := assembly.Assemble("src.hasm", []byte(".code\n  call r2 65535\n  stack_ptr r3 65535\n"))
	require.NoError(t, err)
	assert.Equal(t, []bytecode.I{0xffff0204, 0xffff0326}, program.Instructions)
}

func BenchmarkAssemble(b *testing.B) {
	for _, lines := range []int{100, 1000, 10000} {
		source := []byte(".code\nx:\n" + strings.Repeat("  alu_add_u64 r2 r3 r4\n", lines))

		b.Run(strconv.Itoa(lines), func(b *testing.B) {
			for b.Loop() {
				_, err := assembly.Assemble("src.hasm", source)
				require.NoError(b, err)
			}
		})
	}
}
