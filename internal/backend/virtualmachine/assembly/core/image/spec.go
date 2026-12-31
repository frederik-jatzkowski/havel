//go:build gosetta

// Package image is the encoded program. Each word keeps its span.
package image

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

	"github.com/frederik-jatzkowski/havel/internal/build"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	image, word := f.Sort("Image"), f.Sort("Word")

	return f.Spec(image,
		f.Record(image, f.Field[lean.List[uint8]]("Static"), f.ListField("Words", word)),
		f.Record(word, f.Span(), f.Field[uint32]("Value")),
	)
}
