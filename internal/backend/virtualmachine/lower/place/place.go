// Package place says where the values of virtual registers are kept.
package place

import "github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"

// Place is a hardware register or, if there was none left, a slot of 8 bytes in the save area of the frame.
type Place struct {
	Spilled  bool
	Register bytecode.R
	Slot     uint64
}

// Save is a register whose value has to survive a call.
type Save struct {
	Register bytecode.R
	Slot     uint64
}

// SlotSize is the size of a slot in bytes.
const SlotSize = 8
