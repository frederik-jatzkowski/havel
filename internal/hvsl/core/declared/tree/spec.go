//go:build gosetta

package declaredtree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/kind"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/model"
	"github.com/frederik-jatzkowski/havel/internal/hvsl/core/resolved/tree"
)

func Spec() *gosetta.AttrTreeSpec[kind.Kind] {
	f := gosetta.Attributes().TreeFactory[kind.Kind]()

	return f.From(resolvedtree.Spec(), "Kind",
		f.On[resolvedmodel.BuiltinType](),
		f.On[resolvedmodel.Struct](),
		f.On[resolvedmodel.Function](),
		f.On[resolvedmodel.Parameter](),
		f.On[resolvedmodel.Let](),
	)
}
