package hvilvm_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hviltest"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

const fixtures = "../../../pkg/hvil/testdata"

func TestCompile(t *testing.T) {
	hviltest.Run(t, fixtures, "src.hvil", hvilvm.Compile)
}

func eachFixture(t *testing.T, test func(t *testing.T, path string, source []byte)) {
	t.Helper()

	for _, directory := range hviltest.Directories(t, fixtures, "src.hvil") {
		path := filepath.Join(fixtures, directory, "src.hvil")
		source, err := os.ReadFile(path)
		require.NoError(t, err)
		test(t, path, source)
	}
}

func TestInspect_sameResult(t *testing.T) {
	eachFixture(t, func(t *testing.T, path string, source []byte) {
		events := 0
		want, wantErr := hvilvm.Compile(path, source)
		got, gotErr := hvilvm.Inspect(path, source, func(inspect.Event) { events++ })

		require.Equal(t, want, got, path)
		require.Equal(t, wantErr, gotErr, path)
		require.NotZero(t, events, path)
	})
}

// TestAssembly assembles the printed form of each program.
func TestAssembly(t *testing.T) {
	eachFixture(t, func(t *testing.T, path string, source []byte) {
		want, wantErr := hvilvm.Compile(path, source)
		program, err := hvilvm.Assembly(path, source)
		require.Equal(t, wantErr, err, path)

		if err != nil {
			return
		}

		got, err := assembly.Assemble(path, []byte(assembly.Print(program)))
		require.NoError(t, err, path)
		require.Equal(t, want.Instructions, got.Instructions, path)
		require.Equal(t, want.StaticData, got.StaticData, path)
	})
}

func run(t *testing.T, program *bytecode.P) string {
	t.Helper()

	stdout := &bytes.Buffer{}
	require.NoError(t, virtualmachine.New(1024*1024, nil, stdout, io.Discard).Execute(program))

	return stdout.String()
}

var noSpan = lean.None[build.SourceSpan]()

func list[T any](items ...T) lean.List[T] { return lean.ListFromSlice(items) }

// program builds a main function in the way in which another compiler would do it.
func program(variable ast.Type, instructions ...ast.Instruction) ast.Program {
	block := ast.MakeBlock(noSpan, "entry", list(instructions...), ast.MakeReturn(noSpan))
	main := ast.MakeFunction(noSpan, "main", list[ast.Variable](), list(ast.MakeVariable(noSpan, "a name with spaces", variable)), list(block))

	return ast.MakeProgram(noSpan, list[ast.Global](), list(main))
}

func TestCompileAST(t *testing.T) {
	scalar := ast.MakeScalarType(noSpan, 2)
	variable := ast.MakeVariableRead(noSpan, "a name with spaces", list[uint64]())
	register := ast.MakeRegisterRead(noSpan, "a.b")
	define := func(target ast.Write, operation ast.Operation) ast.Instruction {
		return ast.MakeInstruction(noSpan, lean.Some(target), operation)
	}

	compiled, err := hvilvm.CompileAST(program(scalar,
		define(ast.MakeVariableWrite(noSpan, "a name with spaces", list[uint64]()), ast.MakeLiteral(noSpan, 600)),
		define(ast.MakeRegisterWrite(noSpan, "a.b", scalar), ast.MakeAluAddU(noSpan, variable, variable)),
		ast.MakeInstruction(noSpan, lean.None[ast.Write](), ast.MakeDebugDump(noSpan, register)),
	), build.NewSource("generated", nil))
	require.NoError(t, err)
	assert.Equal(t, "generated:0:0 register content: 1200\n", run(t, compiled))
}

