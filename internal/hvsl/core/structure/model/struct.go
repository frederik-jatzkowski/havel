package structuremodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
)

// Struct checks that no two fields have the same name.
func Struct(node resolvedmodel.Struct) lean.Result[resolvedmodel.Struct, build.Diagnostics] {
	names := map[string]bool{}

	for _, field := range node.Fields.ToSlice() {
		if names[field.Name] {
			return require(node, false, "field", "duplicate field "+field.Name, field.Span)
		}

		names[field.Name] = true
	}

	return require(node, true, "", "", node.Span)
}

// Finite checks that no struct contains itself as a value.
func Finite(program resolvedmodel.Program) lean.Result[resolvedmodel.Program, build.Diagnostics] {
	parts, structs := map[uint32][]uint32{}, []resolvedmodel.Struct{}

	for _, declaration := range program.Declarations.ToSlice() {
		if node, ok := declaration.Case().(resolvedmodel.Struct); ok {
			structs = append(structs, node)
			parts[node.Key.ID] = partsOf(node)
		}
	}

	for _, node := range structs {
		if contains(parts, node.Key.ID, node.Key.ID, map[uint32]bool{}) {
			return require(program, false, "infinite", "struct "+node.Name+" contains itself", node.Span)
		}
	}

	return require(program, true, "", "", program.Span)
}

// partsOf returns the types that a struct contains directly and not behind a pointer.
func partsOf(node resolvedmodel.Struct) []uint32 {
	parts := []uint32{}

	for _, field := range node.Fields.ToSlice() {
		if named, ok := field.Type.Case().(resolvedmodel.NamedType); ok {
			parts = append(parts, named.Key.ID)
		}
	}

	return parts
}

func contains(parts map[uint32][]uint32, from, wanted uint32, visited map[uint32]bool) bool {
	for _, part := range parts[from] {
		if part == wanted {
			return true
		}

		if !visited[part] {
			visited[part] = true

			if contains(parts, part, wanted, visited) {
				return true
			}
		}
	}

	return false
}
