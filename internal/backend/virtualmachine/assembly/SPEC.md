# Havel Assembly Specification

Havel assembly is the symbolic form of [bytecode](../../../../pkg/architecture/virtualmachine/SPEC.md). It adds labels to the VM instructions and handles their encoding. The assembler takes a text file or an AST from a compiler, and both get the same checks.

The old HVIL compiler in `pkg/hvil` still uses the package `pkg/architecture/virtualmachine/assembly`. Its departures from this document are listed in [DEFECTS.md](../../../../DEFECTS.md).

## 1. Program

An assembly program consists of:

- **static data**: an ordered list of data items
- **code**: an ordered list of instructions and labels

Execution starts at the first instruction.

## 2. Text

```
.static
  5 (8 byte)
  &main.entry

.code
main.entry:
  static_ptr r31 0 // the number 5
  load_64 r31 r31
  debug_dump r31
  jump_to_label done
done:
  lit8 r31 0
  exit r31
```

### 2.1 Tokens

At each position the longest match is taken. If two patterns match the same text, the first one in this table wins.

| Token | Pattern |
| --- | --- |
| Section | `.static`, `.code` |
| Special | `byte ( ) : &` |
| Register | `r[0-9]+\|pc\|sp` |
| Name | `[a-zA-Z_][a-zA-Z0-9_.]*` |
| Number | `0b[01]+\|0x[0-9a-f]+\|[0-9]+` |
| Line break | `\n[ \t\r\n]*` |

Spaces, tabs and comments are discarded. A comment starts with `//` and runs to the end of the line.

**Numbers** are unsigned and must fit in 64 bits. Leading zeros have no effect.

### 2.2 Grammar

The grammar is given in EBNF. `[ x ]` is optional, `{ x }` is zero or more repetitions, and quoted text is literal.

```ebnf
program     = [ breaks ] [ static ] ".code" [ breaks ] [ line { breaks line } [ breaks ] ] ;
static      = ".static" [ breaks ] { datum breaks } ;
datum       = NUMBER "(" NUMBER "byte" ")"
            | "&" label ;

line        = label ":"
            | mnemonic { operand } ;
operand     = REGISTER | NUMBER | label ;
label       = NAME | "byte" ;
mnemonic    = NAME | "byte" ;
breaks      = LINE_BREAK { LINE_BREAK } ;
```

Each label and each instruction is on a line of its own. Blank lines and indentation have no meaning. The static section is optional and comes first.

**Registers** are written `pc`, `sp`, and `r2` to `r31`.

## 3. Labels

A label names the address of the instruction that follows it. It produces no bytecode.

- Label names must be unique within the program.
- A label may be used before it is defined.
- Using an undefined label is an error.
- In text, a label may have the name of an instruction, but not of a register.
- The HVIL compiler names labels `<function>.<block>`.

## 4. Static data

| Text | AST | Bytes emitted |
| --- | --- | --- |
| `value (size byte)` | `Number` | `value` in `size` bytes, little-endian; `size` is 1, 2, 4 or 8 |
| `&label` | `LabelAddress` | The address of `label` in 8 bytes, little-endian |

Items are packed in order without padding. The first item is at offset 0 of the VM's static data allocation.

## 5. Instructions

### 5.1 Direct instructions

These are VM instructions with their operands and produce exactly one word. Their effects are defined in the [VM specification](../../../../pkg/architecture/virtualmachine/SPEC.md#5-instructions).

| Text | AST | VM format | Opcodes |
| --- | --- | --- | --- |
| `op` | `NoOperands` | `N` | `debug_stack_push`, `debug_stack_pop` |
| `op a` | `OneRegister` | `R` | `exit`, `debug_dump`, `free` |
| `op a imm` | `RegisterImmediate` | `RI` | `static_ptr`, `stack_ptr` |
| `op a b` | `TwoRegisters` | `RR` | `alu_move`, `alloc`, `store_*`, `load_*` |
| `op a b c` | `ThreeRegisters` | `RRR` | Other `alu_*`, `copy` |

### 5.2 Symbolic instructions

| Text | AST | Words | Meaning |
| --- | --- | --- | --- |
| `name:` | `Label` | 0 | Defines a label |
| `jump_to_label label` | `Jump` | 1 | `jump_relative` to the label |
| `jump_to_label_if a label` | `JumpIf` | 1 | `jump_relative_if` to the label, with condition `a` |
| `load_label a label` | `LoadLabel` | 3 | `lit64` with the address of the label |
| `call a frameSize` | `Call` | 1 | `call` to the address in `a` |
| `lit8 a value`, `lit16`, `lit32`, `lit64` | `Literal` | 1, 1, 2, 3 | Loads `value`; the size is 1, 2, 4 or 8 bytes |

The offset of a jump is the address of the label minus the address of the jump. `jump_relative` and `jump_relative_if` cannot be written directly.

## 6. Assembling

| Go function | Input |
| --- | --- |
| `assembly.Assemble(path, content)` | Text |
| `assembly.AssembleAST(program, source)` | An `ast.Program`, whose spans refer to `source` |

Both return a bytecode program. `assembly.Print` writes an AST as text. The result can be assembled again if the program is valid and its labels can be written as text.

Every word of an instruction gets the position of the instruction. Items without a span get a position with only the path.

Assembling stops at the first error. Errors state their position as `file:line:column`, if the item has a span. The causes are:

| Condition | Limit |
| --- | --- |
| Invalid syntax, unknown instruction or register | - |
| Operands that don't fit the instruction | - |
| Label undefined or defined twice | - |
| Jump offset out of range | -32768 to 32767 words |
| Frame size of a call or offset of a pointer out of range | 0 to 65535 |
| Literal size not 1, 2, 4 or 8 | - |
| Literal value too large for its size | - |

## 7. Conventions

The VM does not enforce the rules in this section. They are shared by the code that the HVIL compiler generates.

### 7.1 Register classes

| Registers | Class |
| --- | --- |
| `r2` to `r7` | Arguments (reserved, currently unused) |
| `r8` to `r15` | Results (reserved, currently unused) |
| `r16` to `r23` | General purpose: hold values across instructions |
| `r24` to `r31` | Scratch: valid only within one HVIL instruction or terminator |

### 7.2 Stack frames

The stack grows towards higher offsets. `sp` points to the start of the current frame.

| Offset from `sp` | Contents |
| --- | --- |
| 0 | Address of the `call` that created the frame (8 bytes) |
| 8 | `sp` of the caller (8 bytes) |
| 16 | Arguments, then local storage |

A program starts by calling `main.entry` with a frame size of 0. This fills the first two entries of the initial frame, which nothing reads.

### 7.3 Calling sequence

All registers except `sp` are caller-saved. A caller with frame size `F` performs these steps:

```
  debug_stack_push
  (save live general purpose registers in the own frame)
  (store arguments at sp + F + 16 and up)
  load_label r31 f.entry
  call r31 F
  stack_ptr r31 8
  load_64 sp r31
  (restore the saved registers)
  debug_stack_pop
```

The register `r31` is an example. The callee returns with:

```
  stack_ptr r31 0
  load_64 pc r31
```

This continues at the instruction after the `call`, as described in the [VM specification](../../../../pkg/architecture/virtualmachine/SPEC.md#51-control).
