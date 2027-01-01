package virtualmachine_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/stretchr/testify/require"

	backend "github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/assembly"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/allocated"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/machine"
	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvil/ir"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine"
)

// The interpreter in this file is so simple that it can judge the backend. It knows no hardware registers and no frames.

type interpreter struct {
	functions map[string]mir.Function
	// memory contains each variable as an allocation. Pointers have its index in the upper half.
	memory  [][]byte
	globals map[ir.Variable]uint64
	output  []string
}

type frame struct {
	variables map[ir.Variable]uint64
	registers map[string]uint64
}

func (in *interpreter) allocate(size uint64) uint64 {
	in.memory = append(in.memory, make([]byte, size))

	return uint64(len(in.memory)-1) << 32
}

func (in *interpreter) bytes(pointer, size uint64) []byte {
	return in.memory[pointer>>32][uint32(pointer) : uint32(pointer)+uint32(size)]
}

func (in *interpreter) load(pointer, size uint64) uint64 {
	var word [8]byte

	copy(word[:], in.bytes(pointer, size))

	return binary.LittleEndian.Uint64(word[:])
}

func (in *interpreter) store(pointer, size, value uint64) {
	var word [8]byte

	binary.LittleEndian.PutUint64(word[:], value)
	copy(in.bytes(pointer, size), word[:size])
}

func (f frame) address(v ir.Variable) uint64 {
	return f.variables[ir.Variable{Global: v.Global, Name: v.Name, Offset: 0}] + v.Offset
}

func (in *interpreter) call(name string, arguments [][]byte) {
	function := in.functions[name]
	f := frame{variables: maps.Clone(in.globals), registers: nil}

	for i, v := range append(function.Parameters.ToSlice(), function.Locals.ToSlice()...) {
		address := in.allocate(v.Size)
		f.variables[ir.Variable{Global: false, Name: v.Name, Offset: 0}] = address

		if i < len(arguments) {
			copy(in.bytes(address, v.Size), arguments[i])
		}
	}

	for next := "entry"; next != ""; {
		for _, block := range function.Blocks.ToSlice() {
			if block.Name == next {
				next = in.block(f, block)

				break
			}
		}
	}
}

func (in *interpreter) block(f frame, block mir.Block) string {
	f.registers = map[string]uint64{}
	for _, instruction := range block.Instructions.ToSlice() {
		in.instruction(f, instruction)
	}

	switch end := block.Terminator.Case().(type) {
	case mir.Goto:
		return end.Block
	case mir.If:
		if f.registers[end.Condition]&1 == 1 {
			return end.Then
		}

		return end.Else
	}

	return ""
}

func (in *interpreter) instruction(f frame, instruction mir.Instruction) {
	r := f.registers

	switch node := instruction.Case().(type) {
	case mir.Literal:
		r[node.Result] = node.Value
	case mir.Move:
		r[node.Result] = r[node.Register]
	case mir.Binary:
		r[node.Result] = calculate(node, r[node.Left], r[node.Right])
	case mir.Address:
		r[node.Result] = f.address(node.Variable)
	case mir.Load:
		r[node.Result] = in.load(r[node.Address], node.Size)
	case mir.Store:
		in.store(r[node.Address], node.Size, r[node.Register])
	case mir.Copy:
		copy(in.bytes(r[node.Destination], r[node.Bytes]), bytes.Clone(in.bytes(r[node.Source], r[node.Bytes])))
	case mir.Dump:
		in.output = append(in.output, fmt.Sprint(r[node.Register]))
	case mir.Call:
		var arguments [][]byte

		for _, argument := range node.Arguments.ToSlice() {
			switch a := argument.Case().(type) {
			case mir.RegisterArgument:
				word := binary.LittleEndian.AppendUint64(nil, r[a.Register])
				arguments = append(arguments, word[:a.Size])
			case mir.VariableArgument:
				arguments = append(arguments, bytes.Clone(in.bytes(f.address(a.Variable), a.Size)))
			}
		}

		callee, _ := node.Callee.Case().(mir.DirectCallee)
		in.call(callee.Function, arguments)
	default:
		panic(fmt.Sprintf("the interpreter does not know %T", node))
	}
}

