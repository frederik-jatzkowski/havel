package allocatedmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/place"
	"github.com/frederik-jatzkowski/havel/internal/hvil/mir"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

// The general purpose registers of the calling convention.
const (
	firstRegister bytecode.R = 16
	registerCount            = 8
)

// interval is the life of a virtual register, from its definition to its last use. Both are positions in the block.
type interval struct {
	First, Last int
	Place       place.Place
	// NeedsSlot is set for registers that are spilled or that have to survive a call.
	NeedsSlot bool
}

// allocation contains the places of all virtual registers of a block.
type allocation struct {
	intervals []*interval
	byName    map[string]*interval
	slots     uint64
}

// allocate runs a linear scan over a block. This is enough, because virtual registers don't leave their block.
func allocate(block mir.Block) allocation {
	a := allocation{intervals: nil, byName: map[string]*interval{}, slots: 0}
	code := block.Instructions.ToSlice()

	for position, instruction := range code {
		for _, register := range used(instruction) {
			a.byName[register].Last = position
		}

		if register := defined(instruction); register != "" {
			next := &interval{First: position, Last: position}
			a.intervals, a.byName[register] = append(a.intervals, next), next
		}
	}

	if branch, ok := block.Terminator.Case().(mir.If); ok {
		a.byName[branch.Condition].Last = len(code)
	}

	a.assignRegisters()

	for position, instruction := range code {
		if _, ok := instruction.Case().(mir.Call); ok {
			for _, i := range a.across(position) {
				i.NeedsSlot = true
			}
		}
	}

	a.assignSlots()

	return a
}

func (a *allocation) assignRegisters() {
	var active [registerCount]*interval

	for _, next := range a.intervals {
		chosen := 0

		for register, current := range active {
			// An instruction reads its operands before it writes its result, so both can use the same register.
			if current == nil || current.Last <= next.First {
				chosen = register

				break
			}

			if current.Last > active[chosen].Last {
				chosen = register
			}
		}

		if current := active[chosen]; current != nil && current.Last > next.First {
			// All registers are in use. The one that is used last makes room.
			if next.Last >= current.Last {
				next.spill()

				continue
			}

			current.spill()
		}

		next.Place = place.Place{Spilled: false, Register: firstRegister + bytecode.R(chosen), Slot: 0}
		active[chosen] = next
	}
}

func (i *interval) spill() {
	i.Place, i.NeedsSlot = place.Place{Spilled: true, Register: 0, Slot: 0}, true
}

// assignSlots shares slots between values that are not needed at the same time.
func (a *allocation) assignSlots() {
	var ends []int

	for _, next := range a.intervals {
		if !next.NeedsSlot {
			continue
		}

		slot := 0
		for slot < len(ends) && ends[slot] > next.First {
			slot++
		}

		if slot == len(ends) {
			ends = append(ends, 0)
		}

		ends[slot], next.Place.Slot = next.Last, uint64(slot)
	}

	a.slots = uint64(len(ends))
}

// across returns the hardware registers that are defined before a position and still needed after it.
func (a *allocation) across(position int) []*interval {
	var found []*interval

	for _, i := range a.intervals {
		if !i.Place.Spilled && i.First < position && position < i.Last {
			found = append(found, i)
		}
	}

	return found
}

func (a *allocation) saved(position int) lean.List[place.Save] {
	var saves []place.Save
	for _, i := range a.across(position) {
		saves = append(saves, place.Save{Register: i.Place.Register, Slot: i.Place.Slot})
	}

	return lean.ListFromSlice(saves)
}

func (a *allocation) of(register string) place.Place { return a.byName[register].Place }
