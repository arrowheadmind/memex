// go-lint-baseline: golangci-lint's function rules (funlen, gocyclo, nestif) against a file of the
// functions that were over a limit when the rules came, one row each: package, function, linter,
// number and unit. No file name and no line, so a move inside a package changes no row.
//
// Run from the module's root through scripts/go-lint.sh; a tool of the gate, not shipped. The
// standard library only and nothing of this module, so that another repository can take the file.
//
//	(none)    each finding at its row's number: exit 0; above it, with no row or below it: exit 1
//	--lower   lowers the rows that are too high and removes those no longer needed; never raises
//	          or adds one, and exits 1 while a function is above its row or has none
//	--print   today's rows on stdout; changes no file
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	config   = ".golangci.yml"
	baseline = ".golangci-baseline.tsv"
	lower    = "run scripts/go-lint.sh --lower"
)

// key is a row's identity: package, function and linter, with tabs between.
type key string

func (k key) function() string { return strings.Split(string(k), "\t")[1] }
func (k key) linter() string   { return strings.Split(string(k), "\t")[2] }

// size is a row's number and its unit: statements or lines for funlen, else complexity.
type size struct {
	n    int
	unit string
}

func (s size) String() string { return fmt.Sprintf("%d %s", s.n, s.unit) }

// above: funlen gives the lines only of a function within the statements' limit, so from lines to
// statements is growth whatever the numbers are, and from statements to lines is a shrink.
func (s size) above(row size) bool {
	if s.unit != row.unit {
		return s.unit == "statements"
	}
	return s.n > row.n
}

// found is one function over one limit today, with golangci-lint's own lines about it.
type found struct {
	size
	lines []string
}

type issue struct {
	FromLinter, Text string
	Pos              struct {
		Filename     string
		Line, Column int
	}
}

func (i issue) String() string {
	return fmt.Sprintf("%s:%d:%d: %s (%s)", i.Pos.Filename, i.Pos.Line, i.Pos.Column, i.Text, i.FromLinter)
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "go-lint:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	mode := strings.Join(args, " ")
	if mode != "" && mode != "--lower" && mode != "--print" {
		return errors.New("usage: scripts/go-lint.sh [--lower | --print]")
	}
	var rows map[key]size
	if mode != "--print" {
		var err error
		if rows, err = readRows(); err != nil {
			return err
		}
	}
	issues, err := lint()
	if err != nil {
		return err
	}
	today, err := measure(issues)
	if err != nil {
		return err
	}
	if mode == "--print" {
		now := map[key]size{}
		for k, f := range today {
			now[k] = f.size
		}
		_, err := stdout.Write(format(now))
		return err
	}
	refused := grown(stdout, today, rows)
	if mode == "--lower" {
		if err := os.WriteFile(baseline, format(lowered(today, rows)), 0o644); err != nil {
			return err
		}
	} else {
		refused += shrunk(stdout, today, rows)
	}
	if refused > 0 {
		return fmt.Errorf("%d of the functions' numbers are not those of %s", refused, baseline)
	}
	return nil
}

// lint runs golangci-lint and reads its report. Its exit is 0 with no finding and 1 with some;
// anything else is no answer.
func lint() ([]issue, error) {
	cmd := exec.Command("golangci-lint", "run", "--config", config, "--output.json.path", "stdout", "--show-stats=false")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if exit := (*exec.ExitError)(nil); err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return nil, fmt.Errorf("golangci-lint: %w", err)
	}
	var report struct {
		Issues []issue
		Report *struct{ Error string }
	}
	if jsonErr := json.Unmarshal(out, &report); jsonErr != nil || report.Report == nil {
		return nil, fmt.Errorf("golangci-lint's output is not its JSON report: %.200q", out)
	}
	if report.Report.Error != "" {
		return nil, fmt.Errorf("golangci-lint: %s", report.Report.Error)
	}
	if (err != nil) != (len(report.Issues) > 0) {
		return nil, fmt.Errorf("golangci-lint: %s with %d findings", cmd.ProcessState, len(report.Issues))
	}
	return report.Issues, nil
}

// texts finds each linter's number in its message.
var texts = map[string]*regexp.Regexp{
	"funlen":  regexp.MustCompile(`(?:too many (statements)|is too long) \((\d+) > \d+\)$`),
	"gocyclo": regexp.MustCompile(`^cyclomatic (complexity) (\d+) of func`),
	"nestif":  regexp.MustCompile(`\((complexity): (\d+)\)$`),
}

// measure puts each finding under its function. nestif has one for each nested block: their sum.
func measure(issues []issue) (map[key]found, error) {
	files := map[string]*source{}
	today := map[key]found{}
	for _, i := range issues {
		re := texts[i.FromLinter]
		if re == nil {
			return nil, fmt.Errorf("a finding that is not of the function rules: %s", i)
		}
		m := re.FindStringSubmatch(i.Text)
		if m == nil {
			return nil, fmt.Errorf("a finding with no number: %s", i)
		}
		n, err := strconv.Atoi(m[2])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", i, err)
		}
		pkg, function, err := locate(files, i)
		if err != nil {
			return nil, err
		}
		k := key(pkg + "\t" + function + "\t" + i.FromLinter)
		f, again := today[k]
		if again && i.FromLinter != "nestif" {
			return nil, fmt.Errorf("two functions %s of one package are over a limit, and a row holds one:\n%s\n%s", function, f.lines[0], i)
		}
		f.n += n
		if f.unit = m[1]; f.unit == "" {
			f.unit = "lines"
		}
		f.lines = append(f.lines, i.String())
		today[k] = f
	}
	return today, nil
}

