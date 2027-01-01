package layout

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/framed/model"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/machine"
	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/place"
	"github.com/frederik-jatzkowski/havel/internal/build"
)

const (
	// Header is the size of the return address and the saved stack pointer at the start of a frame.
	Header = 16
	// Limit is the largest offset and frame size that fits in an instruction.
	Limit = 65535
)

// State contains the next free offsets. SaveArea is the size that the largest block so far needs.
type State struct {
	Static   uint64
	Frame    uint64
	SaveArea uint64
}

type Step struct {
	Attribute uint64
	State     State
}

type result = lean.Result[Step, build.Diagnostics]

func Start(_ machine.Program) State { return State{Static: 0, Frame: Header, SaveArea: 0} }

func Global(s State, node framedmodel.Global) result {
	if s.Static > Limit {
		return failure("global "+node.Name+" is at offset "+number(s.Static)+" of the static data", node.Span)
	}

	return ok(s.Static, State{Static: s.Static + node.Size, Frame: s.Frame, SaveArea: s.SaveArea})
}

func Variable(s State, node framedmodel.Variable) result {
	if s.Frame > Limit {
		return failure("variable "+node.Name+" is at offset "+number(s.Frame)+" of its frame", node.Span)
	}

	return ok(s.Frame, State{Static: s.Static, Frame: s.Frame + node.Size, SaveArea: s.SaveArea})
}

// Block runs after all variables of its function. All blocks use the same save area.
func Block(s State, node framedmodel.Block) result {
	size := node.Slots * place.SlotSize
	if node.Slots > 0 && s.Frame+size-place.SlotSize > Limit {
		return failure("block "+node.Name+" keeps a register at offset "+number(s.Frame+size-place.SlotSize)+" of its frame", node.Span)
	}

	return ok(s.Frame, State{Static: s.Static, Frame: s.Frame, SaveArea: max(s.SaveArea, size)})
}

// Function runs after everything in it, so the next function starts with a new frame.
func Function(s State, node framedmodel.Function) result {
	size := s.Frame + s.SaveArea
	if size > Limit && lean.FoldList(node.Blocks, false, orCalls) {
		return failure("function "+node.Name+" makes calls and has a frame of "+number(size)+" bytes", node.Span)
	}

	return ok(size, State{Static: s.Static, Frame: Header, SaveArea: 0})
}

func orCalls(next framedmodel.Block, found bool) bool {
	return found || lean.FoldList(next.Instructions, false, orCall)
}

func orCall(next framedmodel.Instruction, found bool) bool {
	_, ok := next.Case().(framedmodel.Call)

	return found || ok
}

func ok(offset uint64, next State) result {
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: offset, State: next})
}

func failure(message string, span lean.Option[build.SourceSpan]) result {
	return lean.Err[Step](build.Failure("frames", "frames.limit", message+", but the limit is "+number(Limit), span))
}

func number(n uint64) string { return strconv.FormatUint(n, 10) }
