package compiler_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const internal = "github.com/frederik-jatzkowski/havel/internal/"

// imports returns the packages of this module that the files below a directory import, including specs.
func imports(t *testing.T, directory string) map[string]string {
	t.Helper()

	found := map[string]string{}

	require.NoError(t, filepath.WalkDir(directory, func(path string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".go" {
			return err
		}

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		require.NoError(t, err)

		for _, spec := range file.Imports {
			if name, ok := strings.CutPrefix(strings.Trim(spec.Path.Value, `"`), internal); ok {
				found[name] = path
			}
		}

		return nil
	}))
	require.NotEmpty(t, found)

	return found
}

// TestImports checks that each language knows only the one below it, and only the representation where the two meet.
func TestImports(t *testing.T) {
	forbid := func(directory string, prefixes ...string) {
		for name, path := range imports(t, directory) {
			for _, prefix := range prefixes {
				assert.False(t, strings.HasPrefix(name, prefix), "%s imports %s", path, name)
			}
		}
	}

	forbid("../hvsl", "backend", "compiler")
	forbid("../hvil", "backend", "compiler", "hvsl")
	forbid("../backend", "compiler", "hvsl")

	for name, path := range imports(t, "../hvsl") {
		if strings.HasPrefix(name, "hvil/") {
			assert.Contains(t, []string{"hvil/ast", "hvil/types"}, name, path)
		}
	}

	for name, path := range imports(t, "../backend") {
		if strings.HasPrefix(name, "hvil/") {
			assert.Contains(t, []string{"hvil/mir", "hvil/ir"}, name, path)
		}
	}
}
