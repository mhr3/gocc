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
package gocc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mhr3/gocc/internal/asm"
	"github.com/mhr3/gocc/internal/blood"
	"github.com/mhr3/gocc/internal/cc"
	"github.com/mhr3/gocc/internal/config"
)

// Local translates a C or a Blood file to Go assembly
type Local struct {
	Arch    *config.Arch
	Clang   *cc.Compiler
	ObjDump *cc.Disassembler
	// Blood is set for a source written in Blood. Its compiler makes the
	// LLVM IR, in the file IR, that clang is given in place of the source.
	Blood      *blood.Compiler
	IR         string
	Source     string
	FuncSuffix string
	Assembly   string
	Object     string
	GoAssembly string
	GoStub     string
	Package    string
	Options    []string
	// WithInternalFunctions enables the compiler and ABI conventions required
	// for C functions that call compiler-emitted helper functions.
	WithInternalFunctions bool
}

func appendCompilerOption(options []string, option string) []string {
	if slices.Contains(options, option) {
		return options
	}
	return append(options, option)
}

func (t *Local) compilerOptions() []string {
	options := slices.Clone(t.Options)
	if !t.WithInternalFunctions {
		return options
	}

	if t.Arch.Name == "arm64" {
		// The ARM64 assembly rewrite moves Clang's X29 and X20 allocations to
		// these registers, so keep them unavailable during register allocation.
		options = appendCompilerOption(options, "-ffixed-x25")
		options = appendCompilerOption(options, "-ffixed-x26")
	}
	options = appendCompilerOption(options, "-mno-stackrealign")
	options = appendCompilerOption(options, "-fomit-frame-pointer")
	return options
}

func validateInternalFunctionOptIn(functions []asm.Function, enabled bool) error {
	if enabled {
		return nil
	}

	for _, function := range functions {
		if function.Internal {
			continue
		}
		for _, line := range function.Lines {
			target, ok := asm.BranchTarget(line)
			if !ok {
				continue
			}
			return fmt.Errorf(
				"C function %q calls %q; pass --with-internal-functions to enable C helper calls",
				function.Name, target,
			)
		}
	}

	return nil
}

// NewLocal creates a new translator that uses locally installed toolchain
func NewLocal(arch *config.Arch, source, outputDir, suffix, functionSuffix, packageName string, options ...string) (*Local, error) {
	sourceExt := filepath.Ext(source)
	noExtSourcePath := source[:len(source)-len(sourceExt)]
	noExtSourceBase := filepath.Base(noExtSourcePath)
	clang, err := cc.NewCompiler(arch)
	if err != nil {
		return nil, err
	}

	objdump, err := cc.NewDisassembler(arch)
	if err != nil {
		return nil, err
	}

	if packageName == "" {
		packageName = packageOf(outputDir)
	}

	var (
		bloodCompiler *blood.Compiler
		ir            string
	)
	if blood.IsSource(source) {
		if bloodCompiler, err = blood.NewCompiler(); err != nil {
			return nil, err
		}
		ir = fmt.Sprintf("%s.ll", noExtSourcePath)
	}

	return &Local{
		Arch:       arch,
		Clang:      clang,
		ObjDump:    objdump,
		Blood:      bloodCompiler,
		IR:         ir,
		Source:     source,
		FuncSuffix: functionSuffix,
		Assembly:   fmt.Sprintf("%s.s", noExtSourcePath),
		Object:     fmt.Sprintf("%s.o", noExtSourcePath),
		GoAssembly: filepath.Join(outputDir, fmt.Sprintf("%s%s.s", noExtSourceBase, suffix)),
		GoStub:     filepath.Join(outputDir, fmt.Sprintf("%s%s.go", noExtSourceBase, suffix)),
		Package:    packageName,
		Options:    options,
	}, nil
}

// packageOf returns the package name to use for files written to a
// directory when none is given: the name of the directory.
func packageOf(outputDir string) string {
	if abs, err := filepath.Abs(outputDir); err == nil {
		outputDir = abs
	}
	return filepath.Base(outputDir)
}

// Translate translates the source file to Go assembly
func (t *Local) Translate() error {
	return t.TranslateContext(context.Background())
}

