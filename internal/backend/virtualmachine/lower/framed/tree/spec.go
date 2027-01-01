//go:build gosetta

package framedtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/backend/virtualmachine/lower/machine"
)

// Spec adds offsets in bytes: of a global in static data, of a variable in its frame, and of the save area for a block.
// For a function, it is the size of the frame, which is the offset of the next one.
func Spec() *gosetta.AttrTreeSpec[uint64] {
	f := gosetta.Attributes().TreeFactory[uint64]()

	return f.From(machine.Spec(), "Offset",
		f.On[machine.Global](),
		f.On[machine.Variable](),
		f.On[machine.Block](),
		f.On[machine.Function](),
	)
}
