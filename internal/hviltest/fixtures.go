// Package hviltest runs directories of test programs with their expected errors and output.
package hviltest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine"
	"github.com/frederik-jatzkowski/havel/pkg/architecture/virtualmachine/bytecode"
)

type Compile func(path string, source []byte) (*bytecode.P, error)

// ErrNotGenerated is returned by a compiler that accepts a program but cannot generate bytecode for it yet.
var ErrNotGenerated = errors.New("generating bytecode is not implemented")

// compilerError is an expected error. Either Contains is set, or Position and, except for HVSL, Message.
type compilerError struct {
	Contains string `json:"contains"`
	Position string `json:"position"`
	Message  string `json:"message"`
	// OldCompiler is what the old HVIL compiler reports instead.
	OldCompiler string `json:"old_compiler"`
}

type runtimeError struct {
	Contains string `json:"contains"`
}

type expectation struct {
	Compiler struct {
		Errors []compilerError `json:"errors"`
	} `json:"compiler"`
	Execution struct {
		StdoutLines []string       `json:"stdout_lines"`
		Errors      []runtimeError `json:"errors"`
	} `json:"execution"`
}

// Run tests each directory below root that contains the given source file.
func Run(t *testing.T, root, file string, compile Compile) {
	t.Helper()

	for _, directory := range Directories(t, root, file) {
		t.Run(directory, func(t *testing.T) {
			t.Parallel()

			for _, problem := range check(t, filepath.Join(root, directory), file, compile, compilerError.reportedBy).problems {
				t.Error(problem)
			}
		})
	}
}

// RunOld is Run for the old HVIL compiler. The known failures must fail, so that the list stays correct.
func RunOld(t *testing.T, root, file string, knownFailures []string, compile Compile) {
	t.Helper()
	runWithFailures(t, root, file, knownFailures, compile, compilerError.reportedByOld)
}

// RunHVSL is RunOld for the HVSL compiler. Only the positions of errors are compared, because HVSL doesn't define
// their wording yet. If the compiler returns ErrNotGenerated for a valid program, the test is skipped after the checks.
func RunHVSL(t *testing.T, root, file string, knownFailures []string, compile Compile) {
	t.Helper()
	runWithFailures(t, root, file, knownFailures, compile, compilerError.reportedAt)
}

func runWithFailures(
	t *testing.T,
	root, file string,
	knownFailures []string,
	compile Compile,
	reported func(compilerError, string, error) bool,
) {
	t.Helper()

	directories := Directories(t, root, file)
	for _, directory := range knownFailures {
		require.Contains(t, directories, directory, "a known failure does not exist")
	}

	for _, directory := range directories {
		t.Run(directory, func(t *testing.T) {
			t.Parallel()

			result := check(t, filepath.Join(root, directory), file, compile, reported)
			if slices.Contains(knownFailures, directory) {
				assert.NotEmpty(t, result.problems, "the fixture passes and is no longer a known failure")

				return
			}

			for _, problem := range result.problems {
				t.Error(problem)
			}

			if result.notGenerated {
				t.Skip("accepted as expected, but not executed: " + ErrNotGenerated.Error())
			}
		})
	}
}

// Directories returns the directories below root that contain the file. Their paths are relative and use slashes.
func Directories(t *testing.T, root, file string) []string {
	t.Helper()

	var directories []string

	require.NoError(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() != file {
			return err
		}

		directory, err := filepath.Rel(root, filepath.Dir(path))
		directories = append(directories, filepath.ToSlash(directory))

		return err
	}))
	require.NotEmpty(t, directories)

	return directories
}

// reportedBy reports whether an error has the form "file:line:column: stage: message" with the expected parts.
func (e compilerError) reportedBy(file string, err error) bool {
	if e.Contains != "" {
		return strings.Contains(err.Error(), e.Contains)
	}

	_, rest, found := strings.Cut(err.Error(), file+":"+e.Position+": ")
	_, message, hasStage := strings.Cut(rest, ": ")

	return found && hasStage && message == e.Message
}