// lowerBlood compiles a Blood source to the LLVM IR that clang is given in
// its place, and returns the functions that IR defines.
func (t *Local) lowerBlood(ctx context.Context, compilerOptions []string) ([]asm.Function, error) {
	// What Blood writes is IR for an optimizer: without one its SIMD types
	// are function calls, and what it leaves for its runtime stays.
	level := "-O0"
	for _, option := range compilerOptions {
		if strings.HasPrefix(option, "-O") {
			level = option
		}
	}
	if level == "-O0" {
		return nil, errors.New("gocc: a Blood source needs the optimizer, pass -O1 or higher")
	}

	unit, err := blood.Parse(t.Source)
	if err != nil {
		return nil, err
	}
	attributes, err := t.Clang.FunctionAttributes(ctx, compilerOptions...)
	if err != nil {
		return nil, err
	}
	// Blood compiles for the target clang is given, the host without one.
	target := ""
	for _, flag := range t.Arch.ClangFlags {
		if triple, found := strings.CutPrefix(flag, "--target="); found {
			target = triple
		}
	}
	if err := t.Blood.Lower(ctx, unit, target, attributes, t.IR); err != nil {
		return nil, err
	}
	return unit.Functions, nil
}

// TranslateContext translates the source file to Go assembly. The compilers
// and the disassembler are killed when ctx ends.
func (t *Local) TranslateContext(ctx context.Context) error {
	compilerOptions := t.compilerOptions()

	var (
		functions []asm.Function
		err       error
		// what clang compiles
		input = t.Source
		meta  = asm.GeneratorMeta{
			ClangVersion: t.Clang.Version(),
			Options:      compilerOptions,
		}
	)
	if t.Blood != nil {
		functions, err = t.lowerBlood(ctx, compilerOptions)
		input, meta.BloodVersion = t.IR, t.Blood.Version()
	} else {
		functions, err = cc.Parse(t.Source)
	}
	if err != nil {
		return err
	}

	// Compile the source file to assembly
	if err := t.Clang.Compile(ctx, input, t.Assembly, t.Object, compilerOptions...); err != nil {
		return err
	}
	if t.Blood != nil {
		if err := blood.CheckObject(t.Object); err != nil {
			return err
		}
	}

	// Disassemble the object file and extract machine code
	assembly, err := t.ObjDump.Disassemble(ctx, t.Assembly, t.Object)
	if err != nil {
		return err
	}

	foundMapping := false
	preserveCABI := t.WithInternalFunctions || slices.Contains(compilerOptions, "-fomit-frame-pointer")
	annotatedNames := make(map[string]struct{}, len(functions))
	for _, function := range functions {
		annotatedNames[function.Name] = struct{}{}
	}
	// Map the machine code to the assembly one
	for _, v := range assembly {
		assemblyName := v.Name
		idx := slices.IndexFunc(functions, func(cFn asm.Function) bool {
			return assemblyName == cFn.Name
		})
		if idx == -1 {
			// try one more time without the underscore prefix
			assemblyName := strings.TrimPrefix(assemblyName, "_")
			idx = slices.IndexFunc(functions, func(cFn asm.Function) bool {
				return assemblyName == cFn.Name
			})
		}
		if idx == -1 {
			// Keep compiler-emitted helper functions only when explicitly enabled.
			// They use the C register ABI internally and are intentionally omitted
			// from the generated Go stub.
			if _, annotated := annotatedNames[assemblyName]; !annotated && t.WithInternalFunctions {
				v.Internal = true
				functions = append(functions, v)
			}
			continue
		}
		foundMapping = true

		functions[idx].Consts = v.Consts
		functions[idx].Lines = v.Lines
		functions[idx].PreserveCABI = preserveCABI
	}

	_ = t.Close()

	if !foundMapping {
		return errors.New("cannot find mapping to machine code")
	}
	if err := validateInternalFunctionOptIn(functions, t.WithInternalFunctions); err != nil {
		return err
	}

	// apply the function suffix, this needs to be done after the mapping
	for i := range functions {
		functions[i].GoFunc.Name += t.FuncSuffix
		for j := range functions[i].Variants {
			functions[i].Variants[j].Name += t.FuncSuffix
		}
	}

	// Generate the assembly first: it performs the final validation, and a
	// rejected translation must not leave a stub without an implementation.
	if err := asm.GenerateFile(t.Arch, t.GoAssembly, t.Source, functions, meta); err != nil {
		return err
	}

	// Generate the Go stubs for the functions
	return asm.GenerateGoStubs(t.Arch, t.Package, t.GoStub, functions)
}

// Output returns the generated files, named without their directory.
func (t *Local) Output() (*CompileResult, error) {
	goFile, err := os.ReadFile(t.GoStub)
	if err != nil {
		return nil, err
	}

	asmFile, err := os.ReadFile(t.GoAssembly)
	if err != nil {
		return nil, err
	}

	return &CompileResult{
		Asm: File{Name: filepath.Base(t.GoAssembly), Body: asmFile},
		Go:  File{Name: filepath.Base(t.GoStub), Body: goFile},
	}, nil
}

// Cleanup cleans up the temporary files
func (t *Local) Close() error {
	var ir error
	if t.IR != "" {
		ir = os.Remove(t.IR)
	}
	return errors.Join(
		os.Remove(t.Assembly),
		os.Remove(t.Object),
		ir,
	)
}
