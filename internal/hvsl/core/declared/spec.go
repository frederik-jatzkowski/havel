//go:build gosetta

// Package declared publishes the kind of each declaration by its key.
package declared

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/declared/tree"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/kind"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
)

func Spec() *gosetta.AttrSpec {
	f := gosetta.Attributes().PassFactory(declaredtree.Spec(), resolved.Spec())

	return f.Pass(f.Rules(
		f.For[resolvedmodel.BuiltinType]().Use(kind.Type).IndexBy(resolvedmodel.BuiltinType.UseKey),
		f.For[resolvedmodel.Struct]().Use(kind.Type).IndexBy(resolvedmodel.Struct.UseKey),
		f.For[resolvedmodel.Function]().Use(kind.Function).IndexBy(resolvedmodel.Function.UseKey),
		f.For[resolvedmodel.Parameter]().Use(kind.Variable).IndexBy(resolvedmodel.Parameter.UseKey),
		f.For[resolvedmodel.Let]().Use(kind.Variable).IndexBy(resolvedmodel.Let.UseKey),
	))
}
