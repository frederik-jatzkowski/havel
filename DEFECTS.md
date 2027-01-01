# Known Defects

This file lists where the implementation departs from the specifications:

- [HVSL](pkg/hvsl/SPEC.md)
- [HVIL](pkg/hvil/SPEC.md)
- [Bytecode VM](pkg/architecture/virtualmachine/SPEC.md)
- [Assembly](internal/backend/virtualmachine/assembly/SPEC.md)

An entry should be removed when the defect is fixed.

## HVSL compiler

These defects are in `pkg/hvsl`.

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| HVSL-1 | Programs are lowered to HVIL | Not implemented. The compiler stops after resolving names and types. | `program/program.go` |
| HVSL-2 | `main` exists and has no parameters and no result | Not checked | `program/program.go` |
| HVSL-3 | The end of a function with a result must not be reachable | Not checked | `functions/function.go` |
| HVSL-4 | The number of arguments equals the number of parameters | Missing arguments are accepted, and additional ones cause a panic | `call/local.go` |
| HVSL-5 | The body of an `if`, `else` or `for` has its own scope | All variables of a function share one scope. They are visible after the body, and equal names in separate or nested bodies are rejected. | `controlflow` |
| HVSL-6 | The condition of a `for` has type `bool` | Not checked | `controlflow/for.go` |
| HVSL-7 | The step of a `for` is an expression or `debug.dump` | `let` and `return` are accepted | `controlflow/for.go` |
| HVSL-8 | `debug.dump` takes neither a struct nor an expression without a value | Not checked | `debug/dump.go` |
| HVSL-9 | `return` has no expression in a function without a result | An expression without a value is accepted | `statements/return.go` |
| HVSL-10 | The value of `literal.uint` must fit in its type | Not checked | `literal/uint.go` |
| HVSL-11 | Leading zeros have no effect | The number is read as octal. `010` is 8, and `09` is an error. | `literal/uint.go` |
| HVSL-12 | The name of a type cannot be used as a value | It is accepted | `mem/ident.go` |
| HVSL-13 | A struct cannot contain itself as a value | Not checked | `types/struct.go` |
| HVSL-14 | Identifiers may contain keywords | An identifier that starts with a keyword, such as `format`, is split into two tokens | `token/tokenizer.go` |
| HVSL-15 | A comment may end at the end of the file | It is a syntax error without a line break | `token/tokenizer.go` |
| HVSL-16 | Errors state their position | Missing for numbers that are too big | `literal/uint.go` |
| HVSL-17 | `mem.alloc` can take a number of elements, `mem.gep` can take an index, and `mem.free` and `mem.cast` exist | Not implemented. All four are syntax errors. | `mem`, `token/tokenizer.go` |

## Old HVIL compiler

These defects are in `pkg/hvil`, which HVSL and `havel hvil dump` still use. They will not be fixed there. The compiler in `internal/hvil` does not have them. The fixtures that fail because of them are listed in `pkg/hvil/compiler_test.go`.

### Wrong results

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| HVIL-1 | `mem.ptr(x[i])` returns the address of the selected field | Returns the address of `x` | `mem/ptr.go` |
| HVIL-2 | A constant index of `mem.element_ptr` counts elements | It is added as a byte offset | `mem/element_ptr.go` |
| HVIL-3 | Composites of any size can be passed as arguments | For 1, 2, 4 and 8 bytes the contents are used as the source address, which faults or copies wrong data | `call/helpers.go`, `var_read.go` |
| HVIL-4 | A global number initializer must fit its type | The value is truncated silently | `global/initializer_literal.go` |
| HVIL-5 | `byte` means `1 byte` | A global `x : byte = 1` emits no data, which shifts all later globals | `global/initializer_literal.go` |
| HVIL-6 | The result of `mem.sizeof` must fit the target type | The value is truncated silently | `mem/sizeof.go` |
| HVIL-7 | Exceeding an address limit is a compile error | Offsets of variables and globals wrap around at 65536 | `stack/decl.go`, `global/decl.go` |
| HVIL-8 | A leading zero has no meaning, so `010` is 10 | Read as octal: `010` is 8, and `09` is an error | `literal/scalar.go` and other number fields |

