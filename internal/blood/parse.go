// Package blood compiles kernels written in Blood (https://blood-lang.org)
// to LLVM IR that clang turns into assembly the way it does for C.
//
// Blood is pre-alpha and promises no compatibility. What this package relies
// on is not documented by Blood: the layout of the IR its compiler writes,
// the names it gives functions there and the way it passes slices. All of it
// is checked against the IR of every build, so a Blood that does things
// differently is refused rather than miscompiled. Written for Blood 0.0.25.
package blood

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/mhr3/gocc/internal/asm"
	"github.com/mhr3/gocc/internal/cc"
)

// IsSource reports whether a file is Blood source.
func IsSource(path string) bool {
	return filepath.Ext(path) == ".blood"
}

// scalar is a Blood type a kernel can take and return by value.
type scalar struct {
	goType string // the Go type it has to be declared as
	cType  string // its name for asm.Param
	irType string // the LLVM type Blood lowers it to
	zero   string // a Blood literal of the type
}

var scalars = map[string]scalar{
	"bool": {"bool", "bool", "i1", "false"},
	"u8":   {"uint8", "uint8_t", "i8", "0"},
	"i8":   {"int8", "int8_t", "i8", "0"},
	"u16":  {"uint16", "uint16_t", "i16", "0"},
	"i16":  {"int16", "int16_t", "i16", "0"},
	"u32":  {"uint32", "uint32_t", "i32", "0"},
	"i32":  {"int32", "int32_t", "i32", "0"},
	"u64":  {"uint64", "uint64_t", "i64", "0"},
	"i64":  {"int64", "int64_t", "i64", "0"},
	"f32":  {"float32", "float", "float", "0.0"},
	"f64":  {"float64", "double", "double", "0.0"},
}

// sizedGoType returns a Go type under the name scalars knows it by. Both
// architectures gocc generates for are 64-bit.
func sizedGoType(goType string) string {
	switch goType {
	case "byte":
		return "uint8"
	case "int":
		return "int64"
	case "uint":
		return "uint64"
	}
	return goType
}

// param is a parameter of a kernel: a scalar, or a slice of scalars.
type param struct {
	name string
	elem string // the scalar, or the element of the slice
	// slice: declared `name: [elem]`. Blood passes a pointer and a length.
	slice bool
	// mut: declared `mut name: [elem]`, a slice the kernel writes to. Blood
	// passes the address of a pointer and a length.
	mut bool
}

func (p *param) String() string {
	switch {
	case p.mut:
		return "mut [" + p.elem + "]"
	case p.slice:
		return "[" + p.elem + "]"
	}
	return p.elem
}

// kernel is a Blood function with a gocc directive.
type kernel struct {
	name   string
	params []param
	ret    string // the scalar it returns, empty when it returns nothing
}

// Unit is a Blood source file and the kernels it declares.
type Unit struct {
	// Functions are the kernels as the rest of gocc sees them: C functions
	// named like the Blood ones, taking a slice as a pointer and a length.
	// Lower writes IR that defines exactly these.
	Functions []asm.Function

	source    string
	namespace string
	kernels   []kernel // by the index of their function
}

var (
	namespaceLine = regexp.MustCompile(`^namespace\s+([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)\s*$`)
	// A function, after the attributes written on its line.
	functionHead = regexp.MustCompile(`^(?:@[\w.]+(?:\([^)]*\))?\s+)*((?:pub|priv)\s+)?fn\s+([A-Za-z_]\w*)\s*([<(])`)
	paramDecl    = regexp.MustCompile(`^(?:(mut|move)\s+)?([A-Za-z_]\w*)\s*:\s*(.+)$`)
	sliceType    = regexp.MustCompile(`^\[\s*(\w+)\s*\]$`)
)

const (
	directive        = "gocc:"
	variantDirective = "gocc-variant:"
	omitCapDirective = "gocc-omit-cap:"
)

