// Copyright 2022 gorse Project Authors
// Copyright 2023 Roman Atachiants
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/mhr3/gocc/internal/config"
)

// Compiler represents a C/C++ compiler.
type Compiler struct {
	// Diagnostics receives what the compiler prints when it succeeds, which
	// is its warnings. Standard error when nil.
	Diagnostics io.Writer

	arch    *config.Arch
	clang   string
	version string
}

func (c *Compiler) diagnostics() io.Writer {
	if c.Diagnostics != nil {
		return c.Diagnostics
	}
	return os.Stderr
}

var arm64X29Register = regexp.MustCompile(`\b([xw])29\b`)
var arm64X20Register = regexp.MustCompile(`\b([xw])20\b`)

// arm64RegisterRemapFlags are the compiler flags that must all be present
// before the X29/X20 rewrite is applied: the frame pointer must be omitted,
// and the destination registers must be reserved from the register allocator
// so the rewrite cannot alias them with the compiler's own X25/X26 uses.
var arm64RegisterRemapFlags = []string{"-fomit-frame-pointer", "-mno-stackrealign", "-ffixed-x25", "-ffixed-x26"}

func (c *Compiler) remapArm64FrameRegister(assembly string, args []string) error {
	if c.arch.Name != "arm64" {
		return nil
	}
	for _, flag := range arm64RegisterRemapFlags {
		if !slicesContains(args, flag) {
			return nil
		}
	}
	contents, err := os.ReadFile(assembly)
	if err != nil {
		return err
	}
	// Go owns R29 for its frame chain. Clang's ARM64 backend can still use X29
	// as a general callee-saved register after omitting the C frame pointer, so
	// move that allocation to X25. Callers that enable this rewrite reserve X25
	// from Clang, leaving it available as a normal (non-Go-reserved) register.
	contents = arm64X29Register.ReplaceAll(contents, []byte("${1}25"))
	// cmd/asm uses R20 while establishing larger ARM64 frames, before the C
	// body has a chance to preserve the incoming C-ABI value. X26 is also
	// reserved by callers of this mode, so move Clang's X20 allocation there.
	contents = arm64X20Register.ReplaceAll(contents, []byte("${1}26"))
	return os.WriteFile(assembly, contents, 0o644)
}

func slicesContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// NewCompiler creates a new compiler.
func NewCompiler(arch *config.Arch) (*Compiler, error) {
	var version string

	clang, err := config.FindClang()
	if err != nil {
		return nil, err
	}

	versionOutput, err := runCommand(context.Background(), clang, "--version")
	if err != nil {
		return nil, err
	}

	if parts := strings.SplitN(versionOutput, "\n", 2); len(parts) > 0 {
		version = strings.TrimSpace(parts[0])
	}

	return &Compiler{
		arch:    arch,
		clang:   clang,
		version: version,
	}, nil
}

func (c *Compiler) Version() string {
	return c.version
}

// isLLVMIR reports whether a source is LLVM IR, made by the frontend of
// another language, rather than C.
func isLLVMIR(source string) bool {
	return strings.HasSuffix(source, ".ll")
}

// arguments returns the options clang is run with for a C source, or for
// LLVM IR.
func (c *Compiler) arguments(llvmIR bool, compilerArgs []string) []string {
	defaults := []string{
		"-mno-red-zone",
		"-mstackrealign",
		"-mllvm",
		"-inline-threshold=1000",
		"-fno-asynchronous-unwind-tables",
		"-fno-exceptions",
		"-fno-rtti",
		"-fno-jump-tables",
	}
	if llvmIR {
		// IR has the floating point semantics of the language it was made
		// from; neither relax them nor fuse its operations. Its target
		// triple is spelled by its frontend, the one clang is given wins.
		defaults = append(defaults, "-ffp-contract=off", "-Wno-override-module")
	} else {
		defaults = append(defaults, "-ffast-math")
	}
	defaults = append(defaults, "-Wno-unused-command-line-argument")
	// User options come last so they can intentionally override gocc's
	// conservative defaults (for example -mno-stackrealign on ARM64).
	args := append(defaults, c.arch.ClangFlags...)
	args = append(args, compilerArgs...)
	// Generated functions cannot rely on a hosted C runtime. Keep this after
	// user options so -fhosted cannot accidentally enable libc assumptions.
	return append(args, "-ffreestanding")
}