### Invalid programs accepted

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| HVIL-9 | `alu.eq`, `mem.store` and `debug.dump` reject composite operands | Accepted by the type checker. Up to 8 bytes the contents are used as a number; above that the address is used, or `mem.store` fails in code generation. | `alu/eq.go`, `mem/store.go`, `debug/dump.go` |
| HVIL-10 | A path into the empty composite `{}` is an error | Accepted | `types/composite.go` |
| HVIL-11 | `main` has no parameters | Parameters are accepted and hold unspecified values | `program.go` |
| HVIL-19 | `mem`, `alu`, `call`, `debug`, `byte`, `ref` and `self` are keywords | They are accepted as names | `token/tokenizer.go` |
| HVIL-20 | Errors name the expected type first | For arguments of `call.local`, they are swapped | `call/local.go` |

### Valid programs rejected

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| HVIL-12 | Composites of any size can be passed as arguments | Sizes 0, 3, 5, 6 and 7 fail in code generation with `unsupported size` | `var_read.go` |
| HVIL-13 | Identifiers may begin with a keyword, like `iffy` or `returned` | The keyword is split off, which gives a syntax error | `token/tokenizer.go` |
| HVIL-14 | A comment may end at the end of the file | A final newline is required | `token/tokenizer.go` |

### Panics and diagnostics

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| HVIL-15 | Scalar sizes other than 1, 2, 4 and 8 are compile errors | The compiler panics | `types/scalar.go` |
| HVIL-16 | A register used in its own definition is not found | The compiler panics | `instruction.go` |
| HVIL-17 | A spill address above 65535 is a compile error | The compiler panics | `block/block.go` |
| HVIL-18 | Errors state their position | Missing for path errors in `mem.element_ptr` and for numbers that do not fit in 64 bits; given twice for redeclared functions, blocks, parameters and locals | various |

## Old assembler

These defects are in `pkg/architecture/virtualmachine/assembly`, which only the old HVIL compiler still uses. The assembler in `internal/backend/virtualmachine/assembly` does not have them.

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| ASM-1 | `lit16` stores the high byte in byte 2 and the low byte in byte 3 | The value is written starting at byte 3, past the end of the word. Only the low byte survives, so 513 loads as 1. This affects every `2 byte` literal in HVIL functions. | `i_lit.go` |
| ASM-2 | An undefined label is an error | It resolves to address 0 | `p.go` |
| ASM-3 | A label defined twice is an error | The last definition wins | `p.go` |
| ASM-4 | A jump offset out of range is an error | The assembler panics | `i_jump_to_label.go`, `i_jump_to_label_if.go` |
| ASM-5 | A frame size above 65535 is an error | It is truncated to 16 bits | `i_call.go` |
| ASM-6 | An invalid literal size is an error | Panics in code; emits zeros in static data | `i_lit.go`, `s_lit.go` |
| ASM-7 | A literal value too large for its size is an error | It is truncated | `i_lit.go`, `s_lit.go` |

## Tests

| ID | Defect |
| --- | --- |
| TEST-2 | The HVIL tokenizer test expects a `=>` token that is not part of the language |
| TEST-3 | The tokenizer test in `pkg/hvsl` does not compile, because it imports an internal package of `pkg/hvil` |
| TEST-4 | The HVSL fixture `complex/collatz` multiplies odd numbers by 3 without adding 1, so it never gets to 1 before the stack overflows. Its expected output belongs to a HVIL fixture that starts at 13 instead of 214. |
| TEST-5 | In the HVSL fixture `complex/binary_tree`, `constructor_NodeOption_Some` sets `present` to `literal.false`, so the tree always looks empty. Its expected output is that of `complex/collatz`. |
