//go:build gosetta

// Package lowered chooses an AST node for each operation and leaves the notation of the source behind.
package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/lowered/model"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/numbered"
	"github.com/frederik-jatzkowski/havel/internal/hvil/frontend/numbered/model"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ast.Spec())
	program, globals, global := f.For[numberedmodel.ProgramNode](), f.For[numberedmodel.GlobalsNode](), f.For[numberedmodel.GlobalNode]()
	initializer, function := f.For[numberedmodel.InitializerNode](), f.For[numberedmodel.FunctionNode]()
	locals, variable := f.For[numberedmodel.LocalsNode](), f.For[numberedmodel.VariableNode]()
	block, instruction := f.For[numberedmodel.BlockNode](), f.For[numberedmodel.InstructionNode]()
	returns, jump, branch, label := f.For[numberedmodel.Return](), f.For[numberedmodel.Goto](), f.For[numberedmodel.If](), f.For[numberedmodel.LabelNode]()
	registerWrite, variableWrite := f.For[numberedmodel.RegisterWrite](), f.For[numberedmodel.VariableWrite]()
	registerRead, variableRead := f.For[numberedmodel.RegisterRead](), f.For[numberedmodel.VariableRead]()
	literal, operation := f.For[numberedmodel.Literal](), f.For[numberedmodel.OperationNode]()
	readArgument, typeArgument := f.For[numberedmodel.ReadArgument](), f.For[numberedmodel.TypeArgument]()
	numberArgument, selfArgument := f.For[numberedmodel.NumberArgument](), f.For[numberedmodel.SelfArgument]()
	ref, scalar, functionType, composite := f.For[numberedmodel.RefType](), f.For[numberedmodel.ScalarType](), f.For[numberedmodel.FunctionType](), f.For[numberedmodel.CompositeType]()

	return f.Pass(loweredmodel.InitialContext,
		program.Call(loweredmodel.Program, program.Field(numberedmodel.ProgramNode.UseSpan),
			program.Child[lean.Option[lean.List[ast.Global]]](numberedmodel.ProgramNode.UseGlobals),
			program.Child[lean.List[ast.Function]](numberedmodel.ProgramNode.UseFunctions)),
		globals.Child[lean.List[ast.Global]](numberedmodel.GlobalsNode.UseItems),
		global.Build(ast.MakeGlobal, global.Field(numberedmodel.GlobalNode.UseSpan), global.Field(numberedmodel.GlobalNode.UseName),
			global.Child[ast.Type](numberedmodel.GlobalNode.UseType),
			global.Child[lean.Option[ast.Operation]](numberedmodel.GlobalNode.UseInitializer)),
		initializer.Child[ast.Operation](numberedmodel.InitializerNode.UseValue),

		function.Call(loweredmodel.Function, function.Field(numberedmodel.FunctionNode.UseSpan), function.Field(numberedmodel.FunctionNode.UseName),
			function.Child[lean.List[ast.Variable]](numberedmodel.FunctionNode.UseParameters),
			function.Child[lean.Option[lean.List[ast.Variable]]](numberedmodel.FunctionNode.UseLocals),
			function.Child[lean.List[ast.Block]](numberedmodel.FunctionNode.UseBlocks)),
		locals.Child[lean.List[ast.Variable]](numberedmodel.LocalsNode.UseItems),
		variable.Build(ast.MakeVariable, variable.Field(numberedmodel.VariableNode.UseSpan), variable.Field(numberedmodel.VariableNode.UseName),
			variable.Child[ast.Type](numberedmodel.VariableNode.UseType)),

		block.Build(ast.MakeBlock, block.Field(numberedmodel.BlockNode.UseSpan), block.Field(numberedmodel.BlockNode.UseName),
			block.Child[lean.List[ast.Instruction]](numberedmodel.BlockNode.UseInstructions),
			block.Child[ast.Terminator](numberedmodel.BlockNode.UseTerminator)),
		instruction.Build(ast.MakeInstruction, instruction.Field(numberedmodel.InstructionNode.UseSpan),
			instruction.Child[lean.Option[ast.Write]](numberedmodel.InstructionNode.UseTarget),
			instruction.Child[ast.Operation](numberedmodel.InstructionNode.UseOperation)),

		returns.Build(ast.MakeReturn, returns.Field(numberedmodel.Return.UseSpan)),
		jump.Build(ast.MakeGoto, jump.Field(numberedmodel.Goto.UseSpan), jump.Child[ast.Label](numberedmodel.Goto.UseTarget)),
		branch.Build(ast.MakeIf, branch.Field(numberedmodel.If.UseSpan), branch.Child[ast.Read](numberedmodel.If.UseCondition),
			branch.Child[ast.Label](numberedmodel.If.UseThen), branch.Child[ast.Label](numberedmodel.If.UseElse)),
		label.Build(ast.MakeLabel, label.Field(numberedmodel.LabelNode.UseSpan), label.Field(numberedmodel.LabelNode.UseName)),

		registerWrite.Build(ast.MakeRegisterWrite, registerWrite.Field(numberedmodel.RegisterWrite.UseSpan),
			registerWrite.Field(numberedmodel.RegisterWrite.UseName), registerWrite.Child[ast.Type](numberedmodel.RegisterWrite.UseType)),
		variableWrite.Build(ast.MakeVariableWrite, variableWrite.Field(numberedmodel.VariableWrite.UseSpan),
			variableWrite.Field(numberedmodel.VariableWrite.UseName), variableWrite.Child[lean.List[uint64]](numberedmodel.VariableWrite.UsePath)),
		registerRead.Build(ast.MakeRegisterRead, registerRead.Field(numberedmodel.RegisterRead.UseSpan), registerRead.Field(numberedmodel.RegisterRead.UseName)),
		variableRead.Build(ast.MakeVariableRead, variableRead.Field(numberedmodel.VariableRead.UseSpan),
			variableRead.Field(numberedmodel.VariableRead.UseName), variableRead.Child[lean.List[uint64]](numberedmodel.VariableRead.UsePath)),
		f.For[numberedmodel.FieldNode]().Child[uint64](numberedmodel.FieldNode.UseValue),

		literal.Build(ast.MakeLiteral, literal.Field(numberedmodel.Literal.UseSpan), literal.Child[uint64](numberedmodel.Literal.UseValue)),
		operation.Call(loweredmodel.Operation,
			operation.Child[string](numberedmodel.OperationNode.UseFamily),
			operation.Child[loweredmodel.Name](numberedmodel.OperationNode.UseName),
			operation.Child[lean.Option[ast.Read]](numberedmodel.OperationNode.UseCallee),
			operation.Child[lean.List[loweredmodel.Argument]](numberedmodel.OperationNode.UseArguments)),
		f.For[numberedmodel.MemFamily]().Compute(loweredmodel.Mem),
		f.For[numberedmodel.AluFamily]().Compute(loweredmodel.Alu),
		f.For[numberedmodel.CallFamily]().Compute(loweredmodel.Call),
		f.For[numberedmodel.DebugFamily]().Compute(loweredmodel.Debug),
		f.For[numberedmodel.NameNode]().Compute(loweredmodel.OperationName),
		f.For[numberedmodel.CalleeNode]().Child[ast.Read](numberedmodel.CalleeNode.UseValue),

		readArgument.Call(loweredmodel.ReadArgument, readArgument.Field(numberedmodel.ReadArgument.UseSpan),
			readArgument.Child[ast.Read](numberedmodel.ReadArgument.UseValue)),
		typeArgument.Call(loweredmodel.TypeArgument, typeArgument.Field(numberedmodel.TypeArgument.UseSpan),
			typeArgument.Child[ast.Type](numberedmodel.TypeArgument.UseValue)),
		numberArgument.Call(loweredmodel.NumberArgument, numberArgument.Field(numberedmodel.NumberArgument.UseSpan),
			numberArgument.Child[uint64](numberedmodel.NumberArgument.UseValue)),
		selfArgument.Call(loweredmodel.SelfArgument, selfArgument.Field(numberedmodel.SelfArgument.UseSpan),
			selfArgument.Child[lean.List[uint64]](numberedmodel.SelfArgument.UsePath)),

		ref.Build(ast.MakeRefType, ref.Field(numberedmodel.RefType.UseSpan)),
		f.For[numberedmodel.ByteType]().Compute(loweredmodel.ByteType),
		scalar.Build(ast.MakeScalarType, scalar.Field(numberedmodel.ScalarType.UseSpan), scalar.Child[uint64](numberedmodel.ScalarType.UseSize)),
		functionType.Build(ast.MakeFunctionType, functionType.Field(numberedmodel.FunctionType.UseSpan),
			functionType.Child[lean.List[ast.Type]](numberedmodel.FunctionType.UseParameters)),
		composite.Build(ast.MakeCompositeType, composite.Field(numberedmodel.CompositeType.UseSpan),
			composite.Child[lean.List[ast.Type]](numberedmodel.CompositeType.UseFields)),
		f.For[numberedmodel.NumberNode]().Field(numberedmodel.NumberNode.UseValue),
	)
}