// Parse reads a Blood source file and returns the functions annotated with a
// gocc directive, in the comment right above them:
//
//	// gocc: Dot(a []float32, b []float32) float32
//	pub fn dot(a: [f32], b: [f32]) -> f32 {
//
// The Go signature has the parameters of the Blood one. A slice of Go is a
// slice of the same elements in Blood, `mut` if the function writes to it;
// a string is a `[u8]`. gocc-variant directives work as they do for C.
func Parse(path string) (*Unit, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("gocc: unable to process file: %w", err)
	}
	unit := &Unit{source: path}

	lines := strings.Split(string(source), "\n")
	var comment []string
	annotated := func() bool {
		return slices.ContainsFunc(comment, func(line string) bool {
			return strings.Contains(line, directive) || strings.Contains(line, variantDirective) ||
				strings.Contains(line, omitCapDirective)
		})
	}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		switch head := functionHead.FindStringSubmatch(line); {
		case strings.HasPrefix(line, "//"):
			comment = append(comment, line)
			continue
		case head != nil && annotated():
			signature, last, err := signatureText(lines, i)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
			}
			if err := unit.add(strings.Join(comment, "\n"), signature, i+1); err != nil {
				return nil, err
			}
			i = last
		case head != nil:
		case strings.HasPrefix(line, "@"):
			// an attribute of the function that follows, on a line of its own
			continue
		case annotated():
			return nil, fmt.Errorf("%s:%d: the gocc directive above is not followed by a function", path, i+1)
		case unit.namespace == "":
			if match := namespaceLine.FindStringSubmatch(line); match != nil {
				unit.namespace = match[1]
			}
		}
		comment = nil
	}

	switch {
	case len(unit.Functions) == 0:
		return nil, fmt.Errorf("gocc: %s no function annotations found", path)
	case unit.namespace == "":
		return nil, fmt.Errorf("gocc: %s declares no namespace", path)
	}
	return unit, nil
}

// signatureText returns a function declaration that starts on a line, up to
// the brace that opens its body, and the line it ends on.
func signatureText(lines []string, start int) (string, int, error) {
	var signature strings.Builder
	depth := 0
	for i := start; i < len(lines); i++ {
		line, _, _ := strings.Cut(lines[i], "//")
		for _, char := range line {
			switch char {
			case '(', '[':
				depth++
			case ')', ']':
				depth--
			case '{', '=':
				// Neither is part of the signature of a kernel: a default
				// value and a clause in braces are refused by their text.
				if depth == 0 {
					return signature.String(), i, nil
				}
			}
			signature.WriteRune(char)
		}
		signature.WriteByte(' ')
	}
	return "", 0, errors.New("the function has no body")
}

// add declares the kernel that a function with a gocc directive is.
func (u *Unit) add(comment, signature string, line int) error {
	head := functionHead.FindStringSubmatch(strings.TrimSpace(signature))
	name := head[2]
	fail := func(format string, args ...any) error {
		return fmt.Errorf("%s:%d: %s: %s", u.source, line, name, fmt.Sprintf(format, args...))
	}
	switch {
	case strings.TrimSpace(head[1]) != "pub":
		return fail("a function with a gocc directive has to be pub")
	case head[3] == "<":
		return fail("a generic function cannot be compiled on its own")
	case strings.Contains(comment, omitCapDirective):
		return fail("gocc-omit-cap is for C: a Blood slice never has a capacity")
	}

	// head ends with the parenthesis that opens the parameters
	rest := signature[strings.Index(signature, head[0])+len(head[0]):]
	closing := closingParen(rest)
	if closing < 0 {
		return fail("unbalanced parentheses")
	}
	k := kernel{name: name}
	for _, text := range splitList(rest[:closing]) {
		decl := paramDecl.FindStringSubmatch(text)
		if decl == nil {
			return fail("unsupported parameter %q", text)
		}
		p := param{name: decl[2], elem: decl[3]}
		if elem := sliceType.FindStringSubmatch(decl[3]); elem != nil {
			p.slice, p.elem = true, elem[1]
		}
		if _, known := scalars[p.elem]; !known {
			return fail("param %q: unsupported type %s: a kernel takes integers, floats, bools and slices of them", p.name, decl[3])
		}
		switch decl[1] {
		case "move":
			return fail("param %q: a kernel cannot take ownership of an argument", p.name)
		case "mut":
			if !p.slice {
				return fail("param %q: only a slice can be mut", p.name)
			}
			p.mut = true
		}
		k.params = append(k.params, p)
	}
	switch result := strings.Fields(rest[closing+1:]); {
	case len(result) == 0:
	case len(result) == 2 && result[0] == "->" && scalars[result[1]] != scalar{}:
		k.ret = result[1]
	default:
		return fail("unsupported result %q: a kernel returns an integer, a float, a bool or nothing, and has no needs, fails or requires clause",
			strings.Join(result, " "))
	}

	goFunc, variants, err := cc.Signatures(name, comment)
	if err != nil {
		return fmt.Errorf("%s:%d: %w", u.source, line, err)
	}
	function := asm.Function{
		Name:       name,
		SourcePath: u.source,
		Position:   line,
		GoFunc:     goFunc,
		Variants:   variants,
	}
	if err := bind(&function, &k); err != nil {
		return fmt.Errorf("%s:%d: %w", u.source, line, err)
	}
	u.Functions = append(u.Functions, function)
	u.kernels = append(u.kernels, k)
	return nil
}