type source struct {
	fset *token.FileSet
	file *ast.File
}

// locate gives a finding's package and function: the declaration its line is in. The package is
// the directory, with _test for an external test package; a method has its receiver's type.
func locate(files map[string]*source, i issue) (pkg, function string, err error) {
	s := files[i.Pos.Filename]
	if s == nil {
		s = &source{fset: token.NewFileSet()}
		if s.file, err = parser.ParseFile(s.fset, i.Pos.Filename, nil, parser.SkipObjectResolution); err != nil {
			return "", "", err
		}
		files[i.Pos.Filename] = s
	}
	pkg = path.Dir(i.Pos.Filename)
	if strings.HasSuffix(i.Pos.Filename, "_test.go") && strings.HasSuffix(s.file.Name.Name, "_test") {
		pkg += "_test"
	}
	for _, d := range s.file.Decls {
		if i.Pos.Line < s.fset.Position(d.Pos()).Line || i.Pos.Line > s.fset.Position(d.End()).Line {
			continue
		}
		switch d := d.(type) {
		case *ast.FuncDecl:
			return pkg, receiver(d) + d.Name.Name, nil
		case *ast.GenDecl: // var name = func() { … }
			for _, spec := range d.Specs {
				v, ok := spec.(*ast.ValueSpec)
				if ok && i.Pos.Line >= s.fset.Position(v.Pos()).Line && i.Pos.Line <= s.fset.Position(v.End()).Line {
					return pkg, v.Names[0].Name, nil
				}
			}
		}
	}
	return "", "", fmt.Errorf("a finding outside every function: %s", i)
}

// receiver is the type of a method with a dot after it, without its star and type parameters.
func receiver(d *ast.FuncDecl) string {
	if d.Recv == nil {
		return ""
	}
	t := d.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.ParenExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name + "."
		default:
			return ""
		}
	}
}

// readRows reads the baseline: sorted, each key once.
func readRows() (map[key]size, error) {
	data, err := os.ReadFile(baseline)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("there is no %s: scripts/go-lint.sh --print writes today's rows to stdout", baseline)
	} else if err != nil {
		return nil, err
	}
	rows := map[key]size{}
	last, line := key(""), 0
	for s := bufio.NewScanner(bytes.NewReader(data)); s.Scan(); {
		line++
		f := strings.Split(s.Text(), "\t")
		if len(f) != 5 || texts[f[2]] == nil {
			return nil, fmt.Errorf("%s line %d: not a row of package, function, linter, number and unit: %q", baseline, line, s.Text())
		}
		n, err := strconv.Atoi(f[3])
		units := map[string][]string{"funlen": {"statements", "lines"}}[f[2]]
		if units == nil {
			units = []string{"complexity"}
		}
		if err != nil || n < 1 || !slices.Contains(units, f[4]) {
			return nil, fmt.Errorf("%s line %d: not a row with a number and its linter's unit: %q", baseline, line, s.Text())
		}
		k := key(strings.Join(f[:3], "\t"))
		if k <= last {
			return nil, fmt.Errorf("%s line %d: out of order or twice: %q", baseline, line, s.Text())
		}
		rows[k], last = size{n, f[4]}, k
	}
	return rows, nil
}

func format(rows map[key]size) []byte {
	var b bytes.Buffer
	for _, k := range sorted(rows) {
		fmt.Fprintf(&b, "%s\t%d\t%s\n", k, rows[k].n, rows[k].unit)
	}
	return b.Bytes()
}

func sorted[V any](m map[key]V) []key {
	keys := make([]key, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// grown prints each function above its row or without one, and how many there are.
func grown(w io.Writer, today map[key]found, rows map[key]size) int {
	count := 0
	for _, k := range sorted(today) {
		f := today[k]
		row, old := rows[k]
		if old && !f.above(row) {
			continue
		}
		count++
		for _, l := range f.lines {
			fmt.Fprintln(w, l)
		}
		if old {
			fmt.Fprintf(w, "  %s: %s %s, its row says %s\n", k.function(), k.linter(), f, row)
		} else {
			fmt.Fprintf(w, "  %s: %s %s, and it has no row: a new function keeps to the limit\n", k.function(), k.linter(), f)
		}
	}
	return count
}

// shrunk prints each row that is higher than its function's number today, and how many there are.
func shrunk(w io.Writer, today map[key]found, rows map[key]size) int {
	count := 0
	for _, k := range sorted(rows) {
		f, over := today[k]
		if over && (f.size == rows[k] || f.above(rows[k])) {
			continue
		}
		count++
		is := "within the limit"
		if over {
			is = f.String()
		}
		pkg, _, _ := strings.Cut(string(k), "\t")
		fmt.Fprintf(w, "%s: %s: %s %s, its row says %s: %s\n", pkg, k.function(), k.linter(), is, rows[k], lower)
	}
	return count
}

// lowered is the rows with each at its function's number where that is lower, and without those
// that have no function over the limit.
func lowered(today map[key]found, rows map[key]size) map[key]size {
	next := map[key]size{}
	for k, row := range rows {
		f, over := today[k]
		switch {
		case over && f.above(row):
			next[k] = row
		case over:
			next[k] = f.size
		}
	}
	return next
}
