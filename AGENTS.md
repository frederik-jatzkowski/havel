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
| Assembly | Symbolic VM instructions with labels | `pkg/architecture/virtualmachine/assembly` |
| Bytecode VM | Register machine that runs the result | `pkg/architecture/virtualmachine` |

HVSL is parsed, and its names and types are resolved. Generating HVIL from it is not implemented.

Other locations:

- `cmd`: the `havel` command
- `pkg/tool`: helpers shared by the compilers (syntax tree nodes, scopes, context)
- `internal/hviltest`: runner for the HVIL test fixtures

## Current direction

1. Consolidate and streamline the existing code. This is the current phase.
2. Probably rewrite the HVIL compiler with [Gosetta](https://github.com/frederik-jatzkowski/gosetta), the author's tool suite for generating compilers from typed Go specifications. The whole pipeline should use it eventually.
3. Continue with HVSL, then work towards the front end.

Do not start on a later step unless asked.

## Specifications

- [HVIL](pkg/hvil/SPEC.md)
- [Bytecode VM](pkg/architecture/virtualmachine/SPEC.md)
- [Assembly](pkg/architecture/virtualmachine/assembly/SPEC.md)
- [Known defects](DEFECTS.md)

The specifications define correct behavior and take precedence over the code.

- When changing behavior, update the specification in the same change.
- Specifications describe only correct behavior. Record differences between them and the code in `DEFECTS.md`.
- Remove an entry from `DEFECTS.md` in the change that fixes it.

## Development

```
go generate ./...                  # create the *_enum.go files, which are not in git
go build ./...
go test ./...
go run . hvil run <file.hvil>      # compile and execute a program
go run . hvil dump <directory>     # write <file>.ast.json next to each .hvil file
```

If a `go.work` file in a parent directory does not list this module, set `GOWORK=off`.

Some tests are known to fail. They are listed in `DEFECTS.md`, except for the HVSL compiler tests, which fail because HVIL generation is missing.

### HVIL fixtures

Each directory in `pkg/hvil/testdata` with a `src.hvil` file is a test. Its `spec.json` lists the expected compiler errors, output lines and runtime errors. Names start with `happy_` or `error_` followed by a number, except for complete programs and a few named cases. Add fixtures for every change in behavior. See the [guidelines for `alu` operations](pkg/hvil/testdata/alu/README.md).

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org), for example `fix(hvil): reject invalid scalar sizes`.
