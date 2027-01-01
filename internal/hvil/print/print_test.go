package print_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend"
	"github.com/frederik-jatzkowski/havel/internal/hvil/print"
	"github.com/frederik-jatzkowski/havel/internal/hviltest"
)

// TestProgram prints each fixture and parses the result, which must print the same again.
func TestProgram(t *testing.T) {
	const fixtures = "../../../pkg/hvil/testdata"

	parsed := 0

	for _, directory := range hviltest.Directories(t, fixtures, "src.hvil") {
		source, err := os.ReadFile(filepath.Join(fixtures, directory, "src.hvil"))
		require.NoError(t, err)

		program := frontend.Run(build.Settings{}, lean.ByteArrayFromBytes(source))
		if program.IsErr() {
			continue
		}

		parsed++
		text := print.Program(program.Value().Get())
		again := frontend.Run(build.Settings{}, lean.ByteArrayFromBytes([]byte(text)))
		require.True(t, again.IsOk(), "%s:\n%s", directory, text)
		require.Equal(t, text, print.Program(again.Value().Get()), directory)
	}

	require.NotZero(t, parsed)
}
