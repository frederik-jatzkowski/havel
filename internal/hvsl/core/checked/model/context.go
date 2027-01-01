package checkedmodel

import (
	"strconv"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/build"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/typed"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/types"
)

type Span = lean.Option[build.SourceSpan]

// Context contains all declarations by the ID of their keys. Only InitialContext and InFunction change it.
type Context struct {
	types     map[uint32]types.Type
	structs   map[uint32]structure
	variables map[uint32]variable
	functions map[uint32]function
	// result is the result type of the current function.
	result types.Type
}

type structure struct {
	fields []field
	// layout is the same struct without names.
	layout typed.Type
}

type field struct {
	name string
	typ  types.Type
}

type variable struct {
	name string
	typ  types.Type
}

type function struct {
	source     string
	name       string
	parameters []types.Type
	result     types.Type
}

func InitialContext(program resolvedmodel.Program) Context {
	c := Context{
		types:     map[uint32]types.Type{},
		structs:   map[uint32]structure{},
		variables: map[uint32]variable{},
		functions: map[uint32]function{},
		result:    types.Void(),
	}
	declarations := program.Declarations.ToSlice()

	for _, declaration := range declarations {
		switch node := declaration.Case().(type) {
		case resolvedmodel.BuiltinType:
			c.types[node.Key.ID] = types.Builtin(node.Name)
		case resolvedmodel.Struct:
			c.types[node.Key.ID] = types.Struct(node.Key.ID, node.Name)
		}
	}

	nodes := map[uint32]resolvedmodel.Struct{}

	for _, declaration := range declarations {
		if node, ok := declaration.Case().(resolvedmodel.Struct); ok {
			nodes[node.Key.ID] = node
		}
	}

	for id := range nodes {
		c.addStruct(nodes, id)
	}

	for _, declaration := range declarations {
		if node, ok := declaration.Case().(resolvedmodel.Function); ok {
			c.addFunction(node)
		}
	}

	return c
}

// addStruct adds the structs in the fields first. This ends, because no struct contains itself.
func (c Context) addStruct(nodes map[uint32]resolvedmodel.Struct, id uint32) {
	if _, done := c.structs[id]; done {
		return
	}

	fields, layouts := []field{}, []typed.Type{}

	for _, node := range nodes[id].Fields.ToSlice() {
		t := c.convert(node.Type)
		if inner, ok := t.Case().(types.StructType); ok {
			c.addStruct(nodes, inner.ID)
		}

		fields, layouts = append(fields, field{name: node.Name, typ: t}), append(layouts, c.layout(t))
	}

	c.structs[id] = structure{fields: fields, layout: typed.MakeCompositeType(lean.ListFromSlice(layouts))}
}

func (c Context) addFunction(node resolvedmodel.Function) {
	parameters := []types.Type{}

	for _, parameter := range node.Signature.Parameters.ToSlice() {
		t := c.convert(parameter.Type)
		parameters = append(parameters, t)
		c.variables[parameter.Key.ID] = variable{name: unique("v", parameter.Key.ID, parameter.Name), typ: t}
	}

	result := types.Void()
	if node.Signature.Result.IsSome() {
		result = c.convert(node.Signature.Result.Get())
	}

	c.functions[node.Key.ID] = function{
		source: node.Name, name: unique("f", node.Key.ID, node.Name), parameters: parameters, result: result,
	}
	c.addVariables(node.Members)
}

func (c Context) addVariables(members lean.List[resolvedmodel.Member]) {
	for _, member := range members.ToSlice() {
		switch node := member.Case().(type) {
		case resolvedmodel.Let:
			c.variables[node.Key.ID] = variable{name: unique("v", node.Key.ID, node.Name), typ: c.convert(node.Type)}
		case resolvedmodel.If:
			c.addVariables(node.Then.Members)

			if node.Else.IsSome() {
				c.addVariables(node.Else.Get().Members)
			}
		case resolvedmodel.For:
			c.addVariables(node.Body.Members)
		}
	}
}

// unique returns a name that is valid in HVIL, which has no capital letters.
func unique(prefix string, id uint32, name string) string {
	return prefix + strconv.FormatUint(uint64(id), 10) + "_" + strings.ToLower(name)
}

func (c Context) convert(t resolvedmodel.Type) types.Type {
	switch node := t.Case().(type) {
	case resolvedmodel.NamedType:
		return c.types[node.Key.ID]
	case resolvedmodel.PointerType:
		return types.Pointer(c.convert(node.Target))
	}

	return types.Void()
}

// layout returns how a value is stored. The type must not be void.
func (c Context) layout(t types.Type) typed.Type {
	switch node := t.Case().(type) {
	case types.BoolType:
		return typed.MakeScalarType(1)
	case types.IntegerType:
		return typed.MakeScalarType(node.Size)
	case types.StructType:
		return c.structs[node.ID].layout
	}

	return typed.MakeRefType()
}

// optionalLayout returns nothing for void.
func (c Context) optionalLayout(t types.Type) lean.Option[typed.Type] {
	if types.IsVoid(t) {
		return lean.None[typed.Type]()
	}

	return lean.Some(c.layout(t))
}