func calculate(node mir.Binary, left, right uint64) uint64 {
	mask := ^uint64(0) >> (64 - 8*node.Size)

	switch node.Operator {
	case ir.Add:
		return (left + right) & mask
	case ir.Sub:
		return (left - right) & mask
	case ir.Mul:
		return (left * right) & mask
	case ir.Equal:
		return boolean(left == right)
	case ir.LessThan:
		return boolean(left < right)
	}

	panic("unknown operator " + string(node.Operator))
}

func boolean(b bool) uint64 {
	if b {
		return 1
	}

	return 0
}

var noSpan = lean.None[build.SourceSpan]()

const (
	localCount = 4
	structSize = 24
)

// generator writes random blocks. Registers contain numbers of 8 bytes, so that no pointers reach the output.
type generator struct {
	*rand.Rand
	code   []mir.Instruction
	values []string
	next   int
	// recent is the number of latest registers that an operand is chosen from. A large one keeps many registers alive.
	recent int
}

func (g *generator) fresh() string {
	g.next++

	return fmt.Sprintf("r%d", g.next)
}

func (g *generator) add(instruction mir.Instruction) { g.code = append(g.code, instruction) }

func (g *generator) value() string {
	return g.values[len(g.values)-1-g.IntN(min(g.recent, len(g.values)))]
}

func (g *generator) define(instruction func(result string) mir.Instruction) {
	result := g.fresh()
	g.add(instruction(result))
	g.values = append(g.values, result)
}

func (g *generator) literal() {
	g.define(func(result string) mir.Instruction { return mir.MakeLiteral(noSpan, result, 8, g.Uint64()>>g.IntN(64)) })
}

func (g *generator) address() string {
	address := g.fresh()
	place := ir.Variable{Global: false, Name: fmt.Sprintf("v%d", g.IntN(localCount)), Offset: 0}

	if g.IntN(3) == 0 {
		place = ir.Variable{Global: g.IntN(2) == 0, Name: "s", Offset: uint64(8 * g.IntN(3))}
	}

	g.add(mir.MakeAddress(noSpan, address, place))

	return address
}

func (g *generator) instruction(callees []string) {
	operators := []ir.Operator{ir.Add, ir.Sub, ir.Mul, ir.Equal, ir.LessThan}

	switch choice := g.IntN(20); {
	case choice < 4:
		g.literal()
	case choice < 10:
		left, right := g.value(), g.value()
		g.define(func(result string) mir.Instruction {
			return mir.MakeBinary(noSpan, result, operators[g.IntN(len(operators))], 8, left, right)
		})
	case choice < 11:
		value := g.value()
		g.define(func(result string) mir.Instruction { return mir.MakeMove(noSpan, result, value) })
	case choice < 13:
		address := g.address()
		g.define(func(result string) mir.Instruction { return mir.MakeLoad(noSpan, result, 8, address) })
	case choice < 15:
		value := g.value()
		g.add(mir.MakeStore(noSpan, 8, g.address(), value))
	case choice < 16:
		destination, source, size := g.fresh(), g.fresh(), g.fresh()
		g.add(mir.MakeAddress(noSpan, destination, ir.Variable{Global: g.IntN(2) == 0, Name: "s", Offset: 0}))
		g.add(mir.MakeAddress(noSpan, source, ir.Variable{Global: g.IntN(2) == 0, Name: "s", Offset: 0}))
		g.add(mir.MakeLiteral(noSpan, size, 8, structSize))
		g.add(mir.MakeCopy(noSpan, destination, source, size))
	case choice < 18 && len(callees) > 0:
		struc := ir.Variable{Global: g.IntN(2) == 0, Name: "s", Offset: 0}
		g.add(mir.MakeCall(noSpan, mir.MakeDirectCallee(callees[g.IntN(len(callees))]), lean.ListFromSlice([]mir.Argument{
			mir.MakeRegisterArgument(g.value(), 8),
			mir.MakeVariableArgument(struc, structSize),
			mir.MakeVariableArgument(ir.Variable{Global: false, Name: "v0", Offset: 0}, 8),
		})))
	default:
		g.add(mir.MakeDump(noSpan, g.value()))
	}
}

func (g *generator) block(name string, length int, callees []string, next ...string) mir.Block {
	g.code, g.values = nil, nil
	g.literal()

	for range length {
		g.instruction(callees)
	}

	end := mir.MakeReturn(noSpan)
	if len(next) == 2 {
		end = mir.MakeIf(noSpan, g.value(), next[0], next[1])
	}

	return mir.MakeBlock(noSpan, name, lean.ListFromSlice(g.code), end)
}

