//go:build !noasm && (amd64 || arm64)

package blood

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/cpu"
)

// trapEnv makes the test binary index a slice out of range instead of
// running its tests.
const trapEnv = "GOCC_BLOOD_TRAP"

func TestMain(m *testing.M) {
	if runtime.GOARCH == "amd64" && !cpu.X86.HasAVX2 {
		fmt.Println("skipped: the amd64 kernels are compiled for AVX2")
		return
	}
	if os.Getenv(trapEnv) != "" {
		fmt.Println("read", At([]uint32{1, 2, 3}, 3))
		return
	}
	os.Exit(m.Run())
}

// lengths cover no vector, one, several, and every size of the remainder.
var lengths = []int{0, 1, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 100, 1000}

// sequence returns n small whole numbers, whose sums and products are exact
// in whichever order they are computed.
func sequence(n, seed int) []float32 {
	values := make([]float32, n)
	for i := range values {
		values[i] = float32((i*7+seed)%13 - 6)
	}
	return values
}

func TestDot(t *testing.T) {
	for _, n := range lengths {
		a, b := sequence(n, 1), sequence(n, 5)
		var want float32
		for i := range a {
			want += a[i] * b[i]
		}
		assert.Equal(t, want, Dot(a, b), "%d elements", n)
	}
}

func TestDotStopsAtTheShorterVector(t *testing.T) {
	a, b := sequence(40, 1), sequence(40, 5)

	assert.Equal(t, Dot(a[:19], b[:19]), Dot(a[:19], b))
	assert.Equal(t, Dot(a[:19], b[:19]), Dot(a, b[:19]))
	assert.Equal(t, float32(0), Dot(nil, b))
}

func TestAxpy(t *testing.T) {
	for _, n := range lengths {
		x, y := sequence(n, 1), sequence(n+3, 5)
		want := append([]float32(nil), y...)
		for i := range x {
			want[i] += 3 * x[i]
		}

		Axpy(y, x, 3)

		// the three elements past the end of x are as they were
		assert.Equal(t, want, y, "%d elements", n)
		assert.Equal(t, sequence(n, 1), x, "%d elements", n)
	}
}

func TestIndexByte(t *testing.T) {
	for _, n := range lengths {
		haystack := bytes.Repeat([]byte{'.'}, n)
		assert.Equal(t, -1, IndexByte(haystack, 'x'), "%d bytes", n)
		assert.Equal(t, -1, IndexByteString(string(haystack), 'x'), "%d bytes", n)

		for at := range haystack {
			haystack[at] = 'x'
			if at+1 < n {
				// the first one counts
				haystack[n-1] = 'x'
			}
			require.Equal(t, at, IndexByte(haystack, 'x'), "%d bytes", n)
			require.Equal(t, at, IndexByteString(string(haystack), 'x'), "%d bytes", n)
			haystack[at], haystack[n-1] = '.', '.'
		}
	}
}

func TestAt(t *testing.T) {
	xs := []uint32{10, 20, 30}

	for i, want := range xs {
		assert.Equal(t, want, At(xs, uint64(i)))
	}
}

// An index out of range must not read past the slice: the bounds check of
// Blood is part of the generated code, and stops the program.
func TestAtOutOfRangeTraps(t *testing.T) {
	child := exec.Command(os.Args[0])
	child.Env = append(os.Environ(), trapEnv+"=1")
	output, err := child.CombinedOutput()

	require.Error(t, err, "%s", output)
	assert.NotContains(t, string(output), "read")
	signal := map[string]string{"amd64": "SIGILL", "arm64": "SIGTRAP"}[runtime.GOARCH]
	assert.True(t, strings.Contains(string(output), signal), "%s", output)
}
