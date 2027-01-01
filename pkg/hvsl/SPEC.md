# Havel Intermediate Structured Language (HVSL) Specification

HVSL is the statically typed, structured intermediate language above [HVIL](../hvil/SPEC.md) in the Havel compiler toolchain. It has nested expressions, `if` and `for`, named structs, typed pointers, functions with results, and completely manual memory management. The high-level language (HV) will be lowered to it.

HVSL is type-checked but not memory-safe. Like C, it does not check bounds or the validity of pointers. A safe high-level language has to generate the checks it needs (see [10.4](#104-undefined-behavior)).

This document defines the correct behavior of HVSL programs and of their compiler. The compiler is in `internal/hvsl`.

## Contents

1. [Example](#1-example)
2. [Lexical structure](#2-lexical-structure)
3. [Grammar](#3-grammar)
4. [Types](#4-types)
5. [Program structure](#5-program-structure)
6. [Names and scopes](#6-names-and-scopes)
7. [Statements](#7-statements)
8. [Expressions](#8-expressions)
9. [Operations](#9-operations)
10. [Memory and execution](#10-memory-and-execution)
11. [Compilation](#11-compilation)
12. [Open additions](#12-open-additions)

## 1. Example

```hvsl
// Builds the list 3, 2, 1 on the heap and prints the sum of its values.
type Node struct {
    value u64,
    has_next bool,
    next *Node
}

func main() {
    let list *Node;
    mem.store(mem.ptr(list), call.local.new_list(literal.uint(3, 64)));

    debug.dump(call.local.sum(list));
}

func new_list(length u64) -> *Node {
    let node *Node;
    mem.store(mem.ptr(node), mem.alloc(Node));
    mem.store(mem.gep(node.value), length);

    if alu.gt(length, literal.uint(1, 64)) {
        mem.store(mem.gep(node.has_next), literal.true);
        mem.store(mem.gep(node.next), call.local.new_list(alu.sub(length, literal.uint(1, 64))));
    }

    return node;
}

func sum(node *Node) -> u64 {
    let total u64;
    mem.store(mem.ptr(total), mem.load(mem.gep(node.value)));

    for mem.load(mem.gep(node.has_next)); {
        mem.store(mem.ptr(node), mem.load(mem.gep(node.next)));
        mem.store(mem.ptr(total), alu.add(total, mem.load(mem.gep(node.value))));
    }

    return total;
}
```

Output:

```
src.hvsl:12:11 register content: 6
```

## 2. Lexical structure

Source text is split into the following tokens. At each position the longest match is taken, and a keyword takes precedence over an identifier of the same length.

| Token | Pattern |
| --- | --- |
| Comment | `//` up to the end of the line or file |
| Whitespace | `[ \t\n\r]+` |
| Keyword | `func\|let\|return\|if\|else\|for\|type\|struct\|debug\|literal\|alu\|mem\|call` |
| Number | `(0b[10]+)\|0x[0-9a-f]+\|[0-9]+` |
| Identifier | `[_a-zA-Z][_a-zA-Z0-9]*` |
| Special | `( ) { } [ ] , ; . * ->` |

Comments and whitespace are discarded. Whitespace may appear between any two tokens, including around `.`.

- **Comments** run to the end of the line or file. There are no block comments.
- **Identifiers** are case-sensitive. Keywords are reserved, but an identifier may contain one, as in `format` or `letter`.
- **Operations** such as `load`, `local`, `add` and `true` are ordinary identifiers and may be used as names. Only the families `debug`, `literal`, `alu`, `mem` and `call` are keywords.
- **Numbers** are unsigned and must fit in 64 bits. They are binary (`0b101`), lowercase hexadecimal (`0xff`), or decimal (`42`). Leading zeros have no effect.

## 3. Grammar

The grammar is given in EBNF. `[ x ]` is optional, `{ x }` is zero or more repetitions, and quoted text is literal.

```ebnf
program      = { function | type_decl } ;

type_decl    = "type" IDENT "struct" "{" [ fields ] "}" ;
fields       = field { "," field } ;
field        = IDENT type ;

function     = "func" IDENT "(" [ parameters ] ")" [ "->" type ] body ;
parameters   = parameter { "," parameter } ;
parameter    = IDENT type ;

type         = { "*" } IDENT ;

body         = "{" { member } "}" ;
member       = statement | if | for ;
if           = "if" expression body [ "else" ( if | body ) ] ;
for          = "for" expression ";" [ evaluation ] body ;

statement    = ( let | return | evaluation ) ";" ;
let          = "let" IDENT type ;
return       = "return" [ expression ] ;
evaluation   = expression
             | "debug" "." "dump" "(" expression ")" ;

expression   = IDENT
             | "literal" "." literal_op
             | "alu" "." alu_op
             | "mem" "." mem_op
             | "call" "." "local" "." IDENT "(" [ arguments ] ")" ;
arguments    = expression { "," expression } ;

literal_op   = "true"
             | "false"
             | "uint" "(" NUMBER "," NUMBER ")" ;

alu_op       = "not" "(" expression ")"
             | ( "add" | "sub" | "mul" | "div" | "mod"
               | "eq" | "lt" | "leq" | "gt" | "geq" )
               "(" expression "," expression ")" ;

mem_op       = "alloc" "(" type [ "," expression ] ")"
             | "free" "(" expression ")"
             | "ptr" "(" IDENT ")"
             | "gep" "(" expression ( index | field_path | index field_path ) ")"
             | "cast" "(" expression "," type ")"
             | "load" "(" expression ")"
             | "store" "(" expression "," expression ")" ;
index        = "[" expression "]" ;
field_path   = "." IDENT { "." IDENT } ;
```

- Trailing commas are not allowed.
- A type declaration ends with its closing brace, without a semicolon. So do `if` and `for`.
- The semicolon after the condition of a `for` is required, even if nothing follows it.
- There is no statement for a block alone and no empty statement.

## 4. Types

| Type | Size in bytes | Description |
| --- | --- | --- |
| `bool` | 1 | `literal.true` or `literal.false`, stored as 1 and 0 |
| `u8`, `u16`, `u32`, `u64` | 1, 2, 4, 8 | Unsigned integers |
| `*T` | 8 | Pointer to a value of type `T`, or to an element in a row of them |
| Name of a struct | Sum of the fields | Struct |

An expression that yields no value has the internal type `void`, which cannot be written in source.

**Structs** are declared with a name at the top level. Their fields are stored in declaration order, without padding. A struct may have no fields. It may contain pointers to itself, but not itself as a value, neither directly nor through other structs. Field names must be unique within a struct.

**Equality** is by name. Two structs with the same fields but different names are different types. Pointers are equal if the types they point to are equal. There are no implicit conversions between types. The only explicit one is `mem.cast`, which changes the type of a pointer.

**Arrays and slices** are not separate types. As in C, a `*T` can point into a row of elements, and its type does not say how many there are. A slice can be declared as a struct with a pointer and a length (see [9.3](#93-mem)).

All types are values. Variables, parameters, results and fields of a struct type hold the whole struct, which is copied when it is read, stored, passed or returned.

## 5. Program structure

A program consists of functions and type declarations in any order. There are no global variables.

- The program must define a function `main`, where execution starts. It has no parameters and no result.
- Functions may be recursive. Functions and types may be used before they are declared.
- Arguments are passed by value. Parameters are ordinary variables of the function: they can be overwritten, which has no effect on the caller.
- A function has at most one result, whose type follows `->`.
- A function without a result returns when it reaches its end. The end of a function with a result must not be reachable (see [7.5](#75-reaching-the-end-of-a-function)).

## 6. Names and scopes

Functions, types and variables share one namespace. Fields have their own namespace in each struct.

| Name | Scope | Use before declaration |
| --- | --- | --- |
| `bool`, `u8`, `u16`, `u32`, `u64` | Program | - |
| Functions and types | Program | Allowed |
| Parameters | Body of the function | - |
| Variables from `let` | Rest of the enclosing body | Not allowed |

- Declaring a name twice in the same scope is an error. Parameters and the variables of the outermost body share one scope.
- The types in a signature always refer to the types of the program. In `func f(T u8, x T)`, the type of `x` is not affected by the parameter `T`.
- The names of the built-in types belong to the scope of the program, so no function or type can have such a name.
- Each body of an `if`, `else` or `for` has its own scope. Its variables are not visible outside.
- An inner scope may shadow names of an outer one, including functions and types. The shadowed object is then inaccessible. `call.local.f` is an error if `f` refers to a variable.
- A name must refer to the right kind of object: a type in a type, a function in `call.local`, and a variable or parameter everywhere else.
- All code is checked, including functions that are never called and unreachable statements.

## 7. Statements

### 7.1 `let`

`let x T;` declares a variable. There is no initializer. Each time the statement is executed, `x` becomes a new variable, whose bytes are all zero: numbers are 0, booleans are `false`, and pointers are null.

Variables are changed with `mem.store(mem.ptr(x), value)`.

### 7.2 `return`

`return e;` evaluates `e` and ends the function with this result. `e` must have exactly the result type. In a function without a result, `return` has no expression.

Returning from the first call of `main` ends the program with exit code 0.

### 7.3 `if`

```
if c1 {
    ...
} else if c2 {
    ...
} else {
    ...
}
```

The conditions have type `bool` and are evaluated in order, up to the first one that is true. Its body is executed. If none is true, the body of the `else` without a condition is executed, if there is one.

### 7.4 `for`

```
for c; step {
    ...
}
```

1. The condition `c`, of type `bool`, is evaluated. If it is false, the loop ends.
2. The body is executed.
3. `step` is executed, if there is one, and the loop continues at 1.

`step` is an expression or `debug.dump`, but not a `let` or `return`. It lies outside the scope of the body. There is no `break` or `continue`. A loop ends when its condition is false or when a `return` in it is executed.

```hvsl
func main() {
    let i u8;

    for alu.lt(i, literal.uint(3, 8)); mem.store(mem.ptr(i), alu.add(i, literal.uint(1, 8))) {
        debug.dump(i);
    }
}
```

### 7.5 Reaching the end of a function

In a function with a result, the last member of the outermost body must be *terminating*. Otherwise the program is invalid. These members are terminating:

- a `return`
- an `if` with a final `else` without a condition, if the last member of each of its bodies is terminating
- a `for` whose condition is `literal.true`

The rule looks only at the form of the program. It does not evaluate other conditions.

```hvsl
func main() {
    debug.dump(call.local.next_multiple(literal.uint(10, 64), literal.uint(7, 64)));
}

// Needs no return after the loop.
func next_multiple(n u64, factor u64) -> u64 {
    for literal.true; mem.store(mem.ptr(n), alu.add(n, literal.uint(1, 64))) {
        if alu.eq(alu.mod(n, factor), literal.uint(0, 64)) {
            return n;
        }
    }
}
```

### 7.6 Expressions as statements

Any expression can be a statement. It is evaluated, and its result is discarded.

## 8. Expressions

Every expression has a type, which does not depend on the context. Where an expression is used as a condition, operand, argument or result, it must have a value, so its type must not be `void`.

The name of a variable or parameter yields its current value. This also holds for pointers: if `node` has type `*Node`, then `node` is the address of a `Node`, while `mem.ptr(node)` is the address of the variable and has type `**Node`.

Operands and arguments are evaluated completely, from left to right, before the operation or call is executed. There are no operations that skip an operand.

## 9. Operations

"Integer" means any of `u8`, `u16`, `u32` and `u64`.

### 9.1 `literal`

| Operation | Type | Value |
| --- | --- | --- |
| `literal.true`, `literal.false` | `bool` | The boolean |
| `literal.uint(value, bits)` | `u8`, `u16`, `u32` or `u64` | `value` |

`bits` must be 8, 16, 32 or 64 and selects the type. `value` must fit in it. There is no literal for pointers or structs.

### 9.2 `alu`

| Operation | Operands | Type | Value |
| --- | --- | --- | --- |
| `alu.add(a, b)` | Integers of the same type | Type of the operands | `a + b` |
| `alu.sub(a, b)` | Integers of the same type | Type of the operands | `a - b` |
| `alu.mul(a, b)` | Integers of the same type | Type of the operands | `a * b` |
| `alu.div(a, b)` | Integers of the same type | Type of the operands | Quotient, rounded down |
| `alu.mod(a, b)` | Integers of the same type | Type of the operands | Remainder |
| `alu.eq(a, b)` | Integers of the same type, or two `bool` | `bool` | `a = b` |
| `alu.lt(a, b)` | Integers of the same type | `bool` | `a < b` |
| `alu.leq(a, b)` | Integers of the same type | `bool` | `a ≤ b` |
| `alu.gt(a, b)` | Integers of the same type | `bool` | `a > b` |
| `alu.geq(a, b)` | Integers of the same type | `bool` | `a ≥ b` |
| `alu.not(a)` | `bool` | `bool` | The opposite of `a` |

- All arithmetic is unsigned and wraps modulo 2 to the power of the number of bits.
- Division and remainder by zero are runtime errors.
- Pointers and structs cannot be compared.

### 9.3 `mem`

| Operation | Operands | Type |
| --- | --- | --- |
| `mem.alloc(T)` | `T`: any type | `*T` |
| `mem.alloc(T, n)` | `T`: any type; `n`: expression of type `u64` | `*T` |
| `mem.free(p)` | `p`: expression of type `*T` | `void` |
| `mem.ptr(x)` | `x`: variable or parameter of type `T` | `*T` |
| `mem.gep(p.f1...fn)` | `p`: expression of type `*S`, where `S` is a struct | `*T`, where `T` is the type of the selected field |
| `mem.gep(p[i])` | `p`: expression of type `*T`; `i`: expression of type `u64` | `*T` |
| `mem.gep(p[i].f1...fn)` | As in the two forms above | `*T`, where `T` is the type of the selected field |
| `mem.cast(p, T)` | `p`: expression of any pointer type; `T`: any type | `*T` |
| `mem.load(p)` | `p`: expression of type `*T` | `T` |
| `mem.store(p, value)` | `p`: expression of type `*T`; `value`: expression of type `T` | `void` |

**`mem.alloc`** creates `n` values of type `T` in a row on the heap, filled with zeros, and returns the address of the first one. Without `n`, it creates one. `n` may be 0, which yields a pointer that must not be used for access. The memory exists until it is freed.

**`mem.free`** frees the whole heap allocation that `p` points into, even if `p` points to a later element or to a field. Pointers stored in the freed memory are not followed.

**`mem.ptr`** returns the address of a variable or parameter. It can only be used as described in [10.1](#101-pointers) after the scope of the variable ends.

**`mem.gep`** ("get element pointer") computes the address of an element or field. It does not access memory.

The index `i` counts elements of the type that `p` points to, so `mem.gep(p[i])` lies `i` times the size of this type after `p`. `p` itself may already point to a later element. Only the first step of a path can be an index, because no type contains a row of elements.

`f1` is a field of `S`, and each further name is a field of the struct selected before it. The path stays inside one struct value and never follows a pointer. A field behind a pointer needs a `mem.load` for each pointer on the way:

```hvsl
type Outer struct {
    inner Inner,
    link *Inner
}

type Inner struct {
    number u16
}

func main() {
    let o Outer;
    mem.store(mem.gep(mem.ptr(o).inner.number), literal.uint(1, 16));
    mem.store(mem.gep(mem.ptr(o).link), mem.alloc(Inner));
    mem.store(mem.gep(mem.load(mem.gep(mem.ptr(o).link)).number), literal.uint(2, 16));

    debug.dump(mem.load(mem.gep(mem.ptr(o).inner.number)));
    debug.dump(mem.load(mem.gep(mem.load(mem.gep(mem.ptr(o).link)).number)));
}
```

This program declares a slice as a struct and adds up its elements:

```hvsl
type Slice struct {
    data *u64,
    len u64
}

func main() {
    let s Slice;
    mem.store(mem.gep(mem.ptr(s).len), literal.uint(4, 64));
    mem.store(mem.gep(mem.ptr(s).data), mem.alloc(u64, literal.uint(4, 64)));
    mem.store(mem.gep(mem.load(mem.gep(mem.ptr(s).data))[literal.uint(1, 64)]), literal.uint(30, 64));
    mem.store(mem.gep(mem.load(mem.gep(mem.ptr(s).data))[literal.uint(3, 64)]), literal.uint(12, 64));

    debug.dump(call.local.sum(s));
}

func sum(s Slice) -> u64 {
    let data *u64;
    let len u64;
    let i u64;
    let total u64;
    mem.store(mem.ptr(data), mem.load(mem.gep(mem.ptr(s).data)));
    mem.store(mem.ptr(len), mem.load(mem.gep(mem.ptr(s).len)));

    for alu.lt(i, len); mem.store(mem.ptr(i), alu.add(i, literal.uint(1, 64))) {
        mem.store(mem.ptr(total), alu.add(total, mem.load(mem.gep(data[i]))));
    }

    return total;
}
```

It prints 42.

**`mem.cast`** returns the same address with the type `*T`. It does not access or change memory, and the pointer may be null. The second operand is the type that the result points to, not the pointer type itself. The size of `T` may differ from the size of the original type (see [10.1](#101-pointers)).

For example, a garbage collector can start every allocation with the same header and treat all of them as a `*Header`:

```hvsl
type Header struct {
    next *Header,
    marked bool
}

type Number struct {
    header Header,
    value u64
}

func main() {
    let n *Number;
    let h *Header;
    mem.store(mem.ptr(n), mem.alloc(Number));
    mem.store(mem.gep(n.value), literal.uint(42, 64));

    mem.store(mem.ptr(h), mem.cast(n, Header));
    mem.store(mem.gep(h.marked), literal.true);

    debug.dump(mem.load(mem.gep(n.header.marked)));
    debug.dump(mem.load(mem.gep(mem.cast(h, Number).value)));
}
```

It prints 1 and 42.

**`mem.load`** and **`mem.store`** read and write a whole value, which can be a struct.

### 9.4 `call`

`call.local.f(arguments)` calls the function `f`. The number and types of the arguments must equal the parameters exactly. The expression has the result type of `f`, or `void` if `f` has no result.

There are no function pointers yet (see [12](#12-open-additions)).

### 9.5 `debug`

`debug.dump(e)` is a statement and not an expression. `e` has any type except a struct and `void`. It writes one line to standard output with the source position of the word `dump` and the value in decimal:

```
src.hvsl:10:11 register content: 42
```

A `bool` is written as 1 or 0. The number written for a pointer is unspecified, except that null is 0.

## 10. Memory and execution

### 10.1 Pointers

A pointer refers to a variable, to an element of a heap allocation, or to a field inside one of these. Pointers can be stored, passed and returned like other values. Only `mem.gep` computes new addresses from them, and no operation converts between pointers and integers.

- **Null** is the initial value of every pointer. It must not be used for access or in `mem.gep`. As pointers cannot be compared, a program has to record in other data whether a pointer is set, for example in a `bool` field.
- **Pointers to variables** are valid until the scope of the variable ends. A program may keep one longer, but must not use it.
- **Pointers to heap values** are valid until the allocation is freed.
- **Bounds:** in a row of `n` elements, `mem.gep` may compute the addresses of the elements 0 to `n`. The address of element `n`, just after the last one, must not be used for access. A variable counts as a row of one element.
- **Casts** change neither the address nor the memory. Access through the new type must stay inside the same allocation or variable, and `mem.gep` may compute addresses up to its end. The bytes are read and written as the new type lays them out: fields in order without padding, integers in little-endian order. The bytes read as a `bool` must be 0 or 1, and the bytes read as a pointer must be a pointer that was stored there, or zero.

### 10.2 Heap

Heap memory is managed explicitly. An allocation exists from its `mem.alloc` until a `mem.free`, or until the program ends. Nothing is freed automatically.

HVSL is not garbage-collected. HV is, and its compiler will output the implementation of the collector as HVSL code, as part of the program. That code decides how it finds and follows pointers, when it runs, and which allocations it frees. To this specification, that code is like any other.

### 10.3 Runtime errors

A runtime error stops the program. The causes are:

- division or remainder by zero
- stack overflow
- an allocation for which there is not enough memory

### 10.4 Undefined behavior

A program must not do the following. The compiler does not have to report it, and the effect is undefined: the program may stop with a runtime error, continue with wrong values, or overwrite other data.

- load or store through a null pointer, or use one in `mem.gep`
- load or store outside the elements of an allocation or variable
- compute an address outside the bounds in [10.1](#101-pointers)
- load a `bool` or a pointer from bytes that don't hold one
- use a pointer to a variable after the scope of the variable has ended
- use a pointer into an allocation that has been freed, which includes freeing it again
- free a null pointer or a pointer to a variable
- allocate elements whose total size in bytes does not fit in 64 bits

Whoever generates HVSL is responsible for avoiding this.

## 11. Compilation

The compiler lowers HVSL to the AST of HVIL, which is then checked and compiled like any HVIL program. Everything in this document is checked before that, so an error never refers to generated code. The compiler stops at the first error and states its position as `file:line:column`:

| Error | Position |
| --- | --- |
| Syntax, including unknown operations and numbers above 64 bits | The first token that does not fit, or the end of the file |
| Character that starts no token | The character |
| Name of a variable, type or field that does not exist or is of the wrong kind | The name, without a `*` before it |
| Name declared twice, or reserved for a built-in type | The start of the second declaration: `func`, `type`, `let`, or the name of a parameter or field |
| Wrong types or values in an operation, including unknown functions in `call.local` | The name of the operation, such as `add`, `local` or `dump` |
| Condition that is not a `bool` | `if` or `for`, or `else` for an `else if` |
| Wrong type in a `return` | `return` |
| Reachable end, wrong signature of `main`, or struct that contains itself | `func` or `type`. For several structs, the first one in the source. |
| Missing `main` | The first token |

The wording of errors is not specified. If a program has several errors, it is not specified which one is reported.

The limits of the [HVIL compiler](../hvil/SPEC.md#11-compilation-and-limits), such as the size of a stack frame, also apply to HVSL programs. Exceeding one is reported at the position in the HVSL source. Results of calls and struct values in expressions take up space in the frame of their function.

The compiler represents a struct by all of its fields, including those of inner structs. Types whose number of fields grows exponentially, such as 30 structs that each contain the previous one twice, can exhaust its memory.

## 12. Open additions

These additions are not part of HVSL yet and not designed. The high-level language will need them later.

| Addition | Needed for | Support in HVIL |
| --- | --- | --- |
| Function pointers | Closures, dynamic dispatch | `call.ptr` and `call.dyn` |
| Conversions between integer types | Mixing widths, such as a `u8` and a `u64` | No operation. A value can only be reinterpreted through memory. |
| Constant data | String literals | Globals with initializers |
| Input and output | Any program that does more than `debug.dump` | None |
| Signed integers | Negative numbers | None |
| Bit operations and shifts | Hashing, flags, binary formats | None |

Where HVIL has no support, it has to be extended first. Global variables are also missing. They are not strictly required, because shared state such as that of a garbage collector can be passed as a parameter.
