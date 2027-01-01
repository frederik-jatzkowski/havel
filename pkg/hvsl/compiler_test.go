package hvsl

import (
	"bytes"
	"testing"

	"github.com/frederik-jatzkowski/havel/internal/hviltest"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

// knownFailures are caused by the defects of this compiler, which are listed in DEFECTS.md.
var knownFailures = []string{
	"call/error_additional_argument",                   // HVSL-4
	"call/error_missing_argument",                      // HVSL-4
	"complex/mark_and_sweep",                           // HVSL-17
	"complex/slice",                                    // HVSL-17
	"complex/sort",                                     // HVSL-17
	"debug/error_struct",                               // HVSL-8
	"debug/error_void",                                 // HVSL-8
	"literal/error_more_than_64_bits",                  // HVSL-16
	"literal/error_too_big_16",                         // HVSL-10
	"literal/error_too_big_32",                         // HVSL-10
	"literal/error_too_big_8",                          // HVSL-10
	"literal/happy_leading_zeros",                      // HVSL-11
	"mem/alloc/error_count_type",                       // HVSL-17
	"mem/alloc/error_out_of_memory",                    // HVSL-17
	"mem/alloc/happy_computed_count",                   // HVSL-17
	"mem/alloc/happy_count",                            // HVSL-17
	"mem/alloc/happy_count_zero",                       // HVSL-17
	"mem/alloc/happy_zeroed_after_free",                // HVSL-17
	"mem/cast/error_expression_as_type",                // HVSL-17
	"mem/cast/error_result_type",                       // HVSL-17
	"mem/cast/error_unknown_type",                      // HVSL-17
	"mem/cast/happy_free",                              // HVSL-17
	"mem/cast/happy_header",                            // HVSL-17
	"mem/cast/happy_little_endian",                     // HVSL-17
	"mem/cast/happy_no_padding",                        // HVSL-17
	"mem/cast/happy_null",                              // HVSL-17
	"mem/cast/happy_pointer_type",                      // HVSL-17
	"mem/free/error_result",                            // HVSL-17
	"mem/free/happy_001",                               // HVSL-17
	"mem/free/happy_does_not_follow_pointers",          // HVSL-17
	"mem/free/happy_inner_pointers",                    // HVSL-17
	"mem/free/happy_reuse_in_loop",                     // HVSL-17
	"mem/gep/error_index_of_integer",                   // HVSL-17
	"mem/gep/error_index_type",                         // HVSL-17
	"mem/gep/error_two_indices",                        // HVSL-17
	"mem/gep/error_unknown_field",                      // HVSL-18
	"mem/gep/error_unknown_inner_field",                // HVSL-18
	"mem/gep/happy_after_last_element",                 // HVSL-17
	"mem/gep/happy_index",                              // HVSL-17
	"mem/gep/happy_index_and_field",                    // HVSL-17
	"mem/gep/happy_index_from_later_element",           // HVSL-17
	"mem/gep/happy_row_of_pointers",                    // HVSL-17
	"mem/load_store/error_store_result",                // HVSL-8
	"mem/load_store/happy_neighbours_unchanged",        // HVSL-17
	"mem/load_store/happy_struct",                      // HVSL-17
	"names/error_not_visible_after_for",                // HVSL-5
	"names/error_not_visible_after_if",                 // HVSL-5
	"names/error_not_visible_in_else",                  // HVSL-5
	"names/error_type_as_value",                        // HVSL-12
	"names/error_unknown_type",                         // HVSL-18
	"names/happy_outer_before_shadowing",               // HVSL-5
	"names/happy_same_name_in_sibling_bodies",          // HVSL-5
	"names/happy_shadowing",                            // HVSL-5
	"program/error_empty",                              // HVSL-2
	"program/error_main_is_type",                       // HVSL-2
	"program/error_main_parameter",                     // HVSL-2
	"program/error_main_result",                        // HVSL-2
	"program/error_no_main",                            // HVSL-2
	"statements/end/error_computed_condition",          // HVSL-3
	"statements/end/error_else_if_without_else",        // HVSL-3
	"statements/end/error_empty",                       // HVSL-3
	"statements/end/error_if_without_else",             // HVSL-3
	"statements/end/error_loop",                        // HVSL-3
	"statements/end/error_one_branch",                  // HVSL-3
	"statements/end/error_statement_after_return",      // HVSL-3
	"statements/for/error_condition",                   // HVSL-6
	"statements/for/error_let_step",                    // HVSL-7
	"statements/for/error_return_step",                 // HVSL-7
	"statements/for/happy_step_uses_shadowed_variable", // HVSL-5
	"statements/return/error_void_value",               // HVSL-9
	"syntax/error_empty_condition",                     // HVSL-19
	"syntax/error_keyword_as_name",                     // HVSL-19
	"syntax/error_trailing_comma_arguments",            // HVSL-19
	"syntax/error_trailing_comma_fields",               // HVSL-19
	"syntax/error_trailing_comma_parameters",           // HVSL-19
	"syntax/happy_comment_at_end",                      // HVSL-15
	"syntax/happy_keyword_prefix",                      // HVSL-14
	"types/error_contains_itself",                      // HVSL-13
	"types/error_contains_itself_indirectly",           // HVSL-13
	"types/happy_empty_struct",                         // HVSL-17
}

// TestCompiler_VirtualMachine compiles and runs the fixtures. Without the generation of HVIL (HVSL-1), it only checks
// that valid programs are accepted and that invalid ones are rejected at the right position.
func TestCompiler_VirtualMachine(t *testing.T) {
	hviltest.RunHVSL(t, "./testdata", "src.hvsl", knownFailures, func(path string, source []byte) (*bytecode.P, error) {
		if _, err := NewCompiler().Compile(path, bytes.NewReader(source)); err != nil {
			return nil, err
		}

		return nil, hviltest.ErrNotGenerated
	})
}
