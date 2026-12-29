package blood

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mhr3/gocc/internal/asm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseSource(t *testing.T, source string) (*Unit, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kernels.blood")
	require.NoError(t, os.WriteFile(path, []byte(source), 0o644))
	return Parse(path)
}

func TestParseDeclaresSlicesAsPointerAndLength(t *testing.T) {
	unit, err := parseSource(t, `namespace my.kernels

// not a kernel: no directive
pub fn helper(a: u8) -> u8 { a }

// Adds k times x to y.
//
// gocc: Axpy(dst []float32, src []float32, k float32)
@overflow(wrap)
pub fn axpy(
    mut y: [f32],
    x: [f32], // read only
    k: f32,
) {
}

// gocc: Count(text string, c byte, from int) uint32
pub fn count(s: [u8], c: u8, from: i64) -> u32 { 0 }
`)
	require.NoError(t, err)
	require.Len(t, unit.Functions, 2)
	assert.Equal(t, "my.kernels", unit.namespace)

	axpy := unit.Functions[0]
	assert.Equal(t, "axpy", axpy.Name)
	assert.Equal(t, "Axpy", axpy.GoFunc.Name)
	assert.Nil(t, axpy.Ret)
	// A slice has three words in the frame of Go, of which the Blood
	// function is passed two.
	assert.Equal(t, []asm.Param{
		{Name: "y", Type: "float", IsPointer: true, GoName: "dst_base"},
		{Name: "y_len", Type: "uint64_t", GoName: "dst_len", FrameGap: 8},
		{Name: "x", Type: "float", IsPointer: true, GoName: "src_base"},
		{Name: "x_len", Type: "uint64_t", GoName: "src_len", FrameGap: 8},
		{Name: "k", Type: "float", GoName: "k"},
	}, axpy.Params)
	assert.Equal(t, []param{
		{name: "y", elem: "f32", slice: true, mut: true},
		{name: "x", elem: "f32", slice: true},
		{name: "k", elem: "f32"},
	}, unit.kernels[0].params)

	count := unit.Functions[1]
	// A string has two words, and nothing to skip.
	assert.Equal(t, []asm.Param{
		{Name: "s", Type: "uint8_t", IsPointer: true, GoName: "text_base"},
		{Name: "s_len", Type: "uint64_t", GoName: "text_len"},
		{Name: "c", Type: "uint8_t", GoName: "c"},
		{Name: "from", Type: "int64_t", GoName: "from"},
	}, count.Params)
	assert.Equal(t, &asm.Param{Type: "uint32_t", Name: "ret"}, count.Ret)
}

func TestParseVariants(t *testing.T) {
	unit, err := parseSource(t, `namespace k
// gocc: ValidString(data string) bool
// gocc-variant: Valid(data []byte) bool
pub fn valid(data: [u8]) -> bool { true }
`)
	require.NoError(t, err)

	valid := unit.Functions[0]
	// declared with the []byte form, whose frame the string one is given
	assert.Equal(t, "Valid", valid.GoFunc.Name)
	assert.Equal(t, 8, valid.Params[1].FrameGap)
	require.Len(t, valid.Variants, 1)
	assert.Equal(t, "ValidString", valid.Variants[0].Name)
}

func TestParseRefuses(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "an element type other than that of the Go slice",
			source: "namespace k\n// gocc: Sum(xs []float32) float32\npub fn sum(xs: [f64]) -> f32 { 0.0 }\n",
			want:   `sum: param "xs": expected [f32] or mut [f32] for the Go type []float32, got [f64]`,
		},
		{
			name:   "a signed integer for an unsigned one",
			source: "namespace k\n// gocc: Abs(x uint32) uint32\npub fn abs(x: i32) -> u32 { 0 }\n",
			want:   `abs: param "x": expected u32 for the Go type uint32, got i32`,
		},
		{
			name:   "a string the function writes to",
			source: "namespace k\n// gocc: Upper(s string)\npub fn upper(mut s: [u8]) {}\n",
			want:   `upper: param "s": expected [u8] for the Go type string, got mut [u8]`,
		},
		{
			name: "a string variant of a slice the function writes to",
			source: "namespace k\n// gocc: Upper(s []byte)\n// gocc-variant: UpperString(s string)\n" +
				"pub fn upper(mut s: [u8]) {}\n",
			want: `upper: variant UpperString: param "s" is written to and cannot be a string`,
		},
		{
			name:   "a result Go does not declare",
			source: "namespace k\n// gocc: Sum(xs []int64)\npub fn sum(xs: [i64]) -> i64 { 0 }\n",
			want:   "Sum: go function is missing a return type",
		},
		{
			name:   "a result of another type",
			source: "namespace k\n// gocc: Sum(xs []int64) int32\npub fn sum(xs: [i64]) -> i64 { 0 }\n",
			want:   "sum: expected the result i32 for the Go type int32, got i64",
		},
		{
			name:   "another number of parameters",
			source: "namespace k\n// gocc: Sum(xs []int64, n int) int64\npub fn sum(xs: [i64]) -> i64 { 0 }\n",
			want:   "sum: Sum has 2 parameters, the Blood function 1",
		},
		{
			name:   "a function that can fail",
			source: "namespace k\n// gocc: First(xs []uint32) uint32\npub fn first(xs: [u32]) -> u32 fails { NotFound } { 0 }\n",
			want:   `first: unsupported result "-> u32 fails"`,
		},
		{
			name:   "a type passed by more than its value",
			source: "namespace k\n// gocc: Len(s string) int\npub fn len(s: str) -> i64 { 0 }\n",
			want:   `len: param "s": unsupported type str`,
		},
		{
			name:   "a generic function",
			source: "namespace k\n// gocc: Id(x int) int\npub fn id<T>(x: T) -> T { x }\n",
			want:   "id: a generic function cannot be compiled on its own",
		},
		{
			name:   "a function other namespaces cannot call",
			source: "namespace k\n// gocc: Id(x int) int\nfn id(x: i64) -> i64 { x }\n",
			want:   "id: a function with a gocc directive has to be pub",
		},
		{
			name:   "a directive of C",
			source: "namespace k\n// gocc: Sum(xs []int64) int64\n// gocc-omit-cap: xs\npub fn sum(xs: [i64]) -> i64 { 0 }\n",
			want:   "sum: gocc-omit-cap is for C",
		},
		{
			name:   "a directive on nothing",
			source: "namespace k\n// gocc: Sum(xs []int64) int64\n\npub fn sum(xs: [i64]) -> i64 { 0 }\n",
			want:   "kernels.blood:3: the gocc directive above is not followed by a function",
		},
		{
			name:   "a file without a namespace",
			source: "// gocc: Sum(xs []int64) int64\npub fn sum(xs: [i64]) -> i64 { 0 }\n",
			want:   "declares no namespace",
		},
		{
			name:   "a file without kernels",
			source: "namespace k\npub fn sum(xs: [i64]) -> i64 { 0 }\n",
			want:   "no function annotations found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseSource(t, tt.source)
			assert.ErrorContains(t, err, tt.want)
		})
	}
}
