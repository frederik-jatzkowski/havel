// Package types describes the types of HVIL as plain values, which don't depend on a tree.
//
//golean:generate:enum Type { VoidType default, ScalarType, RefType, FunctionType, CompositeType }
package types

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

// VoidType is the type of instructions without a result.
type VoidType struct{}

// ScalarType is an unsigned integer of 1, 2, 4 or 8 bytes.
type ScalarType struct{ Size uint64 }

type RefType struct{}

type FunctionType struct{ Parameters lean.List[Type] }

type CompositeType struct{ Fields lean.List[Type] }

// Byte is the type of conditions and of the results of comparisons.
func Byte() Type { return Scalar(1) }

// Index is the type that counts elements and bytes.
func Index() Type { return Scalar(8) }

func Scalar(size uint64) Type { return NewTypeScalarType(ScalarType{Size: size}) }

func Pointer() Type { return NewTypeRefType(RefType{}) }

func Size(t Type) uint64 {
	switch node := t.Case().(type) {
	case VoidType:
		return 0
	case ScalarType:
		return node.Size
	case CompositeType:
		return lean.FoldList(node.Fields, uint64(0), addSize)
	}

	return 8
}

func addSize(field Type, sum uint64) uint64 { return sum + Size(field) }

func IsVoid(t Type) bool {
	_, ok := t.Case().(VoidType)

	return ok
}

func IsScalar(t Type) bool {
	_, ok := t.Case().(ScalarType)

	return ok
}

func IsRef(t Type) bool {
	_, ok := t.Case().(RefType)

	return ok
}

func IsComposite(t Type) bool {
	_, ok := t.Case().(CompositeType)

	return ok
}

// Equal compares types by their structure. The text of a type describes it completely.
func Equal(a, b Type) bool { return String(a) == String(b) }

// Fits reports whether a value can be stored in this many bytes.
func Fits(value, size uint64) bool { return size >= 8 || value < 1<<(8*size) }

// Selection is a part of a composite, found by a path of field numbers.
type Selection struct {
	Type   Type
	Offset uint64
	Error  string
}

// Select follows a path. Error is empty if all fields exist.
func Select(t Type, path lean.List[uint64]) Selection {
	return lean.FoldList(path, Selection{Type: t, Offset: 0, Error: ""}, selectField)
}

func selectField(index uint64, from Selection) Selection {
	if from.Error != "" {
		return from
	}

	composite, ok := from.Type.Case().(CompositeType)
	if !ok {
		return Selection{Type: from.Type, Offset: 0, Error: String(from.Type) + " has no fields"}
	}

	found := lean.FoldList(composite.Fields, search{Remaining: index, Offset: from.Offset, Found: lean.None[Type]()}, searchField)
	if !found.Found.IsSome() {
		return Selection{Type: from.Type, Offset: 0, Error: String(from.Type) + " has no field " + strconv.FormatUint(index, 10)}
	}

	return Selection{Type: found.Found.Get(), Offset: found.Offset, Error: ""}
}

type search struct {
	Remaining uint64
	Offset    uint64
	Found     lean.Option[Type]
}

func searchField(field Type, state search) search {
	if state.Found.IsSome() {
		return state
	}

	if state.Remaining == 0 {
		return search{Remaining: 0, Offset: state.Offset, Found: lean.Some(field)}
	}

	return search{Remaining: state.Remaining - 1, Offset: state.Offset + Size(field), Found: state.Found}
}

// String writes a type as in source text.
func String(t Type) string {
	switch node := t.Case().(type) {
	case ScalarType:
		return strconv.FormatUint(node.Size, 10) + " byte"
	case RefType:
		return "ref"
	case FunctionType:
		return "func(" + join(node.Parameters) + ")"
	case CompositeType:
		if node.Fields.IsEmpty() {
			return "{}"
		}

		return "{ " + join(node.Fields) + " }"
	}

	return "void"
}

func join(list lean.List[Type]) string { return lean.FoldList(list, "", appendString) }

func appendString(next Type, text string) string {
	if text == "" {
		return String(next)
	}

	return text + ", " + String(next)
}
