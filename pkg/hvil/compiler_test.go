package hvil

import (
	"bytes"
	"testing"

	"github.com/frederik-jatzkowski/havel/internal/hviltest"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

func TestCompiler_VirtualMachine(t *testing.T) {
	hviltest.Run(t, "./testdata", "src.hvil", func(path string, source []byte) (*bytecode.P, error) {
		program, err := NewCompiler().Compile(path, bytes.NewReader(source))
		if err != nil {
			return nil, err
		}

		output, err := program.GenerateVirtualMachineAssembly()
		if err != nil {
			return nil, err
		}

		return output.Assemble()
	})
}
