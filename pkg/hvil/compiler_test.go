package hvil

import (
	"io"
	"testing"

	"github.com/frederik-jatzkowski/havel/internal/hviltest"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/assembly"
)

func TestCompiler_VirtualMachine(t *testing.T) {
	hviltest.Run(t, "./testdata", func(path string, source io.Reader) (*assembly.P, error, error) {
		program, err := NewCompiler().Compile(path, source)
		if err != nil {
			return nil, err, nil
		}
		output, err := program.GenerateVirtualMachineAssembly()
		return output, nil, err
	})
}
