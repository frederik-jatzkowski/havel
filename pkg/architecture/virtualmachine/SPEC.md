# Havel Bytecode Virtual Machine Specification

The Havel virtual machine (VM) is a register machine that executes bytecode programs. This document defines the bytecode format, the machine state and the effect of every instruction.

Related documents:

- [Assembly specification](../../../internal/backend/virtualmachine/assembly/SPEC.md): the symbolic form from which bytecode is produced
- [HVIL specification](../../hvil/SPEC.md): the language compiled to this VM
- [Defects](../../../DEFECTS.md): places where the implementation departs from these specifications

## 1. Program

A bytecode program has three parts:

| Part | Contents |
| --- | --- |
| Instructions | A sequence of 32-bit words |
| Static data | A byte sequence, copied into memory when execution starts |
| Positions | One source position (file, line, column) for each instruction word, used for diagnostics |

An *address* is a zero-based index into the instruction words, not a byte offset.

## 2. Machine state

### 2.1 Registers

There are 32 registers of 64 bits, numbered 0 to 31.

| Number | Name | Role |
| --- | --- | --- |
| 0 | `pc` | Address of the current instruction |
| 1 | `sp` | Stack pointer |
| 2 to 31 | `r2` to `r31` | No special role in the VM |

`pc` and `sp` can be used as operands of any instruction. Writing `pc` transfers control (see [section 4](#4-execution)).

Registers have no type. An instruction that produces a value narrower than 64 bits sets the upper bits of its destination to zero.

### 2.2 Memory

Memory is a table of *allocations*. Each is a byte array identified by a 32-bit *handle*.

| Handle | Contents | Size |
| --- | --- | --- |
| 0 | Static data | Size of the program's static data |
| 1 | Stack | Chosen when the VM is created |
| 2 and up | Heap | Chosen by `alloc` |

Instructions are not part of memory. Static data is writable. Multi-byte values are little-endian, and no alignment is required.

### 2.3 Pointers

A pointer is a 64-bit value:

| Bits | Contents |
| --- | --- |
| 63 to 32 | Handle |
| 31 to 0 | Byte offset within the allocation |

Integer addition to a pointer changes its offset, as long as the lower 32 bits do not overflow.

An access of `n` bytes at a pointer is valid if the handle refers to a live allocation and the bytes from `offset` to `offset + n - 1` lie inside it. Any other access is a fault.

### 2.4 Trace stack

The VM keeps a stack of source positions for diagnostics. It has no effect on the results of a program.

## 3. Instruction encoding

Byte 0 is the lowest-order byte of an instruction word. It always holds the opcode. Unused bytes are zero.

| Format | Byte 0 | Byte 1 | Byte 2 | Byte 3 | Further words |
| --- | --- | --- | --- | --- | --- |
| `N` | opcode | - | - | - | - |
| `R` | opcode | `a` | - | - | - |
| `RR` | opcode | `a` | `b` | - | - |
| `RRR` | opcode | `a` | `b` | `c` | - |
| `RI` | opcode | `a` | `imm`, low byte | `imm`, high byte | - |
| `J` | opcode | `a` or - | `off`, low byte | `off`, high byte | - |
| `L8` | opcode | `a` | `imm` | - | - |
| `L16` | opcode | `a` | `imm`, **high** byte | `imm`, **low** byte | - |
| `L32` | opcode | `a` | - | - | 1 word: `imm` |
| `L64` | opcode | `a` | - | - | 2 words: `imm`, low word first |

`a`, `b` and `c` are register numbers from 0 to 31. `imm` is unsigned. `off` is a signed 16-bit number. Note that `L16` stores its bytes in the opposite order to `RI`.

## 4. Execution

### 4.1 Start

Execution starts from this state:

- `pc` is 0.
- `sp` is the pointer with handle 1 and offset 0.
- Memory holds only the static data and a zeroed stack.
- The trace stack is empty.
- The contents of `r2` to `r31` are unspecified.

### 4.2 Step

Each step executes the instruction at address `pc`. Afterwards `pc` is increased by the length of the instruction in words, unless its description says otherwise.

The increase happens after the instruction has written its destination. An ordinary one-word instruction that writes `pc` therefore continues at the written value *plus one*.

### 4.3 End

Execution ends normally with `exit`, which sets the exit code, or abnormally with a fault.

### 4.4 Faults

A fault ends execution immediately. Its causes are:

| Cause | Instructions |
| --- | --- |
| Invalid memory access | loads, stores, `copy`, `call` |
| Division by zero | `alu_div_*`, `alu_mod_*` |
| Invalid release | `free` |
| Allocation that cannot be satisfied | `alloc` |
| Empty trace stack | `debug_stack_pop` |
| `pc` outside the program, unknown opcode, or a register number above 31 | any |

On a fault the VM reports the address and cause, followed by the positions on the trace stack from the outermost to the innermost, and last the position of the faulting instruction. The caller of the VM always receives an error.

## 5. Instructions

`a`, `b` and `c` stand for the contents of the registers named by the operands. `a :=` writes the register. `M_n[p]` is the `n`-bit memory value at pointer `p`. `x mod 2^n` keeps the low `n` bits.

### 5.1 Control

| Opcode | Name | Format | Effect |
| --- | --- | --- | --- |
| 0 | `unknown` | - | Not a valid instruction. Faults. |
| 1 | `exit` | `R` | Ends execution with exit code `a` |
| 2 | `jump_relative` | `J` | `pc := pc + off` |
| 3 | `jump_relative_if` | `J` | `pc := pc + off` if the lowest bit of `a` is 1, otherwise `pc := pc + 1` |
| 4 | `call` | `RI` | See below |

Jump offsets are relative to the address of the jump itself.

`call` takes the target address in `a` and the frame size of the caller in `imm`:

1. `M_64[sp + imm + 8] := sp`
2. `sp := sp + imm`
3. `M_64[sp] := pc`, the address of the `call` itself
4. `pc := a`, with no further increase

There is no return instruction. A callee returns by loading the saved address into `pc` with `load_64`. Because `pc` is increased afterwards, execution continues at the instruction after the `call`. The caller then restores `sp` from the word at `sp + 8`.

### 5.2 Literals

| Opcode | Name | Format | Length in words | Effect |
| --- | --- | --- | --- | --- |
| 5 | `lit8` | `L8` | 1 | `a := imm` |
| 6 | `lit16` | `L16` | 1 | `a := imm` |
| 7 | `lit32` | `L32` | 2 | `a := imm` |
| 8 | `lit64` | `L64` | 3 | `a := imm` |

All other instructions are one word long.

### 5.3 Debugging

| Opcode | Name | Format | Effect |
| --- | --- | --- | --- |
| 9 | `debug_dump` | `R` | Writes `<position> register content: <a>` and a newline to standard output, with `a` as an unsigned decimal number |
| 10 | `debug_stack_push` | `N` | Pushes the position of this instruction onto the trace stack |
| 11 | `debug_stack_pop` | `N` | Pops the trace stack |

### 5.4 Arithmetic and logic

These use format `RRR`, except for `alu_move`. Each arithmetic operation has four variants for operand widths of 8, 16, 32 and 64 bits.

| Opcodes (8, 16, 32, 64 bits) | Names | Effect at width `n` |
| --- | --- | --- |
| 12, 13, 14, 15 | `alu_add_u8` ... `alu_add_u64` | `a := (b + c) mod 2^n` |
| 16, 17, 18, 19 | `alu_sub_u8` ... `alu_sub_u64` | `a := (b - c) mod 2^n` |
| 20, 21, 22, 23 | `alu_mul_u8` ... `alu_mul_u64` | `a := (b * c) mod 2^n` |
| 24, 25, 26, 27 | `alu_div_u8` ... `alu_div_u64` | `a :=` quotient of `b mod 2^n` by `c mod 2^n`, rounded down |
| 28, 29, 30, 31 | `alu_mod_u8` ... `alu_mod_u64` | `a :=` remainder of `b mod 2^n` by `c mod 2^n` |

Division and remainder fault if `c mod 2^n` is 0.

| Opcode | Name | Format | Effect |
| --- | --- | --- | --- |
| 32 | `alu_lt_u` | `RRR` | `a := 1` if `b < c`, otherwise 0 |
| 33 | `alu_eq` | `RRR` | `a := 1` if `b = c`, otherwise 0 |
| 34 | `alu_move` | `RR` | `a := b` |

These three always use all 64 bits, and comparisons are unsigned. Narrower values compare correctly because their upper bits are zero.

### 5.5 Memory

| Opcode | Name | Format | Effect |
| --- | --- | --- | --- |
| 35 | `alloc` | `RR` | Allocates `b` zeroed bytes; `a :=` pointer to offset 0 of the new allocation |
| 36 | `free` | `R` | Releases the allocation with the handle of pointer `a` |
| 37 | `static_ptr` | `RI` | `a :=` pointer with handle 0 and offset `imm` |
| 38 | `stack_ptr` | `RI` | `a :=` pointer with handle 1 and offset `offset(sp) + imm` |
| 39, 40, 41, 42 | `store_8`, `store_16`, `store_32`, `store_64` | `RR` | `M_n[a] := b mod 2^n` |
| 43, 44, 45, 46 | `load_8`, `load_16`, `load_32`, `load_64` | `RR` | `a := M_n[b]` |
| 47 | `copy` | `RRR` | Copies `c` bytes from pointer `b` to pointer `a` |

- **`alloc`** reuses the most recently released handle, or takes the next unused one if there is none. A stale pointer can therefore refer to a newer allocation. Allocations of size 0 are valid. All live heap allocations together may use at most 1 GiB, where each one counts with its size plus 64 bytes.
- **`free`** ignores the offset of the pointer. It faults if the handle does not refer to a live heap allocation. This includes handles 0 and 1.
- **`copy`** behaves as if the whole source were read before anything is written, so the regions may overlap. Both regions must be valid for all `c` bytes.

## 6. Go interface

| Item | Meaning |
| --- | --- |
| `virtualmachine.New(stackSize, stdin, stdout, stderr)` | Creates a VM with a stack of `stackSize` bytes |
| `(*VM).Execute(p)` | Runs a program from the start state; returns an error if it faults |
| `(*VM).ExitCode()` | The exit code of the last program |
| `bytecode.P` | A program: `Instructions`, `StaticData`, `Positions` |
| `bytecode.I`, `bytecode.OP`, `bytecode.R` | Instruction word, opcode and register number |

`debug_dump` writes to `stdout`. Fault reports go to both `stdout` and `stderr`. No instruction reads `stdin`. A VM can execute several programs in succession.
