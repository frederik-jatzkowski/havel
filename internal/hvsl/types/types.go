// Package types describes the types of HVSL as plain values, which don't depend on a tree.
//
//golean:generate:enum Type { VoidType default, BoolType, IntegerType, PointerType, StructType }
package types

import (
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

// VoidType is the type of expressions without a value.
type VoidType struct{}

type BoolType struct{}

// IntegerType is an unsigned integer of 1, 2, 4 or 8 bytes.
type IntegerType struct{ Size uint64 }

// PointerType has exactly one target. The list keeps the type finite.
type PointerType struct{ Target lean.List[Type] }

// StructType refers to a declaration. Structs with the same fields are still different types.
type StructType struct {
	ID   uint32
	Name string
}

func Void() Type { return NewTypeVoidType(VoidType{}) }

func Bool() Type { return NewTypeBoolType(BoolType{}) }

func Integer(size uint64) Type { return NewTypeIntegerType(IntegerType{Size: size}) }

// Index is the type that counts elements.
func Index() Type { return Integer(8) }

func Pointer(target Type) Type {
	return NewTypePointerType(PointerType{Target: lean.Cons(target, lean.Nil[Type]())})
}

func Struct(id uint32, name string) Type { return NewTypeStructType(StructType{ID: id, Name: name}) }

// Builtins returns the names of the types that exist in every program.
func Builtins() []string { return []string{"bool", "u8", "u16", "u32", "u64"} }

// Builtin returns the type with one of the names from Builtins.
func Builtin(name string) Type {
	switch name {
	case "bool":
		return Bool()
	case "u8":
		return Integer(1)
	case "u16":
		return Integer(2)
	case "u32":
		return Integer(4)
	case "u64":
		return Integer(8)
	}

	return Void()
}

func IsVoid(t Type) bool {
	_, ok := t.Case().(VoidType)

	return ok
}

func IsInteger(t Type) bool {
	_, ok := t.Case().(IntegerType)

	return ok
}

func IsStruct(t Type) bool {
	_, ok := t.Case().(StructType)

	return ok
}

// Target returns the type that a pointer refers to, and nothing for other types.
func Target(t Type) lean.Option[Type] {
	pointer, ok := t.Case().(PointerType)
	if !ok {
		return lean.None[Type]()
	}

	return lean.Some(pointer.Target.ToSlice()[0])
}

// Equal compares structs by name, which is unique in a program.
func Equal(a, b Type) bool { return String(a) == String(b) }

// String writes a type as in source text.
func String(t Type) string {
	switch node := t.Case().(type) {
	case BoolType:
		return "bool"
	case IntegerType:
		return "u" + strconv.FormatUint(8*node.Size, 10)
	case PointerType:
		return "*" + String(Target(t).Get())
	case StructType:
		return node.Name
	}

	return "void"
}