// bind checks the Go signatures of a kernel against its Blood one, and
// declares its parameters and result the way a C function would have them.
func bind(function *asm.Function, k *kernel) error {
	type goField struct{ name, typ string }
	var goParams, goResults []goField
	function.GoFunc.ForEachParam(func(name, typ string) { goParams = append(goParams, goField{name, typ}) })
	function.GoFunc.ForEachResult(func(name, typ string) { goResults = append(goResults, goField{name, typ}) })

	if len(goParams) != len(k.params) {
		return fmt.Errorf("%s: %s has %d parameters, the Blood function %d", k.name, function.GoFunc.Name, len(goParams), len(k.params))
	}
	for i, goParam := range goParams {
		p := &k.params[i]
		mismatch := func() error {
			return fmt.Errorf("%s: param %q: expected %s for the Go type %s, got %s",
				k.name, p.name, bloodTypeOf(goParam.typ), goParam.typ, p)
		}
		if goParam.name == "" || goParam.name == "_" {
			return fmt.Errorf("%s: parameter %d of %s has to be named", k.name, i+1, function.GoFunc.Name)
		}
		elem := scalars[p.elem]

		length := asm.Param{Name: p.name + "_len", Type: "uint64_t", GoName: goParam.name + "_len"}
		switch goElem, isSlice := strings.CutPrefix(goParam.typ, "[]"); {
		case goParam.typ == "string":
			if !p.slice || p.mut || p.elem != "u8" {
				return mismatch()
			}
		case isSlice:
			if !p.slice || sizedGoType(goElem) != elem.goType {
				return mismatch()
			}
			// The capacity keeps its word in the frame and is not passed on.
			length.FrameGap = 8
		default:
			if p.slice || sizedGoType(goParam.typ) != elem.goType {
				return mismatch()
			}
			function.Params = append(function.Params, asm.Param{Name: p.name, Type: elem.cType, GoName: goParam.name})
			continue
		}
		function.Params = append(function.Params,
			asm.Param{Name: p.name, Type: elem.cType, IsPointer: true, GoName: goParam.name + "_base"}, length)
	}
	for _, variant := range function.Variants {
		for i, isString := range variant.Padded {
			if isString && k.params[i].mut {
				return fmt.Errorf("%s: variant %s: param %q is written to and cannot be a string", k.name, variant.Name, k.params[i].name)
			}
		}
	}

	switch {
	case len(goResults) > 1:
		return fmt.Errorf("%s: multiple return values are not supported", k.name)
	case len(goResults) == 0 && k.ret != "":
		return fmt.Errorf("%s: go function is missing a return type", function.GoFunc.Name)
	case len(goResults) == 0:
	case k.ret == "":
		return fmt.Errorf("%s: function returns nothing, expected %s", k.name, bloodTypeOf(goResults[0].typ))
	case sizedGoType(goResults[0].typ) != scalars[k.ret].goType:
		return fmt.Errorf("%s: expected the result %s for the Go type %s, got %s", k.name, bloodTypeOf(goResults[0].typ), goResults[0].typ, k.ret)
	default:
		function.Ret = &asm.Param{Type: scalars[k.ret].cType, Name: "ret"}
	}
	return nil
}

// bloodTypeOf names the Blood type a Go type stands for, for a message.
func bloodTypeOf(goType string) string {
	elem, isSlice := strings.CutPrefix(goType, "[]")
	if goType == "string" {
		return "[u8]"
	}
	for name, s := range scalars {
		if s.goType != sizedGoType(elem) {
			continue
		}
		if isSlice {
			return "[" + name + "] or mut [" + name + "]"
		}
		return name
	}
	return "a type gocc has no Blood counterpart for"
}

// closingParen returns the index of the parenthesis that closes one opened
// right before text, or -1.
func closingParen(text string) int {
	depth := 1
	for i, char := range text {
		switch char {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// splitList splits the items of a comma-separated list, which may themselves
// hold lists in brackets of any kind.
func splitList(list string) []string {
	var items []string
	depth, start := 0, 0
	flush := func(end int) {
		if item := strings.TrimSpace(list[start:end]); item != "" {
			items = append(items, item)
		}
		start = end + 1
	}
	for i, char := range list {
		switch char {
		case '(', '[', '{', '<':
			depth++
		case ')', ']', '}', '>':
			depth--
		case ',':
			if depth == 0 {
				flush(i)
			}
		}
	}
	flush(len(list))
	return items
}