func TestCompileAST_invalid(t *testing.T) {
	scalar := ast.MakeScalarType(noSpan, 1)
	dump := func(read ast.Read) ast.Instruction {
		return ast.MakeInstruction(noSpan, lean.None[ast.Write](), ast.MakeDebugDump(noSpan, read))
	}

	for message, invalid := range map[string]ast.Program{
		"no main function defined":    ast.MakeProgram(noSpan, list[ast.Global](), list[ast.Function]()),
		"void cannot be declared":     program(ast.MakeVoidType(noSpan)),
		"invalid scalar size: 0 byte": program(ast.MakeScalarType(noSpan, 0)),
		"invalid scalar size: 5 byte": program(ast.MakeCompositeType(noSpan, list(ast.MakeScalarType(noSpan, 5)))),
		"unresolved name \"x\"":       program(scalar, dump(ast.MakeRegisterRead(noSpan, "x"))),
		"1 byte has no fields":        program(scalar, dump(ast.MakeVariableRead(noSpan, "a name with spaces", list(uint64(0))))),
	} {
		_, err := hvilvm.CompileAST(invalid, build.NewSource("generated", nil))
		require.ErrorContains(t, err, "generated: ")
		require.ErrorContains(t, err, message)
	}
}

// bytesType returns a composite type with the given size, which must be a multiple of 8.
func bytesType(size int) string {
	return "{ " + strings.TrimSuffix(strings.Repeat("ref, ", size/8), ", ") + " }"
}

func compile(source string) (*bytecode.P, error) { return hvilvm.Compile("src.hvil", []byte(source)) }

func TestCompile_offsetOfVariable(t *testing.T) {
	// The first 16 bytes of a frame are reserved.
	source := func(filler string) string {
		return "func main() {\n  declare (big : " + bytesType(65512) + filler + ",\n    x : 2 byte);\n" +
			"  block entry {\n    x = 513;\n    debug.dump(x);\n  } return;\n}\n"
	}

	compiled, err := compile(source(", a : 4 byte, b : 2 byte, c : byte"))
	require.NoError(t, err)
	assert.Equal(t, "src.hvil:6:11 register content: 513\n", run(t, compiled))

	_, err = compile(source(", a : 8 byte"))
	require.EqualError(t, err, "src.hvil:3:5: frames: variable x is at offset 65536 of its frame, but the limit is 65535")
}

func TestCompile_offsetOfGlobal(t *testing.T) {
	source := func(filler string) string {
		return "declare (big : " + bytesType(65528) + filler + ",\n  x : 2 byte = 513, y : 1 byte = 7);\n" +
			"func main() {\n  block entry {\n    debug.dump(x);\n  } return;\n}\n"
	}

	_, err := compile(source(", a : 8 byte"))
	require.EqualError(t, err, "src.hvil:2:3: frames: global x is at offset 65536 of the static data, but the limit is 65535")

	compiled, err := compile(source(", a : 4 byte"))
	require.NoError(t, err)
	assert.Equal(t, "src.hvil:5:11 register content: 513\n", run(t, compiled))
}

// TestCompile_farFields uses addresses that no instruction can contain, in variables that start below the limit.
func TestCompile_farFields(t *testing.T) {
	big := bytesType(72000)
	source := "declare (g : " + big + ");\n" +
		"func main() {\n  declare (x : " + big + ");\n  block entry {\n" +
		"    x[8999] = 1;\n    g[8999] = 2;\n    debug.dump(x[8999]);\n    debug.dump(g[8999]);\n" +
		"    $p : ref = mem.ptr(x[8998]);\n    $one : 8 byte = 1;\n" +
		"    $q : ref = mem.element_ptr($p, ref, $one);\n    $v : 8 byte = mem.load($q);\n    debug.dump($v);\n  } return;\n}\n"

	compiled, err := compile(source)
	require.NoError(t, err)
	assert.Equal(t, "src.hvil:7:11 register content: 1\nsrc.hvil:8:11 register content: 2\nsrc.hvil:13:11 register content: 1\n", run(t, compiled))
}

