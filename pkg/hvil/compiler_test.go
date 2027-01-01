package hvil

import (
	"bytes"
	"testing"

	"github.com/frederik-jatzkowski/havel/internal/hviltest"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

// knownFailures are caused by the defects of this compiler, which are listed in DEFECTS.md.
var knownFailures = []string{
	"alu/eq/error_composite",                        // HVIL-9
	"basics/names/error_block_redeclared",           // HVIL-18
	"basics/names/error_function_redeclared",        // HVIL-18
	"basics/names/error_local_redeclares_parameter", // HVIL-18
	"basics/names/error_parameter_redeclared",       // HVIL-18
	"basics/names/error_register_in_own_definition", // HVIL-16
	"basics/names/error_reserved_mem",               // HVIL-19
	"basics/names/error_reserved_self",              // HVIL-19
	"basics/names/happy_keyword_prefix",             // HVIL-13
	"basics/registers/happy_across_call",            // ASM-1
	"basics/registers/happy_twenty",                 // ASM-1
	"basics/registers/happy_twenty_across_calls",    // ASM-1
	"basics/syntax/happy_comment_at_end",            // HVIL-14
	"basics/types/error_dump_composite",             // HVIL-9
	"basics/types/error_scalar_size",                // HVIL-15
	"functions/basics/error_main_parameters",        // HVIL-11
	"functions/parameters/happy_composite_sizes",    // HVIL-3 and HVIL-12
	"literal/error_global_too_big",                  // HVIL-4
	"literal/error_more_than_64_bits",               // HVIL-18
	"literal/happy_leading_zeros",                   // HVIL-8
	"literal/happy_two_bytes",                       // ASM-1
	"memory/composites/error_element_field",         // HVIL-18
	"memory/composites/error_empty_field",           // HVIL-10
	"memory/composites/happy_constant_index",        // HVIL-1 and HVIL-2
	"memory/composites/happy_field_address",         // HVIL-1
	"memory/composites/sizeof/error_too_big",        // HVIL-6
	"memory/composites/sizeof/happy_discarded",      // ASM-1
	"memory/global/happy_short_byte",                // HVIL-5
	"memory/heap/store/error_composite",             // HVIL-9
}

func TestCompiler_VirtualMachine(t *testing.T) {
	hviltest.RunOld(t, "./testdata", "src.hvil", knownFailures, func(path string, source []byte) (*bytecode.P, error) {
		program, err := NewCompiler().Compile(path, bytes.NewReader(source))
		if err != nil {
			return nil, err
		}

		output, err := program.GenerateVirtualMachineAssembly()
		if err != nil {
			return nil, err
		}

		return output.Assemble()
	})
}
