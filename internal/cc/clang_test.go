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
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"

	"github.com/mhr3/gocc/internal/config"
	"github.com/stretchr/testify/assert"
)

const testSource = "../../example/matmul_avx2.c"

func TestCompiler(t *testing.T) {
	echo, err := find([]string{"echo", "cmd /c echo", "cmd"})
	assert.NoError(t, err)
	assert.NotEmpty(t, echo)

	arch, err := config.For(runtime.GOARCH)
	assert.NoError(t, err)

	compiler := Compiler{
		clang: echo,
		arch:  arch,
	}

	assert.NoError(t, compiler.Compile(context.Background(), testSource, "temp.s", "temp.o"))
}

func TestRemapArm64FrameRegisterRequiresReservedRegisters(t *testing.T) {
	const source = "\tmov\tx29, sp\n\tadd\tx20, x25, #1\n"
	compiler := Compiler{arch: config.ARM64()}

	write := func() string {
		path := t.TempDir() + "/remap.s"
		assert.NoError(t, os.WriteFile(path, []byte(source), 0o644))
		return path
	}

	// Omitting the frame pointer alone must not rewrite X29 into a register
	// that Clang may still have allocated itself.
	path := write()
	assert.NoError(t, compiler.remapArm64FrameRegister(path, []string{"-fomit-frame-pointer", "-mno-stackrealign"}))
	contents, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, source, string(contents))

	path = write()
	assert.NoError(t, compiler.remapArm64FrameRegister(path, arm64RegisterRemapFlags))
	contents, err = os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, "\tmov\tx25, sp\n\tadd\tx26, x25, #1\n", string(contents))
}

func TestFunctionAttributesComeFromTheOptions(t *testing.T) {
	// clang -O3 -mno-red-zone -fno-jump-tables -march=armv8.2-a+sve on a
	// function that does nothing, which the optimizer noticed.
	const ir = `define dso_local void @probe() local_unnamed_addr #0 {
  ret void
}

attributes #0 = { mustprogress nofree norecurse noredzone nosync nounwind willreturn memory(argmem: read) vscale_range(1,16) "min-legal-vector-width"="0" "no-builtins" "no-jump-tables"="true" "target-cpu"="generic" "target-features"="+neon,+sve,+v8.2a" }
`
	attributes, err := parseFunctionAttributes(ir)

	assert.NoError(t, err)
	// Nothing the optimizer found out about the probe may be claimed of
	// another function, nor the width of vectors it does not have.
	assert.Equal(t,
		`noredzone nounwind vscale_range(1,16) "no-builtins" "no-jump-tables"="true" "target-cpu"="generic" "target-features"="+neon,+sve,+v8.2a"`,
		attributes)

	_, err = parseFunctionAttributes("define void @probe() {\n  ret void\n}\n")
	assert.Error(t, err)
}

// find looks for a particular executable in the system
func find(versions []string) (string, error) {
	for _, v := range versions {
		if _, err := exec.LookPath(v); err == nil {
			return v, nil
		}
	}

	return "", fmt.Errorf("gocc: '%s' executable not found)", versions[0])
}