// FunctionAttributes returns the LLVM function attributes that the options
// LLVM IR is compiled with stand for.
//
// Most of what the options ask for reaches the code generator as attributes
// of each function, which clang writes when it compiles C: the instruction
// set, the red zone, jump tables, the frame pointer, reserved registers. IR
// that another frontend made has attributes of its own and is not touched by
// the command line, so it has to be given these to be compiled the way C is.
func (c *Compiler) FunctionAttributes(ctx context.Context, compilerArgs ...string) (string, error) {
	args := append([]string{"-x", "c", "-", "-S", "-emit-llvm", "-o", "-"}, c.arguments(true, compilerArgs)...)
	cmd := exec.CommandContext(ctx, c.clang, args...)
	cmd.Stdin = strings.NewReader("void probe(void) {}\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	switch {
	case err == nil:
	case ctx.Err() != nil:
		return "", ctx.Err()
	case stderr.Len() > 0:
		return "", errors.New(stderr.String())
	default:
		return "", err
	}
	return parseFunctionAttributes(string(output))
}

var attributeGroup = regexp.MustCompile(`(?m)^attributes #\d+ = \{ (.*) \}$`)

// parseFunctionAttributes extracts, from the IR clang made of a function,
// the attributes that come from its options.
//
// Those are the ones written as strings, and a few keywords. Every other
// keyword is something the optimizer found out about that function, such as
// that it reads no memory, and holds for no other.
func parseFunctionAttributes(ir string) (string, error) {
	match := attributeGroup.FindStringSubmatch(ir)
	if match == nil {
		return "", errors.New("gocc: clang gave its function no attributes")
	}

	var kept []string
	for rest := match[1]; rest != ""; rest = strings.TrimLeft(rest, " ") {
		// An attribute ends at the first space outside quotes and brackets.
		end, depth, quoted := len(rest), 0, false
	scan:
		for i := range len(rest) {
			switch char := rest[i]; {
			case char == '"':
				quoted = !quoted
			case quoted:
			case char == '(':
				depth++
			case char == ')':
				depth--
			case char == ' ' && depth == 0:
				end = i
				break scan
			}
		}
		attribute := rest[:end]
		rest = rest[end:]

		switch {
		case strings.HasPrefix(attribute, `"min-legal-vector-width"`):
			// The width of the vectors of the C function, which had none.
		case strings.HasPrefix(attribute, `"`),
			attribute == "noredzone", attribute == "nounwind",
			strings.HasPrefix(attribute, "vscale_range("):
			kept = append(kept, attribute)
		}
	}
	return strings.Join(kept, " "), nil
}

// Compile compiles the source file, C or LLVM IR, to assembly and then to
// object. The compiler is killed when ctx ends.
func (c *Compiler) Compile(ctx context.Context, source, assembly, object string, compilerArgs ...string) error {
	args := c.arguments(isLLVMIR(source), compilerArgs)

	compileOutput, err := runCommandAndLog(ctx, c.clang, append([]string{"-S", "-c", source, "-o", assembly}, args...)...)
	// Compile to assembly first
	if err != nil {
		return err
	}
	if compileOutput != "" {
		fmt.Fprintln(c.diagnostics(), compileOutput)
	}
	if err := c.remapArm64FrameRegister(assembly, args); err != nil {
		return err
	}

	// Use clang to compile to object
	objOutput, err := runCommandAndLog(ctx, c.clang, append([]string{"-c", assembly, "-o", object}, args...)...)
	if err != nil {
		return err
	}
	if objOutput != "" {
		fmt.Fprintln(c.diagnostics(), objOutput)
	}

	return nil
}

// runCommandAndLog runs a command and extract its output.
func runCommandAndLog(ctx context.Context, name string, args ...string) (string, error) {
	cmd := fmt.Sprintf("%s %s", name, strings.Join(args, " "))
	fmt.Printf("Running %q\n", cmd)

	return runCommand(ctx, name, args...)
}

func runCommand(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return string(output), nil
	}

	switch {
	case ctx.Err() != nil:
		// killed because the context ended, whatever it printed until then
		return "", ctx.Err()
	case len(output) > 0:
		return "", errors.New(string(output))
	default:
		return "", err
	}
}