func (g *generator) function(name string, length int, callees []string) mir.Function {
	variable := func(name string, size uint64) mir.Variable { return mir.MakeVariable(noSpan, name, size) }
	parameters, locals := []mir.Variable{variable("v0", 8), variable("s", structSize), variable("v1", 8)}, []mir.Variable{variable("v2", 8), variable("v3", 8)}

	if name == "main" {
		parameters, locals = nil, append(parameters, locals...)
	}

	// The VM does not clear locals, in contrast to the interpreter.
	g.code = nil
	zero := g.fresh()
	g.add(mir.MakeLiteral(noSpan, zero, 8, 0))

	for _, local := range locals {
		for offset := uint64(0); offset < local.Size; offset += 8 {
			address := g.fresh()
			g.add(mir.MakeAddress(noSpan, address, ir.Variable{Global: false, Name: local.Name, Offset: offset}))
			g.add(mir.MakeStore(noSpan, 8, address, zero))
		}
	}

	entry := mir.MakeBlock(noSpan, "entry", lean.ListFromSlice(g.code), mir.MakeGoto(noSpan, "first"))

	return mir.MakeFunction(noSpan, name, lean.ListFromSlice(parameters), lean.ListFromSlice(locals), lean.ListFromSlice([]mir.Block{
		entry,
		g.block("first", length, callees, "left", "right"),
		g.block("left", length/2, callees),
		g.block("right", length/2, callees),
	}))
}

// TestRun_random compares random programs with the interpreter, with few and with many registers in use.
func TestRun_random(t *testing.T) {
	spills, saves := 0, 0

	for seed := range uint64(600) {
		g := &generator{Rand: rand.New(rand.NewPCG(seed, 0)), code: nil, values: nil, next: 0, recent: []int{2, 6, 12, 1000}[seed%4]}
		length := 5 + g.IntN(60)
		functions := []mir.Function{
			g.function("leaf", length, nil),
			g.function("middle", length, []string{"leaf"}),
			g.function("main", length, []string{"leaf", "middle"}),
		}
		program := mir.MakeProgram(
			lean.ListFromSlice([]mir.Global{mir.MakeGlobal(noSpan, "s", structSize, lean.None[mir.Constant]())}), lean.ListFromSlice(functions))

		in := &interpreter{functions: map[string]mir.Function{}, memory: nil, globals: nil, output: nil}
		for _, function := range functions {
			in.functions[function.Name] = function
		}

		expected := interpret(in)

		compiled, err := assembly.Finish(backend.Run(build.Settings{}, program), build.NewSource("random", nil))
		require.NoError(t, err, "seed %d", seed)

		stdout := &bytes.Buffer{}
		require.NoError(t, virtualmachine.New(1024*1024, nil, stdout, io.Discard).Execute(compiled), "seed %d", seed)
		require.Equal(t, expected, strings.ReplaceAll(stdout.String(), "random:0:0 register content: ", ""), "seed %d", seed)

		spilled, saved := countPlaces(t, program)
		spills, saves = spills+spilled, saves+saved
	}

	require.Greater(t, spills, 1000, "the programs need too few registers")
	require.Greater(t, saves, 1000, "too few registers live across calls")
}

func interpret(in *interpreter) string {
	global := in.allocate(structSize)
	in.globals = map[ir.Variable]uint64{{Global: true, Name: "s", Offset: 0}: global}
	in.call("main", nil)

	return strings.Join(append(in.output, ""), "\n")
}

// countPlaces counts the spilled results and the registers that calls save.
func countPlaces(t *testing.T, program mir.Program) (spilled, saved int) {
	t.Helper()

	result := allocated.Run(program)
	require.True(t, result.IsOk())

	for _, function := range result.Value().Get().Functions.ToSlice() {
		for _, block := range function.Blocks.ToSlice() {
			for _, instruction := range block.Instructions.ToSlice() {
				switch node := instruction.Case().(type) {
				case machine.Binary:
					if node.Result.Spilled {
						spilled++
					}
				case machine.Call:
					saved += len(node.Saved.ToSlice())
				}
			}
		}
	}

	return spilled, saved
}
