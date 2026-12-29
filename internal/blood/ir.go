package blood

import (
	"fmt"
	"regexp"
	"strings"
)

// The package the kernels are built in, and the namespace under theirs of
// the program that calls them (see Compiler.Lower).
const (
	packageName     = "gocc"
	driverNamespace = "goccdriver"
)

// lowered is a Blood function as its compiler declared it in LLVM IR.
type lowered struct {
	symbol string
	cc     string   // its calling convention, empty for that of C
	ret    string   // the type it returns
	params []string // its parameters, each with its type first
}

// symbolName matches the name Blood gives a function in IR, such as
// blood$gocc_my.kernels.dot$7d6ce125f0315d8974a783d66a3ed648, where it
// names the function or its comdat.
var symbolName = regexp.MustCompile(`[@$]blood\$[\w.$]+`)

// plainSymbol returns a name that every assembler takes for a symbol: those
// of Blood have dots and dollars in them.
func plainSymbol(symbol string) string {
	return strings.NewReplacer("$", "_", ".", "_").Replace(symbol)
}

// functionOf returns the name of the function a `define` or `declare` line
// is about, and the indexes of the parentheses around its parameters.
func functionOf(line string) (name string, opening, closing int, ok bool) {
	at := strings.Index(line, " @")
	if at < 0 {
		return "", 0, 0, false
	}
	offset := strings.IndexByte(line[at:], '(')
	if offset < 0 {
		return "", 0, 0, false
	}
	opening = at + offset
	end := closingParen(line[opening+1:])
	if end < 0 {
		return "", 0, 0, false
	}
	return line[at+2 : opening], opening, opening + 1 + end, true
}

