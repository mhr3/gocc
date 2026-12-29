package gocc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mhr3/gocc/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bloodSource copies the Blood example to a directory of its own: the
// translation leaves its intermediate files next to the source.
func bloodSource(t *testing.T) string {
	t.Helper()
	if _, err := config.FindBlood(); err != nil {
		t.Skip("no Blood compiler")
	}
	if _, err := config.FindClang(); err != nil {
		t.Skip("no clang")
	}
	kernels, err := os.ReadFile("example/blood/kernels.blood")
	require.NoError(t, err)
	source := filepath.Join(t.TempDir(), "kernels.blood")
	require.NoError(t, os.WriteFile(source, kernels, 0o644))
	return source
}

func TestLocalTranslatesBlood(t *testing.T) {
	for _, target := range []string{"avx2", "arm64"} {
		t.Run(target, func(t *testing.T) {
			source := bloodSource(t)
			arch, err := config.For(target)
			require.NoError(t, err)

			translator, err := NewLocal(arch, source, t.TempDir(), "_"+arch.Name, "", "kernels", "-O3")
			require.NoError(t, err)
			require.NoError(t, translator.Translate())
			result, err := translator.Output()
			require.NoError(t, err)

			assert.Equal(t, "kernels_"+arch.Name+".s", result.Asm.Name)
			for _, entry := range []string{"TEXT ·Dot(SB)", "TEXT ·Axpy(SB)", "TEXT ·IndexByte(SB)", "TEXT ·indexByteStringInternal(SB)", "TEXT ·At(SB)"} {
				assert.Contains(t, string(result.Asm.Body), entry)
			}
			assert.Contains(t, string(result.Go.Body), "func Axpy(y []float32, x []float32, k float32)\n")
			assert.Contains(t, string(result.Go.Body), "func IndexByteString(s string, c byte) int {")

			// Only the source is left where it was.
			left, err := os.ReadDir(filepath.Dir(source))
			require.NoError(t, err)
			require.Len(t, left, 1)
			assert.Equal(t, "kernels.blood", left[0].Name())
		})
	}
}

func TestLocalBloodNeedsTheOptimizer(t *testing.T) {
	translator, err := NewLocal(config.ARM64(), bloodSource(t), t.TempDir(), "", "", "kernels", "-O0")
	require.NoError(t, err)

	assert.ErrorContains(t, translator.Translate(), "a Blood source needs the optimizer")
}

func TestLocalBloodRefusesAKernelThatAllocates(t *testing.T) {
	source := bloodSource(t)
	require.NoError(t, os.WriteFile(source, []byte(`namespace kernels

// gocc: Count(xs []uint64) uint64
pub fn count(xs: [u64]) -> u64 {
    let copy: Vec<u64> = []
    for i in 0..xs.len() {
        copy.push(xs[i])
    }
    copy.len()
}
`), 0o644))
	translator, err := NewLocal(config.ARM64(), source, t.TempDir(), "", "", "kernels", "-O3")
	require.NoError(t, err)

	assert.ErrorContains(t, translator.Translate(), "the kernels need the Blood runtime")
}

func TestLocalReportsBloodErrors(t *testing.T) {
	source := bloodSource(t)
	require.NoError(t, os.WriteFile(source, []byte(`namespace kernels

// gocc: Half(x uint32) uint32
pub fn half(x: u32) -> u32 {
    x / two
}
`), 0o644))
	translator, err := NewLocal(config.ARM64(), source, t.TempDir(), "", "", "kernels", "-O3")
	require.NoError(t, err)

	// what the Blood compiler says, about the file as the user knows it
	err = translator.Translate()
	assert.ErrorContains(t, err, "kernels.blood:5")
	assert.ErrorContains(t, err, "two")
}
