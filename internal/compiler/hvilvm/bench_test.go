package hvilvm_test

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/internal/compiler/hvilvm"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine"
)

func BenchmarkCollatz(b *testing.B) {
	b.Run("go", func(b *testing.B) {
		for b.Loop() {
			collatz(214)
		}
	})
	b.Run("vm", func(b *testing.B) { execute(b, fixtures+"/complex/collatz/src_bench.hvil") })
}

func BenchmarkFibonacci(b *testing.B) {
	b.Run("go", func(b *testing.B) {
		for b.Loop() {
			fibonacci(93)
		}
	})
	b.Run("vm", func(b *testing.B) { execute(b, fixtures+"/complex/fibonacci/src.hvil") })
}

// execute measures only the VM and not the compiler.
func execute(b *testing.B, path string) {
	b.Helper()

	source, err := os.ReadFile(path)
	require.NoError(b, err)
	program, err := hvilvm.Compile(path, source)
	require.NoError(b, err)

	vm := virtualmachine.New(1024*1024, &bytes.Buffer{}, io.Discard, io.Discard)

	for b.Loop() {
		require.NoError(b, vm.Execute(program))
	}
}

func collatz(n uint64) uint64 {
	if n == 1 {
		return 1
	}

	if n%2 == 0 {
		return collatz(n/2) + 1
	}

	return collatz(3*n+1) + 1
}

func fibonacci(n uint64) uint64 {
	result, next := uint64(1), uint64(1)
	for range n - 1 {
		result, next = next, result+next
	}

	return result
}
