//go:build gosetta

// Package lowered chooses an AST node for each operation and leaves the notation of the source behind.
package lowered

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend/lowered/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend/numbered"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/frontend/numbered/model"
)

func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[loweredmodel.Context](numbered.Spec(), ast.Spec())
	program, structure, function := f.For[numberedmodel.ProgramNode](), f.For[numberedmodel.StructNode](), f.For[numberedmodel.FunctionNode]()
	field, parameter := f.For[numberedmodel.FieldNode](), f.For[numberedmodel.ParameterNode]()
	named, pointer := f.For[numberedmodel.NamedType](), f.For[numberedmodel.PointerType]()
	body, let, returns, evaluate := f.For[numberedmodel.BodyNode](), f.For[numberedmodel.Let](), f.For[numberedmodel.Return](), f.For[numberedmodel.Evaluate]()
	loop, branch := f.For[numberedmodel.For](), f.For[numberedmodel.BranchNode]()
	elseIf := f.For[numberedmodel.ElseIf]()
	discard, debug := f.For[numberedmodel.Discard](), f.For[numberedmodel.DebugOperation]()
	read, literal := f.For[numberedmodel.VariableRead](), f.For[numberedmodel.LiteralOperation]()
	operation, call := f.For[numberedmodel.Operation](), f.For[numberedmodel.CallOperation]()
	empty, filled := f.For[numberedmodel.EmptyOperands](), f.For[numberedmodel.FilledOperands]()
	next, number := f.For[numberedmodel.NextNode](), f.For[numberedmodel.NumberOperand]()
	typeOperand, expression := f.For[numberedmodel.PointerOperand](), f.For[numberedmodel.ExpressionOperand]()
	index, selector := f.For[numberedmodel.IndexNode](), f.For[numberedmodel.SelectorNode]()

	return f.Pass(loweredmodel.InitialContext,
		program.Call(loweredmodel.Program, program.Field(numberedmodel.ProgramNode.UseSpan),
			program.Child[lean.List[ast.Declaration]](numberedmodel.ProgramNode.UseDeclarations)),
		structure.Build(ast.MakeStruct, structure.Field(numberedmodel.StructNode.UseSpan), structure.Field(numberedmodel.StructNode.UseName),
			structure.Child[lean.List[ast.Field]](numberedmodel.StructNode.UseFields)),
		function.Call(loweredmodel.Function, function.Field(numberedmodel.FunctionNode.UseSpan), function.Field(numberedmodel.FunctionNode.UseName),
			function.Child[lean.List[ast.Parameter]](numberedmodel.FunctionNode.UseParameters),
			function.Child[lean.Option[ast.Type]](numberedmodel.FunctionNode.UseResult),
			function.Child[ast.Body](numberedmodel.FunctionNode.UseBody)),
		field.Build(ast.MakeField, field.Field(numberedmodel.FieldNode.UseSpan), field.Field(numberedmodel.FieldNode.UseName),
			field.Child[ast.Type](numberedmodel.FieldNode.UseType)),
		parameter.Build(ast.MakeParameter, parameter.Field(numberedmodel.ParameterNode.UseSpan), parameter.Field(numberedmodel.ParameterNode.UseName),
			parameter.Child[ast.Type](numberedmodel.ParameterNode.UseType)),
		f.For[numberedmodel.ResultNode]().Child[ast.Type](numberedmodel.ResultNode.UseType),
		named.Build(ast.MakeNamedType, named.Field(numberedmodel.NamedType.UseSpan), named.Field(numberedmodel.NamedType.UseName)),
		pointer.Build(ast.MakePointerType, pointer.Field(numberedmodel.PointerType.UseSpan), pointer.Child[ast.Type](numberedmodel.PointerType.UseTarget)),

		body.Build(ast.MakeBody, body.Field(numberedmodel.BodyNode.UseSpan), body.Child[lean.List[ast.Member]](numberedmodel.BodyNode.UseMembers)),
		let.Build(ast.MakeLet, let.Field(numberedmodel.Let.UseSpan), let.Field(numberedmodel.Let.UseName), let.Child[ast.Type](numberedmodel.Let.UseType)),
		returns.Build(ast.MakeReturn, returns.Field(numberedmodel.Return.UseSpan),
			returns.Child[lean.Option[ast.Expression]](numberedmodel.Return.UseValue)),
		evaluate.Build(ast.MakeEvaluate, evaluate.Field(numberedmodel.Evaluate.UseSpan),
			evaluate.Child[ast.Evaluation](numberedmodel.Evaluate.UseEvaluation)),
		f.For[numberedmodel.If]().Child[ast.Member](numberedmodel.If.UseBranch),
		loop.Build(ast.MakeFor, loop.Field(numberedmodel.For.UseSpan), loop.Child[ast.Expression](numberedmodel.For.UseCondition),
			loop.Child[lean.Option[ast.Evaluation]](numberedmodel.For.UseStep), loop.Child[ast.Body](numberedmodel.For.UseBody)),
		branch.Build(ast.MakeIf, branch.Field(numberedmodel.BranchNode.UseSpan), branch.Child[ast.Expression](numberedmodel.BranchNode.UseCondition),
			branch.Child[ast.Body](numberedmodel.BranchNode.UseThen), branch.Child[lean.Option[ast.Body]](numberedmodel.BranchNode.UseElse)),
		f.For[numberedmodel.ElseBody]().Child[ast.Body](numberedmodel.ElseBody.UseBody),
		elseIf.Call(loweredmodel.ElseIf, elseIf.Field(numberedmodel.ElseIf.UseSpan), elseIf.Child[ast.Member](numberedmodel.ElseIf.UseBranch)),
		discard.Build(ast.MakeDiscard, discard.Field(numberedmodel.Discard.UseSpan), discard.Child[ast.Expression](numberedmodel.Discard.UseValue)),
		debug.Call(loweredmodel.Debug, debug.Child[loweredmodel.Name](numberedmodel.DebugOperation.UseName),
			debug.Child[loweredmodel.Operands](numberedmodel.DebugOperation.UseOperands)),

		read.Build(ast.MakeVariableRead, read.Field(numberedmodel.VariableRead.UseSpan), read.Field(numberedmodel.VariableRead.UseName)),
		literal.Call(loweredmodel.Literal, literal.Child[loweredmodel.Name](numberedmodel.LiteralOperation.UseName),
			literal.Child[loweredmodel.Operands](numberedmodel.LiteralOperation.UseOperands)),
		operation.Call(loweredmodel.Operation, operation.Child[string](numberedmodel.Operation.UseFamily),
			operation.Child[loweredmodel.Name](numberedmodel.Operation.UseName),
			operation.Child[loweredmodel.Operands](numberedmodel.Operation.UseOperands)),
		call.Call(loweredmodel.Call, call.Child[loweredmodel.Name](numberedmodel.CallOperation.UseName),
			call.Field(numberedmodel.CallOperation.UseCallee), call.Child[loweredmodel.Operands](numberedmodel.CallOperation.UseOperands)),
		f.For[numberedmodel.MemFamily]().Compute(loweredmodel.Mem),
		f.For[numberedmodel.AluFamily]().Compute(loweredmodel.Alu),
		f.For[numberedmodel.NameNode]().Compute(loweredmodel.OperationName),

		f.For[numberedmodel.NoOperands]().Compute(loweredmodel.NoOperands),
		f.For[numberedmodel.GivenOperands]().Child[loweredmodel.Operands](numberedmodel.GivenOperands.UseOperands),
		empty.Call(loweredmodel.EmptyOperands, empty.Field(numberedmodel.EmptyOperands.UseSpan),
			empty.Child[loweredmodel.Span](numberedmodel.EmptyOperands.UseEnd)),
		filled.Call(loweredmodel.FilledOperands, filled.Field(numberedmodel.FilledOperands.UseSpan),
			filled.Child[loweredmodel.Operand](numberedmodel.FilledOperands.UseFirst),
			filled.Child[lean.List[loweredmodel.Operand]](numberedmodel.FilledOperands.UseRest),
			filled.Child[loweredmodel.Span](numberedmodel.FilledOperands.UseEnd)),
		next.Call(loweredmodel.NextOperand, next.Field(numberedmodel.NextNode.UseSpan), next.Child[loweredmodel.Operand](numberedmodel.NextNode.UseValue)),
		f.For[numberedmodel.EndNode]().Field(numberedmodel.EndNode.UseSpan),

		number.Call(loweredmodel.NumberOperand, number.Field(numberedmodel.NumberOperand.UseSpan),
			number.Child[uint64](numberedmodel.NumberOperand.UseValue)),
		typeOperand.Call(loweredmodel.TypeOperand, typeOperand.Field(numberedmodel.PointerOperand.UseSpan),
			typeOperand.Child[ast.Type](numberedmodel.PointerOperand.UseTarget)),
		expression.Call(loweredmodel.ExpressionOperand, expression.Field(numberedmodel.ExpressionOperand.UseSpan),
			expression.Child[ast.Expression](numberedmodel.ExpressionOperand.UseValue),
			expression.Child[lean.Option[loweredmodel.Index]](numberedmodel.ExpressionOperand.UseIndex),
			expression.Child[lean.List[loweredmodel.Selector]](numberedmodel.ExpressionOperand.UsePath)),
		index.Call(loweredmodel.IndexOperand, index.Field(numberedmodel.IndexNode.UseSpan), index.Child[ast.Expression](numberedmodel.IndexNode.UseValue)),
		selector.Call(loweredmodel.FieldSelector, selector.Field(numberedmodel.SelectorNode.UseSpan),
			selector.Child[loweredmodel.Name](numberedmodel.SelectorNode.UseField)),
		f.For[numberedmodel.NumberNode]().Field(numberedmodel.NumberNode.UseValue),
	)
}