// rewrite turns the IR that Blood wrote for the namespace of the kernels,
// meant to be linked into a Blood program, into IR that defines every
// kernel as a C function gocc can translate:
//
//   - The program written to make Blood compile the kernels is removed.
//   - Every kernel gets a function named like it with the signature its
//     asm.Function has, which calls it. Blood's own are for Blood: it passes
//     a mut slice by the address of its pointer and length, and leaves the
//     bits of a bool above the lowest undefined.
//   - A trap stops the program with an undefined instruction. In a Blood
//     program it calls the runtime, which is not there.
//   - Functions get the attributes of the options clang is run with (see
//     cc.Compiler.FunctionAttributes) instead of those Blood chose.
//   - Functions other than the kernels become internal, so the ones nothing
//     uses any longer are dropped, and symbols get names an assembler takes.
func rewrite(ir, namespace string, kernels []kernel, attributes string) (string, error) {
	prefix := "blood$" + packageName + "_" + namespace + "."
	byName := make(map[string]int, len(kernels))
	for i := range kernels {
		byName[kernels[i].name] = i
	}

	var (
		out      strings.Builder
		found    = make([]*lowered, len(kernels))
		group    string // the attributes of the functions
		inDriver bool
		noDriver = true
	)
	for line := range strings.SplitSeq(ir, "\n") {
		if inDriver {
			inDriver = line != "}"
			continue
		}
		switch {
		case strings.HasPrefix(line, "attributes #") && strings.Contains(line, `"target-`):
			number, _, _ := strings.Cut(strings.TrimPrefix(line, "attributes #"), " ")
			if group == "" {
				group = number
			}
			line = "attributes #" + number + " = { " + attributes + " }"

		case strings.HasPrefix(line, "declare ") && strings.Contains(line, " @__blood_trap_"):
			name, opening, closing, ok := functionOf(line)
			if !ok || !strings.Contains(line[:opening], " void ") {
				break
			}
			// Inlined at every trap, never called: no symbol, no frame.
			line = "define internal void @" + name + line[opening:closing+1] +
				" alwaysinline cold noreturn nounwind {\n  call void @llvm.trap()\n  unreachable\n}"

		case strings.HasPrefix(line, "define "):
			// Nothing links against this module.
			line = strings.Replace(line, "define hidden ", "define internal ", 1)
			symbol, opening, closing, ok := functionOf(line)
			if !ok {
				break
			}
			name, hash, mangled := strings.Cut(strings.TrimPrefix(symbol, prefix), "$")
			if !strings.HasPrefix(symbol, prefix) || !mangled || strings.Trim(hash, "0123456789abcdef") != "" {
				break
			}
			if name == driverNamespace+".main" {
				inDriver, noDriver = true, false
				continue
			}
			index, isKernel := byName[name]
			if !isKernel {
				break
			}

			function := &lowered{symbol: symbol, params: splitList(line[opening+1 : closing])}
			head := strings.Fields(line[:strings.Index(line, " @")])
			function.ret = head[len(head)-1]
			for _, word := range head {
				if strings.HasSuffix(word, "cc") {
					function.cc = word + " "
				}
			}
			found[index] = function

			// The function gocc translates is the one that calls it.
			tail := line[closing+1:]
			if !strings.Contains(tail, "noinline") {
				for _, keyword := range []string{" local_unnamed_addr", " unnamed_addr"} {
					if strings.HasPrefix(tail, keyword) {
						closing += len(keyword)
					}
				}
				line = line[:closing+1] + " alwaysinline" + line[closing+1:]
			}
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}

	unexpected := func(format string, args ...any) (string, error) {
		return "", fmt.Errorf("gocc: %s; this gocc knows the LLVM IR of Blood 0.0.25", fmt.Sprintf(format, args...))
	}
	switch {
	case noDriver:
		return unexpected("the IR lacks the program that calls the kernels")
	case group == "":
		return unexpected("the IR declares no function attributes")
	}

	module := symbolName.ReplaceAllStringFunc(out.String(), func(sigil string) string {
		return sigil[:1] + plainSymbol(sigil[1:])
	})
	out.Reset()
	out.WriteString(module)
	if !strings.Contains(module, "\ndeclare void @llvm.trap()") {
		out.WriteString("declare void @llvm.trap() cold noreturn nounwind\n")
	}
	for i := range kernels {
		k := &kernels[i]
		switch {
		case found[i] == nil:
			return unexpected("the IR does not define %s", k.name)
		case strings.Contains(module, " @"+k.name+"("):
			return "", fmt.Errorf("gocc: %s: the Blood runtime uses this name for a function of its own, give the kernel another", k.name)
		}
		entry, err := entryPoint(k, found[i], group)
		if err != nil {
			return unexpected("%s", err)
		}
		out.WriteString(entry)
	}
	return out.String(), nil
}

// entryPoint writes the C function of a kernel: one that takes every slice
// as a pointer and a length, and calls the Blood function. It refuses a
// Blood function that does not take its parameters the way this package
// knows Blood to pass them.
func entryPoint(k *kernel, function *lowered, group string) (string, error) {
	mismatch := func() (string, error) {
		return "", fmt.Errorf("%s is lowered to %s(%s), not to what its declaration stands for",
			k.name, function.ret, strings.Join(function.params, ", "))
	}
	// takes consumes the next parameter of the lowered function, which has
	// to be of the given type.
	next := 0
	takes := func(irType string) bool {
		if next == len(function.params) {
			return false
		}
		declared := function.params[next]
		next++
		return declared == irType || strings.HasPrefix(declared, irType+" ")
	}

	var params, setup, args []string
	for i := range k.params {
		p := &k.params[i]
		elem := scalars[p.elem]
		switch value := fmt.Sprintf("%%p%d", i); {
		case p.mut:
			// The address of a pointer and a length, 16 bytes.
			if !takes("ptr") || !strings.Contains(function.params[next-1], "dereferenceable(16)") {
				return mismatch()
			}
			header := fmt.Sprintf("%%h%d", i)
			setup = append(setup,
				header+" = alloca { ptr, i64 }, align 8",
				"store ptr "+value+", ptr "+header+", align 8",
				header+"_len = getelementptr inbounds { ptr, i64 }, ptr "+header+", i64 0, i32 1",
				"store i64 "+value+"_len, ptr "+header+"_len, align 8")
			params = append(params, "ptr "+value, "i64 "+value+"_len")
			args = append(args, "ptr "+header)
		case p.slice:
			if !takes("ptr") || !takes("i64") {
				return mismatch()
			}
			params = append(params, "ptr "+value, "i64 "+value+"_len")
			args = append(args, "ptr "+value, "i64 "+value+"_len")
		default:
			if !takes(elem.irType) {
				return mismatch()
			}
			params = append(params, elem.irType+" "+value)
			args = append(args, elem.irType+" "+value)
		}
	}

	// A function that returns nothing returns the one value of the unit
	// type, a byte.
	result, ret := "void", "i8"
	if k.ret != "" {
		ret = scalars[k.ret].irType
		result = ret
		if ret == "i1" {
			// Go reads the whole byte of a bool.
			result = "zeroext i1"
		}
	}
	if next != len(function.params) || function.ret != ret {
		return mismatch()
	}

	var body strings.Builder
	fmt.Fprintf(&body, "define %s @%s(%s) #%s {\n", result, k.name, strings.Join(params, ", "), group)
	for _, instruction := range setup {
		body.WriteString("  " + instruction + "\n")
	}
	fmt.Fprintf(&body, "  %%r = call %s%s @%s(%s)\n", function.cc, ret, plainSymbol(function.symbol), strings.Join(args, ", "))
	if k.ret == "" {
		body.WriteString("  ret void\n}\n")
	} else {
		fmt.Fprintf(&body, "  ret %s %%r\n}\n", ret)
	}
	return body.String(), nil
}
