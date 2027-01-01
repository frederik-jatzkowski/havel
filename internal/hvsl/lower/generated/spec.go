//go:build gosetta

package generated

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/generated/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/lower/identified/model"
)

// Spec translates each expression to instructions and its result, and each member to a flat list of items. The rule for
// Function divides this list into blocks.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[generatedmodel.Context](identified.Spec(), ast.Spec())
	program, function, variable := f.For[identifiedmodel.Program](), f.For[identifiedmodel.Function](), f.For[identifiedmodel.Variable]()
	let, returns, discard := f.For[identifiedmodel.Let](), f.For[identifiedmodel.Return](), f.For[identifiedmodel.Discard]()
	dump, branch, loop := f.For[identifiedmodel.Dump](), f.For[identifiedmodel.If](), f.For[identifiedmodel.For]()
	read, number, binary := f.For[identifiedmodel.Read](), f.For[identifiedmodel.Number](), f.For[identifiedmodel.Binary]()
	not, alloc, free := f.For[identifiedmodel.Not](), f.For[identifiedmodel.Alloc](), f.For[identifiedmodel.Free]()
	element, load := f.For[identifiedmodel.ElementAddress](), f.For[identifiedmodel.Load]()
	store, call, composite := f.For[identifiedmodel.Store](), f.For[identifiedmodel.Call](), f.For[identifiedmodel.CompositeType]()

	return f.Pass(generatedmodel.InitialContext,
		program.Call(generatedmodel.Program, program.Field(identifiedmodel.Program.UseSpan), program.Field(identifiedmodel.Program.UseMain),
			program.Child[lean.List[ast.Function]](identifiedmodel.Program.UseFunctions)),
		function.Call(generatedmodel.Function, function.Field(identifiedmodel.Function.UseSpan), function.Field(identifiedmodel.Function.UseName),
			function.Child[lean.List[ast.Variable]](identifiedmodel.Function.UseParameters),
			function.Field(identifiedmodel.Function.UseResult),
			function.Splice[generatedmodel.Item](identifiedmodel.Function.UseMembers)),
		variable.Build(ast.MakeVariable, variable.Field(identifiedmodel.Variable.UseSpan), variable.Field(identifiedmodel.Variable.UseName),
			variable.Child[ast.Type](identifiedmodel.Variable.UseType)),

		let.Call(generatedmodel.Let, let.Field(identifiedmodel.Let.UseSpan), let.Field(identifiedmodel.Let.UseName),
			let.Child[ast.Type](identifiedmodel.Let.UseType)),
		returns.Call(generatedmodel.Return, returns.Field(identifiedmodel.Return.UseSpan), returns.Field(identifiedmodel.Return.UseID),
			returns.Child[lean.Option[generatedmodel.Value]](identifiedmodel.Return.UseValue)),
		discard.Call(generatedmodel.Discard, discard.Child[generatedmodel.Value](identifiedmodel.Discard.UseValue)),
		dump.Call(generatedmodel.Dump, dump.Field(identifiedmodel.Dump.UseSpan), dump.Child[generatedmodel.Value](identifiedmodel.Dump.UseValue)),
		branch.Call(generatedmodel.If, branch.Field(identifiedmodel.If.UseSpan), branch.Field(identifiedmodel.If.UseID),
			branch.Child[generatedmodel.Value](identifiedmodel.If.UseCondition),
			branch.Splice[generatedmodel.Item](identifiedmodel.If.UseThen), branch.Splice[generatedmodel.Item](identifiedmodel.If.UseElse)),
		loop.Call(generatedmodel.For, loop.Field(identifiedmodel.For.UseSpan), loop.Field(identifiedmodel.For.UseID),
			loop.Child[generatedmodel.Value](identifiedmodel.For.UseCondition),
			loop.Splice[generatedmodel.Item](identifiedmodel.For.UseStep), loop.Splice[generatedmodel.Item](identifiedmodel.For.UseBody)),

		read.Call(generatedmodel.Read, read.Field(identifiedmodel.Read.UseSpan), read.Field(identifiedmodel.Read.UseID),
			read.Child[ast.Type](identifiedmodel.Read.UseType), read.Field(identifiedmodel.Read.UseVariable)),
		number.Call(generatedmodel.Number, number.Field(identifiedmodel.Number.UseSpan), number.Field(identifiedmodel.Number.UseID),
			number.Child[ast.Type](identifiedmodel.Number.UseType), number.Field(identifiedmodel.Number.UseValue)),
		binary.Call(generatedmodel.Binary, binary.Field(identifiedmodel.Binary.UseSpan), binary.Field(identifiedmodel.Binary.UseID),
			binary.Child[ast.Type](identifiedmodel.Binary.UseType), binary.Field(identifiedmodel.Binary.UseOperator),
			binary.Child[generatedmodel.Value](identifiedmodel.Binary.UseLeft), binary.Child[generatedmodel.Value](identifiedmodel.Binary.UseRight)),
		not.Call(generatedmodel.Not, not.Field(identifiedmodel.Not.UseSpan), not.Field(identifiedmodel.Not.UseID),
			not.Child[generatedmodel.Value](identifiedmodel.Not.UseValue)),
		alloc.Call(generatedmodel.Alloc, alloc.Field(identifiedmodel.Alloc.UseSpan), alloc.Field(identifiedmodel.Alloc.UseID),
			alloc.Child[ast.Type](identifiedmodel.Alloc.UseElement), alloc.Child[lean.Option[generatedmodel.Value]](identifiedmodel.Alloc.UseCount)),
		free.Call(generatedmodel.Free, free.Field(identifiedmodel.Free.UseSpan), free.Child[generatedmodel.Value](identifiedmodel.Free.UsePointer)),
		f.For[identifiedmodel.AddressOf]().Compute(generatedmodel.AddressOf),
		element.Call(generatedmodel.ElementAddress, element.Field(identifiedmodel.ElementAddress.UseSpan), element.Field(identifiedmodel.ElementAddress.UseID),
			element.Child[generatedmodel.Value](identifiedmodel.ElementAddress.UsePointer),
			element.Child[ast.Type](identifiedmodel.ElementAddress.UseElement),
			element.Child[lean.Option[generatedmodel.Value]](identifiedmodel.ElementAddress.UseIndex),
			element.Field(identifiedmodel.ElementAddress.UsePath)),
		load.Call(generatedmodel.Load, load.Field(identifiedmodel.Load.UseSpan), load.Field(identifiedmodel.Load.UseID),
			load.Child[ast.Type](identifiedmodel.Load.UseType), load.Child[generatedmodel.Value](identifiedmodel.Load.UsePointer)),
		store.Call(generatedmodel.Store, store.Field(identifiedmodel.Store.UseSpan), store.Field(identifiedmodel.Store.UseID),
			store.Child[generatedmodel.Value](identifiedmodel.Store.UsePointer), store.Child[generatedmodel.Value](identifiedmodel.Store.UseValue)),
		call.Call(generatedmodel.Call, call.Field(identifiedmodel.Call.UseSpan), call.Field(identifiedmodel.Call.UseID),
			call.Child[lean.Option[ast.Type]](identifiedmodel.Call.UseResult), call.Field(identifiedmodel.Call.UseFunction),
			call.Child[lean.List[generatedmodel.Value]](identifiedmodel.Call.UseArguments)),

		f.For[identifiedmodel.ScalarType]().Compute(generatedmodel.ScalarType),
		f.For[identifiedmodel.RefType]().Compute(generatedmodel.RefType),
		composite.Call(generatedmodel.CompositeType, composite.Child[lean.List[ast.Type]](identifiedmodel.CompositeType.UseFields)),
	)
}
