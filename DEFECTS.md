# Known Defects

This file lists where the implementation departs from the specifications:

- [HVIL](pkg/hvil/SPEC.md)
- [Bytecode VM](pkg/architecture/virtualmachine/SPEC.md)
- [Assembly](pkg/architecture/virtualmachine/assembly/SPEC.md)

An entry should be removed when the defect is fixed.

## HVIL compiler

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

## Assembler

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| ASM-1 | `lit16` stores the high byte in byte 2 and the low byte in byte 3 | The value is written starting at byte 3, past the end of the word. Only the low byte survives, so 513 loads as 1. This affects every `2 byte` literal in HVIL functions. | `i_lit.go` |
| ASM-2 | An undefined label is an error | It resolves to address 0 | `p.go` |
| ASM-3 | A label defined twice is an error | The last definition wins | `p.go` |
| ASM-4 | A jump offset out of range is an error | The assembler panics | `i_jump_to_label.go`, `i_jump_to_label_if.go` |
| ASM-5 | A frame size above 65535 is an error | It is truncated to 16 bits | `i_call.go` |
| ASM-6 | An invalid literal size is an error | Panics in code; emits zeros in static data | `i_lit.go`, `s_lit.go` |
| ASM-7 | A literal value too large for its size is an error | It is truncated | `i_lit.go`, `s_lit.go` |

## Virtual machine

| ID | Specified | Actual | Location |
| --- | --- | --- | --- |
| VM-1 | Every fault returns an error from `Execute` | An unknown opcode is reported, but `Execute` returns `nil` | `vm.go` |
| VM-2 | `free` faults for handles 0 and 1 | It releases the static data or the stack, and later accesses fault | `heap.go` |
| VM-3 | `copy` uses all 64 bits of the size | Only the low 32 bits are used | `vm.go` |
| VM-4 | Fault reports go to the configured `stderr` | They go to the standard error of the process | `vm.go` |
| VM-5 | `exit` sets the exit code | The code is stored but cannot be read by callers | `vm.go` |
| VM-6 | An allocation that cannot be satisfied is a fault | It can terminate the whole process if the host runs out of memory | `heap.go` |

## Tests

| ID | Defect |
| --- | --- |
| TEST-1 | The HVIL fixture `complex/linked_list_map` expects `/` as path separator and fails on Windows |
| TEST-2 | The HVIL tokenizer test expects a `=>` token that is not part of the language |
| TEST-3 | The tokenizer test in `pkg/hvsl` does not compile, because it imports an internal package of `pkg/hvil` |
