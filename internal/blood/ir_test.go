package blood

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/mhr3/gocc/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testdata/kernels.ll is what Blood 0.0.25 wrote for testdata/kernels.blood
// and the program of its unit, for aarch64-linux-gnu.
func testModule(t *testing.T) (*Unit, string) {
	t.Helper()
	unit, err := Parse("testdata/kernels.blood")
	require.NoError(t, err)
	ir, err := os.ReadFile("testdata/kernels.ll")
	require.NoError(t, err)
	return unit, string(ir)
}

func TestRewriteDefinesKernelsAsCFunctions(t *testing.T) {
	unit, ir := testModule(t)

	module, err := rewrite(ir, unit.namespace, unit.kernels, `nounwind noredzone "no-jump-tables"="true"`)
	require.NoError(t, err)

	// What the asm.Function of each kernel promises: a pointer and a length
	// for a slice, written to or not, and a bool that fills its byte.
	assert.Contains(t, module, "define zeroext i1 @above(ptr %p0, i64 %p0_len, i32 %p1) #0 {")
	assert.Contains(t, module, "define i32 @at(ptr %p0, i64 %p0_len, i64 %p1) #0 {")
	assert.Contains(t, module, "define void @fill(ptr %p0, i64 %p0_len, i16 %p1) #0 {")
	assert.Contains(t, module, `attributes #0 = { nounwind noredzone "no-jump-tables"="true" }`)
	assert.NotContains(t, module, "target-cpu")
	assert.NotContains(t, module, driverNamespace)
	assert.NotContains(t, module, "blood$")

	clang, err := config.FindClang()
	if err != nil {
		t.Skip("no clang to compile the module with")
	}
	compiler := exec.Command(clang, "-x", "ir", "-", "-S", "-O2", "--target=aarch64-linux-gnu", "-Wno-override-module", "-o", "-")
	compiler.Stdin = strings.NewReader(module)
	var diagnostics bytes.Buffer
	compiler.Stderr = &diagnostics
	assembly, err := compiler.Output()
	require.NoError(t, err, "%s", diagnostics.String())

	for _, label := range []string{"\nabove:", "\nat:", "\nfill:"} {
		assert.Contains(t, string(assembly), label)
	}
	// The bounds check of at stops the program where it is. Nothing is left
	// to call: not the runtime, not the Blood functions, not the program.
	assert.Contains(t, string(assembly), "\tbrk\t")
	assert.NotContains(t, string(assembly), "\tbl\t")
	assert.NotContains(t, string(assembly), "__blood")
	assert.NotContains(t, string(assembly), "\nblood_")
}

func TestRewriteRefusesAnotherLowering(t *testing.T) {
	unit, ir := testModule(t)

	tests := []struct {
		name     string
		old, new string
		want     string
	}{
		{
			name: "a mut slice passed as a pointer and a length",
			old:  "ptr noalias nonnull nocapture align 8 dereferenceable(16) %arg_0, i16",
			new:  "ptr %arg_0_ptr, i64 %arg_0_len, i16",
			want: "fill is lowered to i8(ptr %arg_0_ptr, i64 %arg_0_len, i16 noundef %arg_1)",
		},
		{
			name: "a slice passed by reference",
			old:  "ptr noalias readonly nocapture align 4 %arg_0_ptr, i64 noundef %arg_0_len, i64",
			new:  "ptr %arg_0, i64",
			want: "at is lowered to i32(ptr %arg_0, i64 noundef %arg_1)",
		},
		{
			name: "a result returned with a status",
			old:  "define internal fastcc noundef i32 @blood$gocc_kernels.at$",
			new:  "define internal fastcc { i32, i8 } @blood$gocc_kernels.at$",
			want: "at is lowered to }(",
		},
		{
			name: "a kernel that is not in the module",
			old:  "@blood$gocc_kernels.above$",
			new:  "@blood$gocc_kernels.above_1$",
			want: "the IR does not define above",
		},
		{
			name: "a module without the program",
			old:  "@blood$gocc_kernels.goccdriver.main$",
			new:  "@blood$gocc_kernels.main$",
			want: "the IR lacks the program that calls the kernels",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Contains(t, ir, tt.old)
			_, err := rewrite(strings.ReplaceAll(ir, tt.old, tt.new), unit.namespace, unit.kernels, "nounwind")
			assert.ErrorContains(t, err, tt.want)
		})
	}
}

func TestRewriteRefusesANameOfTheRuntime(t *testing.T) {
	unit, ir := testModule(t)
	require.Contains(t, ir, "declare void @free(ptr)")

	// a kernel called free, as the module of one would be
	ir = strings.ReplaceAll(ir, "@blood$gocc_kernels.at$", "@blood$gocc_kernels.free$")
	unit.kernels[1].name = "free"

	_, err := rewrite(ir, unit.namespace, unit.kernels, "nounwind")
	assert.ErrorContains(t, err, "free: the Blood runtime uses this name")
}

func TestProgramCallsEveryKernel(t *testing.T) {
	unit, _ := testModule(t)

	assert.Equal(t, `namespace kernels.goccdriver

pub fn main() {
    let a0_0: Vec<i32> = []
    let _ = kernels.above(a0_0, 0)
    let a1_0: Vec<u32> = []
    let _ = kernels.at(a1_0, 0)
    let a2_0: Vec<u16> = []
    kernels.fill(mut a2_0, 0)
}
`, unit.program())
}
