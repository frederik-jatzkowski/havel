// Package print writes the AST of HVIL as text.
package print

import (
	"fmt"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
)

// Program returns the text of a program. It compiles to the same instructions if all names are valid in HVIL text.
func Program(program ast.Program) string {
	out := &strings.Builder{}

	if !program.Globals.IsEmpty() {
		fmt.Fprintf(out, "declare (\n  %s\n);\n\n", join(program.Globals, ",\n  ", global))
	}

	out.WriteString(join(program.Functions, "\n", function))

	return out.String()
}

func join[T any](items lean.List[T], separator string, print func(T) string) string {
	var parts []string
	for _, item := range items.ToSlice() {
		parts = append(parts, print(item))
	}

	return strings.Join(parts, separator)
}

func global(node ast.Global) string {
	text := node.Name + " : " + typeName(node.Type)
	if node.Initializer.IsSome() {
		text += " = " + operation(node.Initializer.Get())
	}

	return text
}

func variable(node ast.Variable) string { return node.Name + " : " + typeName(node.Type) }

func function(node ast.Function) string {
	out := &strings.Builder{}
	fmt.Fprintf(out, "func %s(%s) {\n", node.Name, join(node.Parameters, ", ", variable))

	if !node.Locals.IsEmpty() {
		fmt.Fprintf(out, "  declare (\n    %s\n  );\n\n", join(node.Locals, ",\n    ", variable))
	}

	out.WriteString(join(node.Blocks, "", block))
	out.WriteString("}\n")

	return out.String()
}

func block(node ast.Block) string {
	return "  block " + node.Name + " {\n" + join(node.Instructions, "", instruction) + "  } " + terminator(node.Terminator) + ";\n"
}

func instruction(node ast.Instruction) string {
	target := ""
	if node.Target.IsSome() {
		target = write(node.Target.Get()) + " = "
	}

	return "    " + target + operation(node.Operation) + ";\n"
}

func terminator(terminator ast.Terminator) string {
	switch node := terminator.Case().(type) {
	case ast.Goto:
		return "goto " + node.Target.Name
	case ast.If:
		return "if " + read(node.Condition) + " then " + node.Then.Name + " else " + node.Else.Name
	default:
		return "return"
	}
}

func write(write ast.Write) string {
	switch node := write.Case().(type) {
	case ast.RegisterWrite:
		return "$" + node.Name + " : " + typeName(node.Type)
	case ast.VariableWrite:
		return node.Name + path(node.Path)
	}

	return ""
}

func read(read ast.Read) string {
	switch node := read.Case().(type) {
	case ast.RegisterRead:
		return "$" + node.Name
	case ast.VariableRead:
		return node.Name + path(node.Path)
	}

	return ""
}

func path(fields lean.List[uint64]) string {
	return join(fields, "", func(field uint64) string { return fmt.Sprintf("[%d]", field) })
}

func index(index ast.Index) string {
	switch node := index.Case().(type) {
	case ast.NumberIndex:
		return fmt.Sprint(node.Value)
	case ast.ReadIndex:
		return read(node.Value)
	}

	return ""
}

func operation(operation ast.Operation) string {
	call := func(name string, arguments ...string) string { return name + "(" + strings.Join(arguments, ", ") + ")" }

	switch node := operation.Case().(type) {
	case ast.Literal:
		return fmt.Sprint(node.Value)
	case ast.AluMove:
		return call("alu.move", read(node.Value))
	case ast.AluAddU:
		return call("alu.add_u", read(node.Left), read(node.Right))
	case ast.AluSubU:
		return call("alu.sub_u", read(node.Left), read(node.Right))
	case ast.AluMulU:
		return call("alu.mul_u", read(node.Left), read(node.Right))
	case ast.AluDivU:
		return call("alu.div_u", read(node.Left), read(node.Right))
	case ast.AluModU:
		return call("alu.mod_u", read(node.Left), read(node.Right))
	case ast.AluEq:
		return call("alu.eq", read(node.Left), read(node.Right))
	case ast.AluLtU:
		return call("alu.lt_u", read(node.Left), read(node.Right))
	case ast.MemAlloc:
		return call("mem.alloc", read(node.Size))
	case ast.MemFree:
		return call("mem.free", read(node.Pointer))
	case ast.MemLoad:
		return call("mem.load", read(node.Pointer))
	case ast.MemStore:
		return call("mem.store", read(node.Pointer), read(node.Value))
	case ast.MemCopy:
		return call("mem.copy", read(node.Destination), read(node.Source), read(node.Size))
	case ast.MemPtr:
		return call("mem.ptr", node.Variable+path(node.Path))
	case ast.MemSizeof:
		return call("mem.sizeof", typeName(node.Type))
	case ast.MemElementPtr:
		arguments := []string{read(node.Pointer), typeName(node.Type), index(node.Index)}
		if !node.Path.IsEmpty() {
			arguments = append(arguments, "self"+path(node.Path))
		}

		return call("mem.element_ptr", arguments...)
	case ast.CallLocal:
		return call("call.local."+node.Function, join(node.Arguments, ", ", read))
	case ast.CallDyn:
		return call("call.dyn."+read(node.Pointer), join(node.Arguments, ", ", read))
	case ast.CallPtr:
		return call("call.ptr", node.Function)
	case ast.DebugDump:
		return call("debug.dump", read(node.Value))
	}

	return ""
}

func typeName(t ast.Type) string {
	switch node := t.Case().(type) {
	case ast.ScalarType:
		return fmt.Sprintf("%d byte", node.Size)
	case ast.RefType:
		return "ref"
	case ast.FunctionType:
		return "func(" + join(node.Parameters, ", ", typeName) + ")"
	case ast.CompositeType:
		return "{" + join(node.Fields, ", ", typeName) + "}"
	default:
		return "void"
	}
}
