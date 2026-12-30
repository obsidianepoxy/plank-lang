package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, src string) (string, error) {
	t.Helper()
	out, _, err := runSource(src)
	return out, err
}

// Every example in examples/ must print exactly what its .out file says.
func TestExamples(t *testing.T) {
	files, err := filepath.Glob("examples/*.plk")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no examples found")
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".plk")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			wantBytes, err := os.ReadFile(strings.TrimSuffix(f, ".plk") + ".out")
			if err != nil {
				t.Fatal(err)
			}
			got, err := run(t, string(src))
			if err != nil {
				t.Fatalf("run failed: %v", err)
			}
			if got != string(wantBytes) {
				t.Fatalf("output differs\ngot:\n%s\nwant:\n%s", got, string(wantBytes))
			}
		})
	}
}

// The brainfuck example is the proof that plank is Turing complete.
func TestTuringComplete(t *testing.T) {
	src, err := os.ReadFile("examples/brainfuck.plk")
	if err != nil {
		t.Fatal(err)
	}
	got, err := run(t, string(src))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Hello World!") {
		t.Fatalf("the brainfuck interpreter printed %q", got)
	}
}

func TestSmallPrograms(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"arithmetic", `say 2 plus 3 times 4`, "14\n"},
		{"precedence", `say (2 plus 3) times 4`, "20\n"},
		{"strings", `say join "a" with "b"`, "ab\n"},
		{"comparison", "say 3 is under 4\nsay 4 is under 3", "true\nfalse\n"},
		{"is not", "say 1 is not 2", "true\n"},
		{"booleans", "say true and false\nsay true or false", "false\ntrue\n"},
		{"short circuit", "make x be 0\nif x is not 0 and (1 over x) is 1\n  say 1\ndone\nsay 2", "2\n"},
		{"list", "make xs be list of 1, 2, 3\nsay size of xs\nsay xs at 1", "3\n2\n"},
		{"push", "make xs be list of 1\npush 5 to xs\nsay xs", "[1, 5]\n"},
		{"set at", "make xs be list of 1, 2\nset xs at 1 to 9\nsay xs", "[1, 9]\n"},
		{"bail", "make i be 0\nwhile true\n  set i to i plus 1\n  if i is 3\n    bail\n  done\ndone\nsay i", "3\n"},
		{"recursion", "to fact with n\n  if n is under 2\n    give 1\n  done\n  give n times fact of (n minus 1)\ndone\nsay fact of 6", "720\n"},
		{"show", `show "a"` + "\n" + `show "b"` + "\n" + `say ""`, "ab\n"},
		{"number printing", "say 1.5\nsay 4 over 2\nsay 7 mod 3", "1.5\n2\n1\n"},
		{"negatives", "say -3 plus 1", "-2\n"},
		{"host now", `say (host "now") is over 0`, "true\n"},
		{"comments", "psst this is a comment\nsay 1 psst and so is this", "1\n"},
		{"no-argument function", "to five\n  give 5\ndone\nsay five", "5\n"},
		{"expression statement", "to five\n  give 5\ndone\nfive\nsay \"done\"", "done\n"},
		{"if otherwise", "if false\n  say 1\notherwise\n  say 2\ndone", "2\n"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := run(t, c.src)
			if err != nil {
				t.Fatalf("run failed: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"unclosed string", `say "hello`, "not closed"},
		{"unknown name", "say x", "never heard of x"},
		{"set unknown", "set x to 1", "was never made"},
		{"give outside function", "give 1", "only works inside"},
		{"bail outside loop", "bail", "only works inside a while"},
		{"no such function", "say nope of 1", "no function named nope"},
		{"wrong arg count", "to f with a, b\n  give a\ndone\nsay f of 1", "wants 2 value(s)"},
		{"divide by zero", "say 1 over 0", "divide by zero"},
		{"index out of range", "make xs be list of 1\nsay xs at 5", "outside the list"},
		{"block without done", "if true\n  say 1\n", "no done"},
		{"stray word", "say 1 2", "left over"},
		{"bad character", "say @", "do not know the character"},
		{"unknown host", `say host "nope"`, "no host function"},
		{"stack dry", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := run(t, c.src)
			if c.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an error containing %q, got none", c.want)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), c.want)
			}
		})
	}
}

func TestStepLimit(t *testing.T) {
	_, err := run(t, "while true\n  make x be 1\ndone")
	if err == nil || !strings.Contains(err.Error(), "steps") {
		t.Fatalf("a loop that never ends should stop with a step limit, got %v", err)
	}
}

func TestDisassemble(t *testing.T) {
	prog, err := Parse("make x be 5\nsay x plus 1")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Compile(prog)
	if err != nil {
		t.Fatal(err)
	}
	d := c.Disassemble()
	for _, want := range []string{"PUSH", "STORE_G", "LOAD_G", "ADD", "PRINT", "HALT"} {
		if !strings.Contains(d, want) {
			t.Fatalf("disassembly is missing %s:\n%s", want, d)
		}
	}
}

func TestGlobalsStartEmpty(t *testing.T) {
	got, err := run(t, "make x be 1\nmake y be 2\nsay x plus y")
	if err != nil {
		t.Fatal(err)
	}
	if got != "3\n" {
		t.Fatalf("got %q", got)
	}
}

// The browser calls a function once per frame, so the program keeps its state between calls.
func TestCallKeepsState(t *testing.T) {
	src := "make n be 0\nto bump with x\n  set n to n plus x\n  give n\ndone\n"
	prog, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Compile(prog)
	if err != nil {
		t.Fatal(err)
	}
	vm := NewVM(c, hostFuncs(), &strings.Builder{})
	if err := vm.RunMain(); err != nil {
		t.Fatal(err)
	}
	if !c.HasFunc("bump") || c.HasFunc("nope") {
		t.Fatal("HasFunc is wrong")
	}
	for i, want := range []string{"1", "3", "6"} {
		v, err := vm.Call("bump", []Value{Num(float64(i + 1))})
		if err != nil {
			t.Fatal(err)
		}
		if v.String() != want {
			t.Fatalf("call %d gave %s, want %s", i, v.String(), want)
		}
	}
	if _, err := vm.Call("bump", nil); err == nil {
		t.Fatal("the wrong number of arguments should fail")
	}
	if _, err := vm.Call("nope", nil); err == nil {
		t.Fatal("an unknown function should fail")
	}
}

// because / why: a condition can carry its reason, and the program can ask why.
func TestBecauseAndWhy(t *testing.T) {
	src := "make n be 5\n" +
		"if n is over 10 because \"big numbers get their own line\"\n" +
		"  say \"big\"\n" +
		"otherwise\n" +
		"  say \"small\"\n" +
		"done\n" +
		"why\n"
	got, err := run(t, src)
	if err != nil {
		t.Fatal(err)
	}
	want := "small\nline 2: big numbers get their own line — false\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	// a while loop records the reason it stopped on
	got, err = run(t, "make i be 0\nwhile i is under 2 because \"count to two\"\n  set i to i plus 1\ndone\nwhy\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != "line 2: count to two — false\n" {
		t.Fatalf("while reason: %q", got)
	}

	// with no reason yet, why says so instead of failing
	got, err = run(t, "why\n")
	if err != nil || got != "nothing to explain yet\n" {
		t.Fatalf("why with no notes: %q %v", got, err)
	}

	if _, err := run(t, "if true because 5\n  say 1\ndone\n"); err == nil {
		t.Fatal("because without quotes should fail")
	}
}

// remember / rewind: save every name, then put them all back.
func TestRememberRewind(t *testing.T) {
	src := "make x be 1\nmake y be 2\nremember\nset x to 99\nset y to 98\nsay x\nrewind\nsay x\nsay y\n"
	got, err := run(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if got != "99\n1\n2\n" {
		t.Fatalf("got %q", got)
	}

	// two marks come back in order
	got, err = run(t, "make x be 0\nremember\nset x to 1\nremember\nset x to 2\nrewind\nsay x\nrewind\nsay x\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != "1\n0\n" {
		t.Fatalf("two marks: %q", got)
	}

	if _, err := run(t, "rewind\n"); err == nil {
		t.Fatal("rewind with nothing to rewind to should fail")
	}
}

func TestMaths(t *testing.T) {
	cases := []struct{ src, want string }{
		{`say host "sin" with 0`, "0\n"},
		{`say host "cos" with 0`, "1\n"},
		{`say host "sqrt" with 16`, "4\n"},
		{`say host "pow" with 2, 10`, "1024\n"},
		{`say host "floor" with 3.7`, "3\n"},
		{`say host "ceil" with 3.2`, "4\n"},
		{`say host "round" with 3.5`, "4\n"},
		{`say host "abs" with -3`, "3\n"},
		{`say host "min" with 2, 9`, "2\n"},
		{`say host "max" with 2, 9`, "9\n"},
		{`say host "hypot" with 3, 4`, "5\n"},
		{`say host "log10" with 1000`, "3\n"},
		{`say host "atan2" with 1, 1`, "0.7853981633974483\n"},
		{`say host "pi" is over 3`, "true\n"},
		{`say host "e" is over 2`, "true\n"},
		{`say (host "sin" with (host "pi") over 2) is over 0.99`, "true\n"},
	}
	for _, c := range cases {
		got, err := run(t, c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if got != c.want {
			t.Fatalf("%s gave %q, want %q", c.src, got, c.want)
		}
	}
	if _, err := run(t, `say host "sin"`); err == nil {
		t.Fatal("sin with no number should fail")
	}
}
