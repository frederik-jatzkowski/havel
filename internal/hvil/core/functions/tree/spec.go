//go:build gosetta

package functionstree

import (
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/hvil/ast"
	"github.com/frederik-jatzkowski/havel/internal/hvil/core/functionscope/model"
)

// Spec adds the key of the declaration to each declaration and use.
func Spec() *gosetta.AttrTreeSpec[functionscopemodel.Key] {
	f := gosetta.Attributes().TreeFactory[functionscopemodel.Key]()

	return f.From(ast.Spec(), "Key",
		f.On[ast.Function](),
		f.On[ast.CallLocal](),
		f.On[ast.CallPtr](),
	)
}