func TestCompile_frameSize(t *testing.T) {
	source := func(filler, body string) string {
		return "func main() {\n  declare (big : " + bytesType(65512) + filler + ");\n  block entry {\n" + body + "  } return;\n}\n" +
			"func f(a : 8 byte, b : " + bytesType(1600) + ", c : 2 byte) {\n  block entry { debug.dump(a); debug.dump(b[199]); debug.dump(c); } return;\n}\n"
	}
	// The arguments are beyond the largest offset that an instruction can contain.
	call := "    a = 7;\n    big[0] = 1;\n    big[199] = 200;\n    $p : ref = mem.ptr(big);\n    call.local.g($p);\n"
	g := "func g(p : ref) {\n  declare (n : 8 byte, b : " + bytesType(1600) + ", fill : " + bytesType(63888) + ");\n" +
		"  block entry {\n    n = 9;\n    b[199] = 200;\n    $c : 2 byte = 513;\n    call.local.f(n, b, $c);\n    debug.dump($c);\n  } return;\n}\n"

	compiled, err := compile(source(", a : 4 byte, b : 2 byte, c : byte", call) + g)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(run(t, compiled)), "\n")
	require.Len(t, lines, 4)

	for i, value := range []string{"9", "200", "513", "513"} {
		assert.True(t, strings.HasSuffix(lines[i], ": "+value), lines[i])
	}

	_, err = compile(source(", a : 8 byte", call) + g)
	require.EqualError(t, err, "src.hvil:1:1: frames: function main makes calls and has a frame of 65536 bytes, but the limit is 65535")

	_, err = compile(source(", a : 8 byte", ""))
	require.NoError(t, err, "without calls, the size of a frame has no limit")
}

func TestCompile_offsetOfSpilledRegister(t *testing.T) {
	source := func(size int) string {
		body := &strings.Builder{}
		for i := range 9 {
			fmt.Fprintf(body, "    $r%d : 8 byte = %d;\n", i, i)
		}

		for i := range 9 {
			fmt.Fprintf(body, "    debug.dump($r%d);\n", i)
		}

		return "func main() {\n  declare (big : " + bytesType(size) + ");\n  block entry {\n" + body.String() + "  } return;\n}\n"
	}

	compiled, err := compile(source(65512))
	require.NoError(t, err)
	assert.Equal(t, 9, strings.Count(run(t, compiled), "\n"))

	_, err = compile(source(65520))
	require.EqualError(t, err, "src.hvil:3:3: frames: block entry keeps a register at offset 65536 of its frame, but the limit is 65535")
}

func TestCompile_jumpDistance(t *testing.T) {
	// Each dump is one word, and the jump itself is another.
	source := func(words int) string {
		return "func main() {\n  block entry {\n    $x : 1 byte = 1;\n  } goto last;\n  block middle {\n    $y : 1 byte = 2;\n" +
			strings.Repeat("    debug.dump($y);\n", words) + "  } goto last;\n  block last {} return;\n}\n"
	}

	compiled, err := compile(source(32764))
	require.NoError(t, err)
	assert.Empty(t, run(t, compiled))

	_, err = compile(source(32765))
	require.EqualError(t, err, "src.hvil:4:5: encoding: jump of 32768 words is out of range, the limits are -32768 and 32767")
}

// TestCompile_mainIsFar checks that the program can start main at any distance.
func TestCompile_mainIsFar(t *testing.T) {
	compiled, err := compile("func first() {\n  block entry {\n    $x : 1 byte = 1;\n" + strings.Repeat("    debug.dump($x);\n", 40000) +
		"  } return;\n}\nfunc main() {\n  block entry {\n    $x : 1 byte = 5;\n    debug.dump($x);\n  } return;\n}\n")
	require.NoError(t, err)
	assert.Equal(t, "src.hvil:40009:11 register content: 5\n", run(t, compiled))
}

func BenchmarkCompile(b *testing.B) {
	for _, lines := range []int{100, 1000, 10000} {
		source := []byte("func main() {\n  declare (x : 8 byte);\n  block entry {\n" + strings.Repeat("    x = alu.add_u(x, x);\n", lines) + "  } return;\n}\n")

		b.Run(fmt.Sprint(lines), func(b *testing.B) {
			for b.Loop() {
				_, err := hvilvm.Compile("src.hvil", source)
				require.NoError(b, err)
			}
		})
	}
}
