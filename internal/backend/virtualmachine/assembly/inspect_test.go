package assembly_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
)

func TestInspect_sameResult(t *testing.T) {
	programs := 0

	require.NoError(t, filepath.WalkDir("testdata", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".hasm" {
			return err
		}

		source, err := os.ReadFile(path)
		require.NoError(t, err)

		events := 0
		want, wantErr := assembly.Assemble(path, source)
		got, gotErr := assembly.Inspect(path, source, func(inspect.Event) { events++ })

		require.Equal(t, want, got, path)
		require.Equal(t, wantErr, gotErr, path)
		require.NotZero(t, events)

		programs++

		return nil
	}))
	require.NotZero(t, programs)
}
