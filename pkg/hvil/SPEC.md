# Havel Intermediate Language (HVIL) Specification

HVIL is the statically typed, block-structured intermediate language of the Havel compiler toolchain.
This document defines the correct behavior of HVIL programs and of the compiler in `internal/hvil` and `internal/compiler/hvilvm`.

The old compiler in `pkg/hvil` is kept until HVSL no longer needs it. Its departures from this document are listed in [DEFECTS.md](../../DEFECTS.md).

Related documents:

- [Bytecode VM specification](../architecture/virtualmachine/SPEC.md): the machine that executes compiled programs
- [Assembly specification](../../internal/backend/virtualmachine/assembly/SPEC.md): the output of the compiler
- [Defects](../../DEFECTS.md): places where an implementation departs from these specifications

## Contents

1. [Example](#1-example)
2. [Lexical structure](#2-lexical-structure)
3. [Grammar](#3-grammar)
4. [Types](#4-types)
5. [Program structure](#5-program-structure)
6. [Names and scopes](#6-names-and-scopes)
7. [Values and instructions](#7-values-and-instructions)
8. [Terminators](#8-terminators)
9. [Operations](#9-operations)
10. [Memory model and execution](#10-memory-model-and-execution)
11. [Compilation and limits](#11-compilation-and-limits)

## 1. Example

```hvil
// Computes 5 + 3 in a function that returns its result through a pointer.
declare (
    three : 1 byte = 3
);

func main() {
    declare (
        result : 1 byte
    );

    block entry {
        $five : 1 byte = 5;
        $result_ptr : ref = mem.ptr(result);
        call.local.add($five, three, $result_ptr);
        debug.dump(result);
    } return;
}

func add(a : 1 byte, b : 1 byte, result_ptr : ref) {
    block entry {
        $sum : 1 byte = alu.add_u(a, b);
        mem.store(result_ptr, $sum);
    } return;
}
```

## 2. Lexical structure

Source text is split into the following tokens. At each position the longest match is taken, and a keyword takes precedence over an identifier of the same length.

| Token | Pattern |
| --- | --- |
| Comment | `//` up to the end of the line or file |
| Whitespace | `[ \t\n\r]+` |
| Keyword | `func\|declare\|block\|return\|if\|then\|else\|goto\|mem\|alu\|call\|debug\|byte\|ref\|self` |
| Number | `(0b[10]+)\|0x[0-9a-f]+\|[0-9]+` |
| Identifier | `[a-z][_a-z0-9]*` |
| Special | `( ) [ ] { } : , ; $ = .` |

Comments and whitespace are discarded. Whitespace may appear between any two tokens, including after `$` and around `.`.

- **Comments** run to the end of the line or file. There are no block comments.
- **Identifiers** are lowercase and start with a letter. Keywords are reserved and cannot be used as identifiers, but an identifier may contain one, as in `iffy` or `do_return`.
- **Operations** such as `ptr`, `load`, `local` and `add_u` are ordinary identifiers and may be used as names. Only the families `mem`, `alu`, `call` and `debug` are keywords.
- **Numbers** are unsigned and must fit in 64 bits. They are binary (`0b101`), lowercase hexadecimal (`0xff`), or decimal (`42`). Leading zeros have no effect. There are no negative numbers, digit separators or suffixes.

## 3. Grammar

The grammar is given in EBNF. `[ x ]` is optional, `{ x }` is zero or more repetitions, and quoted text is literal.

```ebnf
program      = [ declare_global ] function { function } ;

declare_global = "declare" "(" [ global { "," global } ] ")" ";" ;
global         = IDENT ":" type [ "=" initializer ] ;
initializer    = NUMBER
               | "mem" "." "ptr" "(" IDENT ")"
               | "call" "." "ptr" "(" IDENT ")" ;

function     = "func" IDENT "(" [ decls ] ")"
               "{" [ "declare" "(" [ decls ] ")" ";" ] block { block } "}" ;
decls        = decl { "," decl } ;
decl         = IDENT ":" type ;

block        = "block" IDENT "{" { instruction } "}" terminator ";" ;
terminator   = "return"
             | "goto" IDENT
             | "if" read "then" IDENT "else" IDENT ;

instruction  = [ write "=" ] operation ";" ;
write        = "$" IDENT ":" type
             | variable ;
read         = "$" IDENT
             | variable ;
variable     = IDENT { "[" NUMBER "]" } ;

type         = [ NUMBER ] "byte"
             | "ref"
             | "func" "(" [ types ] ")"
             | "{" [ types ] "}" ;
types        = type { "," type } ;

operation    = NUMBER
             | "alu" "." alu_op
             | "mem" "." mem_op
             | "call" "." call_op
             | "debug" "." "dump" "(" read ")" ;

alu_op       = "move" "(" read ")"
             | ( "add_u" | "sub_u" | "mul_u" | "div_u" | "mod_u" | "eq" | "lt_u" )
               "(" read "," read ")" ;

mem_op       = "alloc" "(" read ")"
             | "free" "(" read ")"
             | "load" "(" read ")"
             | "store" "(" read "," read ")"
             | "copy" "(" read "," read "," read ")"
             | "ptr" "(" variable ")"
             | "sizeof" "(" type ")"
             | "element_ptr" "(" read "," type "," ( NUMBER | read )
                             [ "," "self" { "[" NUMBER "]" } ] ")" ;

call_op      = "local" "." IDENT "(" [ reads ] ")"
             | "dyn" "." read "(" [ reads ] ")"
             | "ptr" "(" IDENT ")" ;
reads        = read { "," read } ;
```

The parser accepts more than this grammar. It reads every operation in one general form:

```ebnf
operation = NUMBER
          | family "." IDENT [ "." read ] "(" [ argument { "," argument } ] ")" ;
family    = "mem" | "alu" | "call" | "debug" ;
argument  = read | type | NUMBER | "self" { "[" NUMBER "]" } ;
```

The next step chooses the operation by its name. It reports unknown operations, and operands that don't fit the operation, at the position of the name.

Trailing commas are not allowed. Operands are always registers or variables: a literal cannot be an operand and must first be assigned to one. The only numbers inside operations are field indices and the constant index of `mem.element_ptr`.

## 4. Types

| Type | Size in bytes | Description |
| --- | --- | --- |
| `1 byte`, `2 byte`, `4 byte`, `8 byte` | 1, 2, 4, 8 | Scalar: an unsigned integer |
| `byte` | 1 | Shorthand for `1 byte` |
| `ref` | 8 | Untyped pointer |
| `func(T1, ..., Tn)` | 8 | Pointer to a function with these parameter types |
| `{ T1, ..., Tn }` | sum of the fields | Composite |

No other scalar sizes exist. `3 byte`, for example, is a compile error.

There is also an internal type `void`, of size 0, for instructions without a result. It cannot be written in source.

**Equality** is structural. Scalars are equal if their sizes are equal. All `ref` types are equal. Function types and composites are equal if they have the same number of components and these are pairwise equal.

**Composite layout** is packed. Fields are stored in declaration order with no padding or alignment. Composites may be nested, and they also serve as fixed-size arrays (`{ 8 byte, 8 byte, 8 byte }`).

**Field paths** select inside a composite with zero-based constant indices: `x[1][0]` is field 0 of field 1 of `x`. An index outside the composite, or a path into a non-composite, is a compile error.

Composites exist only in memory. They cannot be held in registers or be the target of an assignment (see [7.3](#73-assignment)). As whole values they can only be passed as arguments. Other uses go through their fields or address.

## 5. Program structure

A program is an optional global `declare` block followed by one or more functions.

### 5.1 Global variables

Globals live in static memory for the whole execution and can be read and written by every function. Without an initializer a global is filled with zeros.

| Initializer | Required type | Value |
| --- | --- | --- |
| number | scalar | The number, which must fit in the type |
| `mem.ptr(g)` | `ref` | The address of global `g`, which must be declared *earlier* in the block |
| `call.ptr(f)` | function type equal to the signature of `f` | Pointer to function `f`, declared anywhere |

```hvil
declare (
    counter : 8 byte = 41,
    counter_ptr : ref = mem.ptr(counter),
    action : func(ref) = call.ptr(increment),
    buffer : { 8 byte, 8 byte }
);

func main() {
    block entry {
        call.dyn.action(counter_ptr);
        debug.dump(counter);
    } return;
}

func increment(target : ref) {
    block entry {
        $old : 8 byte = mem.load(target);
        $one : 8 byte = 1;
        $new : 8 byte = alu.add_u($old, $one);
        mem.store(target, $new);
    } return;
}
```

### 5.2 Functions

A function has a name, parameters, an optional `declare` block of local variables, and one or more blocks. Functions have no return value: results are passed back by writing through a `ref` parameter or to a global.

- The program must define a function `main`, where execution starts. `main` has no parameters.
- Every function must contain a block named `entry`, where its execution starts. It need not be the first block, and it may also be a jump target.
- Parameters are passed by value. They are ordinary mutable variables of the callee.
- Local variables cannot have initializers. Their initial contents are unspecified: they may hold data left by earlier calls.
- Functions may be recursive and may be used before they are defined.

### 5.3 Blocks

A block is a sequence of instructions followed by exactly one terminator, written after the closing brace. Instructions run in order. Control never falls through to the next block in the source.

## 6. Names and scopes

There are four separate namespaces, so a function, a block, a variable and a register may share a name.

| Namespace | Scope | Use before declaration |
| --- | --- | --- |
| Functions | Program | Allowed |
| Blocks | Enclosing function | Allowed |
| Variables | Program (globals) or enclosing function (parameters and locals) | Allowed in functions, not in global initializers |
| Registers (`$name`) | Enclosing block, after the defining instruction | Not allowed |

- Redeclaring a name in the same scope is an error. Parameters and locals of a function share one scope.
- Parameters and locals may shadow globals.
- Registers are not visible in other blocks. Values that must survive a jump have to be stored in variables or other memory.
- All code is checked, including unreachable blocks.

## 7. Values and instructions

### 7.1 Registers

A register is defined by the assignment that declares it, `$n : 4 byte = ...;`, and always carries its type at that point. Each register is assigned exactly once, and the name must be unique within its block. Its type may be any type except a composite.

There is no limit on the number of registers in a block. Registers that don't fit into hardware registers are kept in the stack frame. Registers keep their values across calls.

### 7.2 Variables

Parameters, locals and globals are mutable memory locations. Reading or writing `x` or `x[i]...` accesses the variable or the selected field directly. The address of a variable is obtained with `mem.ptr`.

### 7.3 Assignment

An instruction is an operation, optionally preceded by a target:

```
$r : 8 byte = alu.add_u(a, b);   // defines a register
x = alu.add_u(a, b);             // writes a variable
arr[2] = 5;                      // writes a field
mem.store($ptr, $r);             // no result
```

The target's type is the *target type* `T` against which the operation is checked. An instruction without a target has target type `void`. A target of composite type is an error.

Operations without a result require `T` to be `void`. For the others, whether the result may be discarded is stated in [section 9](#9-operations).

### 7.4 Literals

A number used as an operation yields that value. `T` must be a scalar or `ref`, and the value must fit in the size of `T`.

```
$n : 2 byte = 0xff;
$null : ref = 0;
```

## 8. Terminators

| Terminator | Effect |
| --- | --- |
| `return;` | Returns to the caller. In `main`, ends the program with exit code 0. |
| `goto b;` | Continues at block `b`. |
| `if c then a else b;` | Continues at `a` if the lowest bit of `c` is 1, otherwise at `b`. |

The condition is a register of the current block or a variable, and must have type `1 byte`. Only its lowest bit is tested, so the value 2 counts as false. Targets must be blocks of the same function.

`return` in `main` ends the program even if `main` was itself called by another function.

```hvil
func main() {
    declare (
        i : 8 byte
    );

    block entry {
        i = 0;
    } goto head;

    block head {
        $limit : 8 byte = 3;
        $continue : 1 byte = alu.lt_u(i, $limit);
    } if $continue then body else exit;

    block body {
        debug.dump(i);
        $one : 8 byte = 1;
        i = alu.add_u(i, $one);
    } goto head;

    block exit {} return;
}
```

## 9. Operations

`T` is the target type. "Scalar" means any of the four scalar sizes.

### 9.1 `alu`: arithmetic and logic

| Operation | Operands | `T` | Result |
| --- | --- | --- | --- |
| `alu.add_u(a, b)` | Scalars of equal size | Same size as the operands | `a + b` |
| `alu.sub_u(a, b)` | Scalars of equal size | Same size as the operands | `a - b` |
| `alu.mul_u(a, b)` | Scalars of equal size | Same size as the operands | `a * b` |
| `alu.div_u(a, b)` | Scalars of equal size | Same size as the operands | Quotient, rounded down |
| `alu.mod_u(a, b)` | Scalars of equal size | Same size as the operands | Remainder |
| `alu.lt_u(a, b)` | Scalars of equal size | `1 byte` | 1 if `a < b`, else 0 |
| `alu.eq(a, b)` | Non-composite types of equal size | `1 byte` | 1 if `a` equals `b`, else 0 |
| `alu.move(a)` | Any non-composite type | Equal to the type of `a` | `a` |

- All arithmetic is unsigned and wraps modulo 2^(8 · size).
- Division and remainder by zero are runtime errors (`division by zero`).
- For the five arithmetic operations only the *size* of `T` is checked. An 8-byte result may therefore be assigned to a `ref` or function type.
- `alu.eq` checks only that the operand sizes match. It can compare a `ref` with an `8 byte` value, for example.
- There are no implicit or explicit width conversions. A value can be reinterpreted at another width only through memory.
- Results cannot be discarded.

### 9.2 `mem`: memory

| Operation | Operands | `T` |
| --- | --- | --- |
| `mem.alloc(size)` | `size`: scalar | `ref` |
| `mem.free(ptr)` | `ptr`: `ref` | `void` |
| `mem.load(ptr)` | `ptr`: `ref` | Any non-composite type, or `void` |
| `mem.store(ptr, value)` | `ptr`: `ref`; `value`: any non-composite type | `void` |
| `mem.copy(dest, src, size)` | `dest`, `src`: `ref`; `size`: `8 byte` | `void` |
| `mem.ptr(x)` | `x`: variable, with optional path | `ref`, or `void` |
| `mem.sizeof(U)` | `U`: any type | Scalar, or `void` |
| `mem.element_ptr(ptr, U, index[, self path])` | `ptr`: `ref`; `U`: any type; see below | `ref`, or `void` |

**`mem.alloc`** allocates `size` bytes of zeroed heap memory and returns a pointer to its start.

**`mem.free`** releases the heap allocation that `ptr` points into. The offset within the allocation is ignored. Freeing a pointer to a variable is a runtime error. Freeing an allocation twice is a runtime error, unless the memory has been reused in between (see [10.2](#102-pointers)).

**`mem.load`** reads as many bytes as `T` has, little-endian. References are untyped, so nothing checks that the memory holds a value of type `T`. With target `void` it does nothing, and does not access memory.

**`mem.store`** writes `value` in its own size, little-endian.

**`mem.copy`** copies `size` bytes from `src` to `dest`. The regions may overlap: the result is as if the source had been read completely first.

**`mem.ptr`** returns the address of a parameter, local or global, or of the field selected by the path. The address of a parameter or local is valid only until its function returns.

**`mem.sizeof`** returns the size of `U` as a compile-time constant. It must fit in `T`.

**`mem.element_ptr`** computes an address without accessing memory. The path after `self` selects a field of `U`, and `offset(U, path)` is the byte offset of that field (0 without a path). The result is:

```
ptr + index * sizeof(U) + offset(U, path)
```

The index counts elements of type `U`. It is a number, or a register or variable of type `8 byte`.

```hvil
func main() {
    declare (
        points : { { 8 byte, 2 byte }, { 8 byte, 2 byte } }
    );

    block entry {
        points[1][1] = 42;

        $base : ref = mem.ptr(points);
        $i : 8 byte = 1;

        // element 1, field 1: 1 * 10 + 8 = byte 18
        $a : ref = mem.element_ptr($base, { 8 byte, 2 byte }, $i, self[1]);
        $x : 2 byte = mem.load($a);
        debug.dump($x);

        // the same address with a constant index
        $b : ref = mem.element_ptr($base, { 8 byte, 2 byte }, 1, self[1]);
        $y : 2 byte = mem.load($b);
        debug.dump($y);
    } return;
}
```

### 9.3 `call`: functions

| Operation | Operands | `T` |
| --- | --- | --- |
| `call.local.f(args...)` | `f`: name of a function | `void` |
| `call.dyn.p(args...)` | `p`: register or variable (with optional path) of function type | `void` |
| `call.ptr(f)` | `f`: name of a function | Function type equal to the signature of `f` |

The number and types of the arguments must equal the parameters exactly. Composite variables can be passed as arguments and are copied.

`call.dyn` calls through a function pointer. The register form keeps its `$`: `call.dyn.$p($x)`.

```hvil
func main() {
    block entry {
        $show : func(1 byte) = call.ptr(show);
        $x : 1 byte = 7;
        call.dyn.$show($x);
    } return;
}

func show(value : 1 byte) {
    block entry {
        debug.dump(value);
    } return;
}
```

### 9.4 `debug`

**`debug.dump(x)`** takes an operand of any non-composite type and requires target type `void`. It writes one line to standard output with the source position of the word `dump` and the value in decimal:

```
src.hvil:10:15 register content: 42
```

## 10. Memory model and execution

This section describes what is visible to HVIL programs. The [VM specification](../architecture/virtualmachine/SPEC.md) has the details.

### 10.1 Memory

Memory consists of separate allocations, each a byte array with its own handle:

| Handle | Contents |
| --- | --- |
| 0 | Static data: the globals, packed in declaration order |
| 1 | The stack (1 MiB in `hvil run`) |
| 2 and up | Heap allocations |

All multi-byte values are little-endian. There are no alignment requirements.

### 10.2 Pointers

A `ref` is a 64-bit value with the handle in the upper 32 bits and the byte offset in the lower 32 bits. Adding a small integer to a pointer therefore moves within its allocation.

Every access is checked against the bounds of the allocation, and an access outside them is a runtime error. The checks do not catch everything:

- Handles of freed allocations are reused, most recently freed first. A dangling pointer can therefore silently refer to a newer allocation.
- A pointer to a local of a function that has returned still points into the stack.
- There is no dedicated null pointer. The value 0 is the address of the first global. Accessing it is an error only if the program has no static data there.

### 10.3 Stack frames

Each call uses a frame with this layout, relative to the stack pointer:

| Offset | Contents |
| --- | --- |
| 0 | Return address (8 bytes) |
| 8 | Stack pointer of the caller (8 bytes) |
| 16 | Parameters, in order, packed |
| then | Locals, in order, packed |
| then | Save area for registers, shared by all blocks |

The caller writes the arguments directly into the new frame and saves the registers it still needs. Function pointers are instruction addresses in the bytecode, not `ref`s into memory. The full calling sequence is in the [assembly specification](../../internal/backend/virtualmachine/assembly/SPEC.md#7-conventions).

### 10.4 Runtime errors

A runtime error stops the program. The VM prints the cause and a trace of source positions, and execution returns an error. The causes are:

- division or remainder by zero
- access outside the bounds of an allocation, including freed memory and stack overflow
- an invalid `mem.free`
- an allocation that cannot be satisfied
- a call through a function pointer that is not a valid instruction address

## 11. Compilation and limits

A program passes through these representations. The compiler stops at the first error.

| Representation | Package | Contents |
| --- | --- | --- |
| CST | `internal/hvil/cst` | The form of the text |
| AST | `internal/hvil/ast` | One node for each operation. Other compilers can start here. |
| Typed tree | `internal/hvil/typed` | Names are resolved, types are checked, field paths are offsets |
| MIR | `internal/hvil/mir` | Simple instructions on virtual registers, with explicit loads and stores |

MIR is the last representation that is independent of a target. Each backend has its own lowering from it. The backend for the bytecode VM chooses registers, lays out the frames and generates [assembly](../../internal/backend/virtualmachine/assembly/SPEC.md).

| Go function in `internal/compiler/hvilvm` | Input |
| --- | --- |
| `Compile(path, content)` | Text |
| `CompileAST(program, source)` | An `ast.Program`, whose spans refer to `source` |
| `Assembly(path, content)` | Text. Returns the assembly instead of bytecode. |
| `Inspect(path, content, observe)` | Text. Reports the result of every pass. |

An AST gets the same checks as text, except for those of the notation. Every error states its position as `file:line:column`, if the node has a span.

The target imposes these limits. Exceeding one is a compile error, except for the number of hardware registers.

| Limit | Value |
| --- | --- |
| Offset of a variable or spilled register in its frame, or of a global in static data | 65535 |
| Frame size of a function that makes calls | 65535 bytes |
| Distance of a jump | -32768 to 32767 instruction words |
| Hardware registers for HVIL registers | 8 at the same time, then spilling |
