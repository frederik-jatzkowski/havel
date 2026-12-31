package virtualmachine

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

func word(op bytecode.OP, operands ...byte) bytecode.I {
	data := [4]byte{byte(op)}
	copy(data[1:], operands)

	return bytecode.I(binary.LittleEndian.Uint32(data[:]))
}

func execute(code ...bytecode.I) (vm *VM, stdout, stderr string, err error) {
	var out, errOut bytes.Buffer
	vm = New(1024, nil, &out, &errOut)
	err = vm.Execute(&bytecode.P{
		Instructions: code,
		Positions:    make([]lexer.Position, len(code)),
		StaticData:   make([]byte, 16),
	})

	return vm, out.String(), errOut.String(), err
}

func TestVM_unknownOpcode(t *testing.T) {
	_, stdout, stderr, err := execute(word(bytecode.OPUnknown))
	require.ErrorContains(t, err, "invalid opcode")
	assert.Contains(t, stdout, "invalid opcode")
	assert.Equal(t, stdout, stderr)
}

func TestVM_pcOutsideProgram(t *testing.T) {
	_, _, _, err := execute(word(bytecode.OPJumpRelative, 0, 0xff, 0xff))
	require.ErrorContains(t, err, "index out of range")
}

func TestVM_exitCode(t *testing.T) {
	vm, _, _, err := execute(word(bytecode.OPLit8, 2, 7), word(bytecode.OPExit, 2))
	require.NoError(t, err)
	assert.Equal(t, 7, vm.ExitCode())
}

func TestVM_freeOfStaticDataAndStack(t *testing.T) {
	for _, op := range []bytecode.OP{bytecode.OPStaticPtr, bytecode.OPStackPtr} {
		_, _, _, err := execute(word(op, 2), word(bytecode.OPFree, 2))
		require.ErrorContains(t, err, "invalid free")
	}
}

func TestVM_copyUsesTheWholeSize(t *testing.T) {
	// The low 32 bits of the size are 0.
	_, _, _, err := execute(
		word(bytecode.OPStaticPtr, 2), word(bytecode.OPLit64, 3), 0, 1,
		word(bytecode.OPCopy, 2, 2, 3), word(bytecode.OPExit, 2),
	)
	require.ErrorContains(t, err, "out of range")
}

func TestVM_allocationLimit(t *testing.T) {
	_, _, _, err := execute(word(bytecode.OPLit64, 3), 0xffffffff, 0xffffffff, word(bytecode.OPAlloc, 2, 3))
	require.ErrorContains(t, err, "out of memory")
}

func TestHeap_limit(t *testing.T) {
	heap := &Heap{data: make([][]byte, 2)}
	heap.used = maxHeapSize - 2*allocationOverhead

	ptr := heap.Alloc(allocationOverhead)
	assert.Panics(t, func() { heap.Alloc(0) })

	heap.Free(ptr)
	assert.NotPanics(t, func() { heap.Alloc(0) })
}
