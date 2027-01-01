# Havel

Havel is a personal project for learning and exploring compiler design. Clear, well-understood code matters more than the number of features.

## Architecture

The goal is a high-level, garbage-collected language that is lowered through two intermediate representations to bytecode:

```
high-level language  ->  HVSL  ->  HVIL  ->  assembly  ->  bytecode VM
     (not designed)     (works)    (works)    (works)      (works)
```

| Stage | Role | Location |
| --- | --- | --- |
| High-level language (HV) | Garbage-collected source language. Its concepts are not designed yet. | - |
| HVSL | Intermediate level above HVIL. Its memory management is completely manual. The HV compiler will output the garbage collector, with its pointer traversal code, as HVSL code. Optimizations that are simpler at this level, probably including function inlining, belong here. | `internal/hvsl` |
| HVIL | Low-level, typed, block-based representation with registers and explicit memory | `internal/hvil` |
| Assembly | Symbolic VM instructions with labels | `internal/backend/virtualmachine/assembly` |
| Bytecode VM | Register machine that runs the result | `pkg/architecture/virtualmachine` |

Inside HVSL and HVIL, a program passes through more representations:

```
HVSL text -> CST -> AST -> typed tree --+
                                        +--> AST -> typed tree -> MIR --> one lowering per backend
HVIL text -> CST -----------------------+
```

- `internal/hvsl/frontend`: text to AST, as in HVIL.
- `internal/hvsl/core`: AST to typed tree, with all checks. Names are resolved and field names are numbers.
- `internal/hvsl/lower`: typed tree to the AST of HVIL. HVSL imports only this AST and the types of HVIL, and HVIL doesn't import HVSL.
- `internal/hvil/frontend`: text to AST. Everything that only concerns the notation is handled here.
- `internal/hvil/core`: AST to MIR, with all checks. HVSL uses it too.
- `internal/backend/<target>`: every backend has its own lowering from MIR and imports nothing else from HVIL. HVIL doesn't import any backend.
- `internal/compiler`: the only place that joins a source language with a target. `hvilvm` and `hvslvm` compile HVIL and HVSL for the bytecode VM.

Other locations:

- `cmd`: the `havel` command
- `pkg/tool`: helpers shared by the compilers (syntax tree nodes, scopes, context)
- `internal/backend/<target>`: everything that belongs to one target. The bytecode VM is the only target so far.
- `internal/build`: settings, diagnostics and source spans that all Gosetta pipelines share
- `internal/hviltest`: runner for the HVSL, HVIL and assembly test fixtures
- `pkg/hvil`: the old HVIL compiler. Only `havel hvil dump` still uses it. Do not extend it or fix its defects.
- `pkg/architecture/virtualmachine/assembly`: the old assembler, which only the old HVIL compiler uses. Do not extend it.

New code goes into `internal`, because no other module imports Havel.

## Gosetta

The HVSL and HVIL compilers and the assembler are built with [Gosetta](https://github.com/frederik-jatzkowski/gosetta).

- Use the skill in `.agents/skills/gosetta`. After updating Gosetta in `go.mod`, update the skill with `go tool gosetta skills install`.
- Specs are in `spec.go` files with the build tag `gosetta`. Edit these and the helpers, never the generated files.
- There is no verification with Lean yet, but helpers should stay close to the Go subset of go-lean.
- To find the pass that breaks a program, use `havel hvsl inspect`, `havel hvil inspect` or `havel asm inspect`. `--trace` shows what every pass did, with one self-contained line per node. For example, `--trace | grep "@3:"` follows line 3 of the source through all passes. `--step 7` shows the full result of a step, `--step 7 --diff` its changes, and `--serve` a web page. Every new compiler gets such a command.
- If Gosetta cannot express something cleanly, propose a change to Gosetta instead of building a workaround.
- To change Gosetta or go-lean together with Havel, clone all three repositories into one directory with a `go.work` file that lists them.

## Current direction

1. Consolidate and streamline the existing code.
2. Rewrite the pipeline with [Gosetta](https://github.com/frederik-jatzkowski/gosetta), the author's tool suite for generating compilers from typed Go specifications. The assembler, HVIL and HVSL are done.
3. Work towards the front end.

Do not start on a later step unless asked.

## Specifications

- [HVSL](pkg/hvsl/SPEC.md)
- [HVIL](pkg/hvil/SPEC.md)
- [Bytecode VM](pkg/architecture/virtualmachine/SPEC.md)
- [Assembly](internal/backend/virtualmachine/assembly/SPEC.md)
- [Known defects](DEFECTS.md)

The specifications define correct behavior and take precedence over the code.

- When changing behavior, update the specification in the same change.
- Specifications describe only correct behavior. Record differences between them and the code in `DEFECTS.md`.
- Remove an entry from `DEFECTS.md` in the change that fixes it.

## Development

```
go generate ./...                  # create the generated files, which are not in git
go build ./...
go test ./...
go run . asm run <file.hasm>       # assemble and execute a program
go run . asm inspect <file.hasm>   # list the passes of the assembler and their results
go run . hvsl run <file.hvsl>      # compile and execute a program
go run . hvsl hvil <file.hvsl>     # print the HVIL of a program
go run . hvsl asm <file.hvsl>      # print the assembly of a program
go run . hvsl inspect <file.hvsl>  # list the passes of the HVSL compiler and their results
go run . hvil run <file.hvil>      # compile and execute a program
go run . hvil asm <file.hvil>      # print the assembly of a program
go run . hvil inspect <file.hvil>  # list the passes of the HVIL compiler and their results
go run . hvil dump <directory>     # write <file>.ast.json next to each .hvil file (old compiler)
```

Some tests are known to fail. They are listed in `DEFECTS.md`.

### HVIL fixtures

Each directory in `pkg/hvil/testdata` with a `src.hvil` file is a test. Both HVIL compilers run it. Its `spec.json` lists the output lines and the expected errors. A compiler error consists of a `position` and a `message`, which must match exactly. If the old compiler words the error differently, `old_compiler` contains a part of its text. Names start with `happy_` or `error_`, followed by a number or a short description, except for complete programs. Add fixtures for every change in behavior. See the [guidelines for `alu` operations](pkg/hvil/testdata/alu/README.md).

### HVSL fixtures

The fixtures in `pkg/hvsl/testdata` have the same format, with a `src.hvsl` file. They follow the sections of the HVSL specification. Errors have only a `position`, because the specification doesn't define their wording. Fixtures must not contain undefined behavior.

`internal/compiler/hvslvm` runs them. It also compiles the printed HVIL and assembly of every fixture, which must give the same instructions.

### Assembly fixtures

The fixtures in `internal/backend/virtualmachine/assembly/testdata` have the same format, with a `src.hasm` file.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org), for example `fix(hvil): reject invalid scalar sizes`.
