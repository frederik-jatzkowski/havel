# Havel Assembly Specification

Havel assembly is the symbolic form of [bytecode](../SPEC.md). It adds labels to the VM instructions and handles their encoding. Compilers build assembly programs through the Go package `assembly`. There is a textual form for reading, but no parser for it.

Departures of the implementation from this document are listed in [DEFECTS.md](../../../../DEFECTS.md).

## 1. Program

An assembly program (`assembly.P`) consists of:

- **static data**: an ordered list of data items
- **code**: an ordered list of instructions and labels

Execution starts at the first instruction. Code and static data may be added in any order relative to each other.

## 2. Textual form

`(*P).String()` renders a program. Each item is on its own line, and items other than labels are indented by two spaces.

```
.static
  5 (8 byte)
  &main.entry

.code
  jump_to_label main.entry
main.entry (pc 1):
  static_ptr r31 0
  load_64 r31 r31
  debug_dump r31
  lit8 r31 0
  exit r31
```

Registers are written `pc`, `sp`, and `r2` to `r31`. Numbers are unsigned and decimal. The address after a label name is the address the label resolves to.

## 3. Labels

A label names the address of the instruction that follows it. It produces no bytecode.

- Label names are arbitrary strings and must be unique within the program.
- A label may be used before it is defined.
- Using an undefined label is an error.
- The HVIL compiler names labels `<function>.<block>`.

## 4. Static data

| Go method | Text | Bytes emitted |
| --- | --- | --- |
| `AddSLit(size, value)` | `value (size byte)` | `value` in `size` bytes, little-endian; `size` is 1, 2, 4 or 8 |
| `AddSLabel(label)` | `&label` | The address of `label` in 8 bytes, little-endian |

Items are packed in order without padding. The first item is at offset 0 of the VM's static data allocation.

## 5. Instructions

### 5.1 Direct instructions

These take a VM opcode and its operands and produce exactly one word. Their effects are defined in the [VM specification](../SPEC.md#5-instructions).

| Go method | Text | VM format | Opcodes |
| --- | --- | --- | --- |
| `AddI0R(op, pos)` | `op` | `N` | `debug_stack_push`, `debug_stack_pop` |
| `AddI1R(op, a, pos)` | `op a` | `R` | `exit`, `debug_dump`, `free` |
| `AddI1RLit(op, a, imm, pos)` | `op a imm` | `RI` | `static_ptr`, `stack_ptr` |
| `AddI2R(op, a, b, pos)` | `op a b` | `RR` | `alu_move`, `alloc`, `store_*`, `load_*` |
| `AddI3R(op, a, b, c, pos)` | `op a b c` | `RRR` | Other `alu_*`, `copy` |

The caller must choose an opcode that fits the method. This is not checked.

### 5.2 Symbolic instructions

| Go method | Text | Words | Meaning |
| --- | --- | --- | --- |
| `AddLabel(name, pos)` | `name (pc n):` | 0 | Defines a label |
| `AddJumpToLabel(label, pos)` | `jump_to_label label` | 1 | `jump_relative` to the label |
| `AddJumpToLabelIf(a, label, pos)` | `jump_to_label_if a label` | 1 | `jump_relative_if` to the label, with condition `a` |
| `AddLoadLabel(a, label, pos)` | `load_label a label` | 3 | `lit64` with the address of the label |
| `AddCall(a, frameSize, pos)` | `call a frameSize` | 1 | `call` to the address in `a` |
| `AddLit(a, size, value, pos)` | `lit8`, `lit16`, `lit32` or `lit64`, then `a value` | 1, 1, 2, 3 | Loads `value`; `size` is 1, 2, 4 or 8 bytes |

The offset of a jump is the address of the label minus the address of the jump.

## 6. Assembling

`(*P).Assemble()` produces a bytecode program in two passes:

1. Every label is given the total length in words of all instructions before it.
2. Instructions and static data are encoded in order, with labels replaced by their addresses or offsets.

The `pos` argument of an instruction is recorded once for every word it produces, so that every address has a source position.

Assembling fails with an error in these cases:

| Condition | Limit |
| --- | --- |
| Label undefined or defined twice | - |
| Jump offset out of range | -32768 to 32767 words |
| Frame size of a call out of range | 0 to 65535 bytes |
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

The first two entries of the initial frame are unused.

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

This continues at the instruction after the `call`, as described in the [VM specification](../SPEC.md#51-control).
