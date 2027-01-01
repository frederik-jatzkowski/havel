package hvslvm_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm"
	"github.com/frederik-jatzkowski/havel/internal/compiler/hvslvm"
	"github.com/frederik-jatzkowski/havel/internal/hvil/print"
	"github.com/frederik-jatzkowski/havel/internal/hviltest"
)

const fixtures = "../../../pkg/hvsl/testdata"

func TestCompile(t *testing.T) {
	hviltest.RunHVSL(t, fixtures, "src.hvsl", hvslvm.Compile)
}

// TestCompile_examples compiles the complete programs in the specification.
func TestCompile_examples(t *testing.T) {
	specification, err := os.ReadFile("../../../pkg/hvsl/SPEC.md")
	require.NoError(t, err)

	programs := 0

	for _, block := range regexp.MustCompile("(?s)```hvsl\r?\n(.*?)```").FindAllSubmatch(specification, -1) {
		if !bytes.Contains(block[1], []byte("func main()")) {
			continue
		}

		programs++
		_, err := hvslvm.Compile("src.hvsl", block[1])
		require.NoError(t, err, string(block[1]))
	}

	require.NotZero(t, programs)
}

// TestCompile_frameSize exceeds a limit of the backend, which has to report the position in HVSL.
func TestCompile_frameSize(t *testing.T) {
	source := &strings.Builder{}
	source.WriteString("type S0 struct { a u64, b u64 }\n")

	for i := range 12 {
		fmt.Fprintf(source, "type S%d struct { a S%d, b S%d }\n", i+1, i, i)
	}

	source.WriteString("func main() {\n    let big S12;\n    let x u8;\n    debug.dump(x);\n}\n")

	_, err := hvslvm.Compile("src.hvsl", []byte(source.String()))
	require.ErrorContains(t, err, "src.hvsl:16:5: frames: ")
}

func eachFixture(t *testing.T, test func(t *testing.T, path string, source []byte)) {
	t.Helper()

	for _, directory := range hviltest.Directories(t, fixtures, "src.hvsl") {
		path := filepath.Join(fixtures, directory, "src.hvsl")
		source, err := os.ReadFile(path)
		require.NoError(t, err)
		test(t, path, source)
	}
}

func TestInspect_sameResult(t *testing.T) {
	eachFixture(t, func(t *testing.T, path string, source []byte) {
		events := 0
		want, wantErr := hvslvm.Compile(path, source)
		got, gotErr := hvslvm.Inspect(path, source, func(inspect.Event) { events++ })

		require.Equal(t, want, got, path)
		require.Equal(t, wantErr, gotErr, path)
		require.NotZero(t, events, path)
	})
}

// TestHVIL_Assembly compiles the printed HVIL and the printed assembly of each program.
func TestHVIL_Assembly(t *testing.T) {
	eachFixture(t, func(t *testing.T, path string, source []byte) {
		want, wantErr := hvslvm.Compile(path, source)
		program, err := hvslvm.HVIL(path, source)
		require.Equal(t, wantErr, err, path)

		code, err := hvslvm.Assembly(path, source)
		require.Equal(t, wantErr, err, path)

		if err != nil {
			return
		}

		fromHVIL, err := hvilvm.Compile(path, []byte(print.Program(program)))
		require.NoError(t, err, path)
		require.Equal(t, want.Instructions, fromHVIL.Instructions, path)

		fromAssembly, err := assembly.Assemble(path, []byte(assembly.Print(code)))
		require.NoError(t, err, path)
		require.Equal(t, want.Instructions, fromAssembly.Instructions, path)
	})
}