func (e compilerError) reportedByOld(file string, err error) bool {
	if e.OldCompiler != "" {
		return strings.Contains(err.Error(), e.OldCompiler)
	}

	return strings.Contains(err.Error(), file+":"+e.Position+" "+e.Message)
}

// reportedAt reports whether the error starts with the expected position, whatever its message is.
func (e compilerError) reportedAt(file string, err error) bool {
	position := regexp.MustCompile(regexp.QuoteMeta(file) + `:(\d+:\d+)\b`).FindStringSubmatch(err.Error())

	return position != nil && position[1] == e.Position
}

// result is what check found out about a program.
type result struct {
	problems []string
	// notGenerated is set if the program was accepted but could not be executed.
	notGenerated bool
}

// check compiles and runs a program and returns everything that differs from its expectation.
func check(
	t *testing.T,
	directory, file string,
	compile Compile,
	reported func(compilerError, string, error) bool,
) (found result) {
	t.Helper()

	path := filepath.Join(directory, file)
	source, err := os.ReadFile(path)
	require.NoError(t, err)
	data, err := os.ReadFile(filepath.Join(directory, "spec.json"))
	require.NoError(t, err)

	var expected expectation

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&expected))

	defer func() {
		if cause := recover(); cause != nil {
			found.problems = append(found.problems, "panic: "+strings.TrimSpace(toString(cause)))
		}
	}()

	byteCode, err := compile(path, source)

	notGenerated := errors.Is(err, ErrNotGenerated)
	if notGenerated {
		err = nil
	}

	if len(expected.Compiler.Errors) > 0 && err == nil {
		return result{problems: []string{"expected a compiler error"}}
	}

	if len(expected.Compiler.Errors) == 0 && err != nil {
		return result{problems: []string{"unexpected compiler error: " + err.Error()}}
	}

	if notGenerated {
		return result{notGenerated: true}
	}

	if err != nil {
		for _, want := range expected.Compiler.Errors {
			if !reported(want, file, err) {
				found.problems = append(found.problems, "expected compiler error "+toString(want)+" but got: "+err.Error())
			}
		}

		return found
	}

	stdout := &bytes.Buffer{}
	err = virtualmachine.New(1024*1024, &bytes.Buffer{}, stdout, io.Discard).Execute(byteCode)

	return result{problems: append(checkError(expected.Execution.Errors, err), checkOutput(expected, stdout.String())...)}
}

func checkError(expected []runtimeError, err error) []string {
	if len(expected) == 0 && err != nil {
		return []string{"unexpected runtime error: " + err.Error()}
	}

	if len(expected) > 0 && err == nil {
		return []string{"expected a runtime error"}
	}

	var problems []string

	for _, want := range expected {
		if !strings.Contains(err.Error(), want.Contains) {
			problems = append(problems, "expected runtime error "+want.Contains+" but got: "+err.Error())
		}
	}

	return problems
}

// checkOutput compares the output line by line. After a runtime error, the output ends with the report of the VM.
func checkOutput(expected expectation, output string) []string {
	lines, want := strings.Split(strings.TrimSuffix(output, "\n"), "\n"), expected.Execution.StdoutLines
	if output == "" {
		lines = nil
	}

	if len(lines) < len(want) || len(lines) > len(want) && len(expected.Execution.Errors) == 0 {
		return []string{"expected output " + toString(want) + " but got " + toString(lines)}
	}

	var problems []string

	for i, line := range want {
		if !strings.HasSuffix(lines[i], line) {
			problems = append(problems, "expected line "+toString(line)+" but got "+toString(lines[i]))
		}
	}

	return problems
}

func toString(value any) string {
	if err, ok := value.(error); ok {
		return err.Error()
	}

	text, err := json.Marshal(value)
	if err != nil {
		return errors.Join(errors.New("cannot show value"), err).Error()
	}

	return string(text)
}
