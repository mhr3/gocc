package blood

import (
	"context"
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mhr3/gocc/internal/config"
)

// Compiler is the Blood compiler of this machine.
type Compiler struct {
	blood   string
	version string
}

// NewCompiler finds the Blood compiler.
func NewCompiler() (*Compiler, error) {
	blood, err := config.FindBlood()
	if err != nil {
		return nil, err
	}
	output, err := exec.Command(blood, "--version").Output()
	if err != nil {
		return nil, fmt.Errorf("gocc: %s --version: %w", blood, err)
	}
	version, _, _ := strings.Cut(string(output), "\n")
	return &Compiler{blood: blood, version: strings.TrimSpace(version)}, nil
}

func (c *Compiler) Version() string {
	return c.version
}

// CheckObject refuses the object file clang made of the IR of Lower when the
// kernels need something they do not define. That is the Blood runtime: a
// kernel that allocates calls it, and the generated code has none.
func CheckObject(path string) error {
	file, err := elf.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	symbols, err := file.Symbols()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	var missing []string
	for _, symbol := range symbols {
		if symbol.Section == elf.SHN_UNDEF && symbol.Name != "" {
			missing = append(missing, symbol.Name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("gocc: the kernels need the Blood runtime, which the generated code does not have: "+
		"they refer to %s. A kernel computes on its arguments; it cannot allocate (Vec, str, Box) or use services",
		strings.Join(missing, ", "))
}

// program returns the source of a Blood program that calls every kernel.
//
// Blood compiles what a program reaches, and only writes IR for a program:
// a function nothing calls is in none. What the program passes is of no
// consequence, it is removed from the IR again (see rewrite).
func (u *Unit) program() string {
	var program strings.Builder
	fmt.Fprintf(&program, "namespace %s.%s\n\npub fn main() {\n", u.namespace, driverNamespace)
	for i := range u.kernels {
		k := &u.kernels[i]
		var args []string
		for j := range k.params {
			p := &k.params[j]
			switch buffer := fmt.Sprintf("a%d_%d", i, j); {
			case p.slice:
				fmt.Fprintf(&program, "    let %s: Vec<%s> = []\n", buffer, p.elem)
				if p.mut {
					buffer = "mut " + buffer
				}
				args = append(args, buffer)
			default:
				args = append(args, scalars[p.elem].zero)
			}
		}
		call := fmt.Sprintf("%s.%s(%s)", u.namespace, k.name, strings.Join(args, ", "))
		if k.ret != "" {
			call = "let _ = " + call
		}
		program.WriteString("    " + call + "\n")
	}
	program.WriteString("}\n")
	return program.String()
}

// Lower compiles the kernels of a unit to LLVM IR, written to output, in
// which each is a C function named like it: the one its asm.Function
// describes. The module is for clang to compile with the options the
// attributes were made from (see cc.Compiler.FunctionAttributes).
//
// target is what Blood compiles for, a target triple; the host when empty.
// The Blood compiler is killed when ctx ends.
func (c *Compiler) Lower(ctx context.Context, unit *Unit, target, attributes, output string) error {
	// The kernels are built as a package of their own, with a store of its
	// own: Blood keeps one per directory it builds in, and would never let
	// go of those of directories that are gone.
	scratch, err := os.MkdirTemp("", "gocc-blood-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)

	source, err := os.ReadFile(unit.source)
	if err != nil {
		return err
	}
	pkg, ir := filepath.Join(scratch, "pkg"), filepath.Join(scratch, "ir")
	sourceName, programName := filepath.Base(unit.source), "gocc_program.blood"
	if sourceName == programName {
		programName = "gocc_program_.blood"
	}
	files := map[string]string{
		"package.blood": fmt.Sprintf("Package { name: %q }\n", packageName),
		sourceName:      string(source),
		programName:     unit.program(),
	}
	if err := os.Mkdir(pkg, 0o755); err != nil {
		return err
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(pkg, name), []byte(body), 0o644); err != nil {
			return err
		}
	}

	args := []string{"build", unit.namespace + "." + driverNamespace + ".main",
		"--emit", "ir", "--db", filepath.Join(scratch, "db"), "-o", ir}
	if target != "" {
		args = append(args, "--target", target)
	}
	fmt.Printf("Running %q\n", c.blood+" "+strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, c.blood, args...)
	cmd.Dir = pkg
	switch diagnostics, err := cmd.CombinedOutput(); {
	case err == nil:
	case ctx.Err() != nil:
		return ctx.Err()
	case len(diagnostics) > 0:
		// Blood names the files by their path in the package.
		return errors.New(strings.TrimRight(string(diagnostics), "\n"))
	default:
		return err
	}

	// Blood writes several modules, most of them its standard library and
	// its runtime. The kernels are in one, their namespace being one.
	modules, err := filepath.Glob(filepath.Join(ir, "*.ll"))
	if err != nil {
		return err
	}
	definition := "@blood$" + packageName + "_" + unit.namespace + "." + unit.kernels[0].name + "$"
	for _, path := range modules {
		module, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(module), definition) {
			continue
		}
		rewritten, err := rewrite(string(module), unit.namespace, unit.kernels, attributes)
		if err != nil {
			return err
		}
		return os.WriteFile(output, []byte(rewritten), 0o644)
	}
	return fmt.Errorf("gocc: %s wrote no LLVM IR for %s; this gocc knows the IR of Blood 0.0.25", c.version, unit.kernels[0].name)
}
