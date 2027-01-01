//go:build gosetta

package checked

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/checked/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/typed"
)

// Spec checks all types and translates to the typed tree. An expression becomes a Value, which contains its type.
func Spec() *gosetta.LowerSpec {
	f := gosetta.IR().LoweringFactory[checkedmodel.Context](resolved.Spec(), typed.Spec())
	program, function, body := f.For[resolvedmodel.Program](), f.For[resolvedmodel.Function](), f.For[resolvedmodel.Body]()
	returns, evaluate := f.For[resolvedmodel.Return](), f.For[resolvedmodel.Evaluate]()
	branch, loop := f.For[resolvedmodel.If](), f.For[resolvedmodel.For]()
	discard, dump := f.For[resolvedmodel.Discard](), f.For[resolvedmodel.DebugDump]()
	add, sub, mul := f.For[resolvedmodel.AluAdd](), f.For[resolvedmodel.AluSub](), f.For[resolvedmodel.AluMul]()
	div, mod, eq := f.For[resolvedmodel.AluDiv](), f.For[resolvedmodel.AluMod](), f.For[resolvedmodel.AluEq]()
	lt, leq, gt, geq := f.For[resolvedmodel.AluLt](), f.For[resolvedmodel.AluLeq](), f.For[resolvedmodel.AluGt](), f.For[resolvedmodel.AluGeq]()
	not, alloc, free := f.For[resolvedmodel.AluNot](), f.For[resolvedmodel.MemAlloc](), f.For[resolvedmodel.MemFree]()
	gep, cast := f.For[resolvedmodel.MemGep](), f.For[resolvedmodel.MemCast]()
	load, store, call := f.For[resolvedmodel.MemLoad](), f.For[resolvedmodel.MemStore](), f.For[resolvedmodel.CallLocal]()

	return f.Pass(checkedmodel.InitialContext,
		program.Call(checkedmodel.Program, program.Field(resolvedmodel.Program.UseSpan),
			program.Splice[typed.Function](resolvedmodel.Program.UseDeclarations)),
		f.For[resolvedmodel.BuiltinType]().Sequence[typed.Function](),
		f.For[resolvedmodel.Struct]().Sequence[typed.Function](),
		function.Call(checkedmodel.Function, function.Field(resolvedmodel.Function.UseSpan), function.Field(resolvedmodel.Function.UseKey),
			function.Child[lean.List[typed.Variable]](resolvedmodel.Function.UseSignature),
			function.WithContext(
				function.Child[lean.List[typed.Member]](resolvedmodel.Function.UseMembers),
				checkedmodel.InFunction)),
		f.For[resolvedmodel.Signature]().Child[lean.List[typed.Variable]](resolvedmodel.Signature.UseParameters),
		f.For[resolvedmodel.Parameter]().Compute(checkedmodel.Parameter),

		body.Child[lean.List[typed.Member]](resolvedmodel.Body.UseMembers),
		f.For[resolvedmodel.Let]().Compute(checkedmodel.Let),
		returns.Call(checkedmodel.Return, returns.Field(resolvedmodel.Return.UseSpan),
			returns.Child[lean.Option[checkedmodel.Value]](resolvedmodel.Return.UseValue)),
		evaluate.Child[typed.Member](resolvedmodel.Evaluate.UseEvaluation),
		branch.Call(checkedmodel.If, branch.Field(resolvedmodel.If.UseSpan), branch.Child[checkedmodel.Value](resolvedmodel.If.UseCondition),
			branch.Child[lean.List[typed.Member]](resolvedmodel.If.UseThen), branch.Splice[typed.Member](resolvedmodel.If.UseElse)),
		loop.Call(checkedmodel.For, loop.Field(resolvedmodel.For.UseSpan), loop.Child[checkedmodel.Value](resolvedmodel.For.UseCondition),
			loop.Child[lean.Option[typed.Member]](resolvedmodel.For.UseStep), loop.Child[lean.List[typed.Member]](resolvedmodel.For.UseBody)),
		discard.Call(checkedmodel.Discard, discard.Field(resolvedmodel.Discard.UseSpan), discard.Child[checkedmodel.Value](resolvedmodel.Discard.UseValue)),
		dump.Call(checkedmodel.DebugDump, dump.Field(resolvedmodel.DebugDump.UseSpan), dump.Child[checkedmodel.Value](resolvedmodel.DebugDump.UseValue)),

		f.For[resolvedmodel.VariableRead]().Compute(checkedmodel.VariableRead),
		f.For[resolvedmodel.LiteralTrue]().Compute(checkedmodel.LiteralTrue),
		f.For[resolvedmodel.LiteralFalse]().Compute(checkedmodel.LiteralFalse),
		f.For[resolvedmodel.LiteralUint]().Compute(checkedmodel.LiteralUint),
		add.Call(checkedmodel.AluAdd, add.Field(resolvedmodel.AluAdd.UseSpan),
			add.Child[checkedmodel.Value](resolvedmodel.AluAdd.UseLeft), add.Child[checkedmodel.Value](resolvedmodel.AluAdd.UseRight)),
		sub.Call(checkedmodel.AluSub, sub.Field(resolvedmodel.AluSub.UseSpan),
			sub.Child[checkedmodel.Value](resolvedmodel.AluSub.UseLeft), sub.Child[checkedmodel.Value](resolvedmodel.AluSub.UseRight)),
		mul.Call(checkedmodel.AluMul, mul.Field(resolvedmodel.AluMul.UseSpan),
			mul.Child[checkedmodel.Value](resolvedmodel.AluMul.UseLeft), mul.Child[checkedmodel.Value](resolvedmodel.AluMul.UseRight)),
		div.Call(checkedmodel.AluDiv, div.Field(resolvedmodel.AluDiv.UseSpan),
			div.Child[checkedmodel.Value](resolvedmodel.AluDiv.UseLeft), div.Child[checkedmodel.Value](resolvedmodel.AluDiv.UseRight)),
		mod.Call(checkedmodel.AluMod, mod.Field(resolvedmodel.AluMod.UseSpan),
			mod.Child[checkedmodel.Value](resolvedmodel.AluMod.UseLeft), mod.Child[checkedmodel.Value](resolvedmodel.AluMod.UseRight)),
		eq.Call(checkedmodel.AluEq, eq.Field(resolvedmodel.AluEq.UseSpan),
			eq.Child[checkedmodel.Value](resolvedmodel.AluEq.UseLeft), eq.Child[checkedmodel.Value](resolvedmodel.AluEq.UseRight)),
		lt.Call(checkedmodel.AluLt, lt.Field(resolvedmodel.AluLt.UseSpan),
			lt.Child[checkedmodel.Value](resolvedmodel.AluLt.UseLeft), lt.Child[checkedmodel.Value](resolvedmodel.AluLt.UseRight)),
		leq.Call(checkedmodel.AluLeq, leq.Field(resolvedmodel.AluLeq.UseSpan),
			leq.Child[checkedmodel.Value](resolvedmodel.AluLeq.UseLeft), leq.Child[checkedmodel.Value](resolvedmodel.AluLeq.UseRight)),
		gt.Call(checkedmodel.AluGt, gt.Field(resolvedmodel.AluGt.UseSpan),
			gt.Child[checkedmodel.Value](resolvedmodel.AluGt.UseLeft), gt.Child[checkedmodel.Value](resolvedmodel.AluGt.UseRight)),
		geq.Call(checkedmodel.AluGeq, geq.Field(resolvedmodel.AluGeq.UseSpan),
			geq.Child[checkedmodel.Value](resolvedmodel.AluGeq.UseLeft), geq.Child[checkedmodel.Value](resolvedmodel.AluGeq.UseRight)),
		not.Call(checkedmodel.AluNot, not.Field(resolvedmodel.AluNot.UseSpan), not.Child[checkedmodel.Value](resolvedmodel.AluNot.UseValue)),

		alloc.Call(checkedmodel.MemAlloc, alloc.Field(resolvedmodel.MemAlloc.UseSpan), alloc.Field(resolvedmodel.MemAlloc.UseType),
			alloc.Child[lean.Option[checkedmodel.Value]](resolvedmodel.MemAlloc.UseCount)),
		free.Call(checkedmodel.MemFree, free.Field(resolvedmodel.MemFree.UseSpan), free.Child[checkedmodel.Value](resolvedmodel.MemFree.UsePointer)),
		f.For[resolvedmodel.MemPtr]().Compute(checkedmodel.MemPtr),
		gep.Call(checkedmodel.MemGep, gep.Field(resolvedmodel.MemGep.UseSpan), gep.Child[checkedmodel.Value](resolvedmodel.MemGep.UsePointer),
			gep.Child[lean.Option[checkedmodel.Value]](resolvedmodel.MemGep.UseIndex), gep.Field(resolvedmodel.MemGep.UsePath)),
		cast.Call(checkedmodel.MemCast, cast.Field(resolvedmodel.MemCast.UseSpan), cast.Child[checkedmodel.Value](resolvedmodel.MemCast.UsePointer),
			cast.Field(resolvedmodel.MemCast.UseType)),
		load.Call(checkedmodel.MemLoad, load.Field(resolvedmodel.MemLoad.UseSpan), load.Child[checkedmodel.Value](resolvedmodel.MemLoad.UsePointer)),
		store.Call(checkedmodel.MemStore, store.Field(resolvedmodel.MemStore.UseSpan),
			store.Child[checkedmodel.Value](resolvedmodel.MemStore.UsePointer), store.Child[checkedmodel.Value](resolvedmodel.MemStore.UseValue)),
		call.Call(checkedmodel.CallLocal, call.Field(resolvedmodel.CallLocal.UseSpan), call.Field(resolvedmodel.CallLocal.UseKey),
			call.Child[lean.List[checkedmodel.Value]](resolvedmodel.CallLocal.UseArguments)),
	)
}
