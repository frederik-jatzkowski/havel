# Havel

Havel is a personal project for learning and exploring compiler design. Clear, well-understood code matters more than the number of features.

## Architecture

The goal is a high-level, garbage-collected language that is lowered through two intermediate representations to bytecode:

```
high-level language  ->  HVSL  ->  HVIL  ->  assembly  ->  bytecode VM
     (not designed)     (partial)  (works)    (works)      (works)
```

| Stage | Role | Location |
| --- | --- | --- |
| High-level language | Garbage-collected source language. Its concepts are not designed yet. | - |
| HVSL | Intermediate level above HVIL. The garbage collector and its pointer traversal code will already be part of this representation. Optimizations that are simpler at this level, probably including function inlining, belong here. | `pkg/hvsl` |
| HVIL | Low-level, typed, block-based representation with registers and explicit memory | `pkg/hvil` |
| Assembly | Symbolic VM instructions with labels | `internal/backend/virtualmachine/assembly` |
| Bytecode VM | Register machine that runs the result | `pkg/architecture/virtualmachine` |

HVSL is parsed, and its names and types are resolved. Generating HVIL from it is not implemented.

Other locations:

- `cmd`: the `havel` command
- `pkg/tool`: helpers shared by the compilers (syntax tree nodes, scopes, context)
- `internal/backend/<target>`: everything that belongs to one target. The bytecode VM is the only target so far.
- `internal/build`: settings, diagnostics and source spans that all Gosetta pipelines share
- `internal/hviltest`: runner for the HVIL and assembly test fixtures
- `pkg/architecture/virtualmachine/assembly`: the old assembler, which only the current HVIL compiler uses. Do not extend it.

New code goes into `internal`, because no other module imports Havel.

## Gosetta

The assembler is built with [Gosetta](https://github.com/frederik-jatzkowski/gosetta). A new HVIL compiler will follow and lower into the AST of the assembler.

- Specs are in `spec.go` files with the build tag `gosetta`. Edit these and the helpers, never the generated files.
- There is no verification with Lean yet, but helpers should stay close to the Go subset of go-lean.
- To find the pass that breaks a program, use `havel asm inspect`. `--trace` shows what every pass did, with one self-contained line per node. For example, `--trace | grep "@3:"` follows line 3 of the source through all passes. `--step 7` shows the full result of a step, `--step 7 --diff` its changes, and `--serve` a web page. Every new compiler gets such a command.
- If Gosetta cannot express something cleanly, propose a change to Gosetta instead of building a workaround.
- Havel needs unpublished versions of Gosetta and go-lean. Clone all three repositories into one directory with a `go.work` file that lists them.

## Current direction

1. Consolidate and streamline the existing code.
2. Rewrite the pipeline with [Gosetta](https://github.com/frederik-jatzkowski/gosetta), the author's tool suite for generating compilers from typed Go specifications. The assembler is done, and HVIL is next.
3. Continue with HVSL, then work towards the front end.

Do not start on a later step unless asked.

## Specifications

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
go run . hvil run <file.hvil>      # compile and execute a program
go run . hvil dump <directory>     # write <file>.ast.json next to each .hvil file
```

Some tests are known to fail. They are listed in `DEFECTS.md`, except for the HVSL compiler tests, which fail because HVIL generation is missing.

### HVIL fixtures

Each directory in `pkg/hvil/testdata` with a `src.hvil` file is a test. Its `spec.json` lists the expected compiler errors, output lines and runtime errors. Names start with `happy_` or `error_` followed by a number, except for complete programs and a few named cases. Add fixtures for every change in behavior. See the [guidelines for `alu` operations](pkg/hvil/testdata/alu/README.md).

### Assembly fixtures

The fixtures in `internal/backend/virtualmachine/assembly/testdata` have the same format, with a `src.hasm` file.

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org), for example `fix(hvil): reject invalid scalar sizes`.
