// plank — a small language that reads like a sentence.
//
//	plank run file.plk    compile and run a program
//	plank dump file.plk   print the bytecode
//	plank repl            try things line by line
package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"
)

func usage() {
	fmt.Println("plank — a small language that reads like a sentence")
	fmt.Println()
	fmt.Println("  plank run <file.plk>    compile and run a program")
	fmt.Println("  plank dump <file.plk>   print the bytecode it compiles to")
	fmt.Println("  plank repl              type a line, run it")
	fmt.Println("  plank version")
}

// mathFuncs is the maths library. The browser and the command line share it.
func mathFuncs() map[string]HostFunc {
	one := func(name string, f func(float64) float64) HostFunc {
		return func(args []Value) (Value, error) {
			if len(args) != 1 || args[0].K != VNum {
				return None(), fmt.Errorf("%s wants one number", name)
			}
			return Num(f(args[0].Num)), nil
		}
	}
	two := func(name string, f func(float64, float64) float64) HostFunc {
		return func(args []Value) (Value, error) {
			if len(args) != 2 || args[0].K != VNum || args[1].K != VNum {
				return None(), fmt.Errorf("%s wants two numbers", name)
			}
			return Num(f(args[0].Num, args[1].Num)), nil
		}
	}
	consts := func(name string, v float64) HostFunc {
		return func(args []Value) (Value, error) { return Num(v), nil }
	}

	return map[string]HostFunc{
		"pi":    consts("pi", math.Pi),
		"e":     consts("e", math.E),
		"sin":   one("sin", math.Sin),
		"cos":   one("cos", math.Cos),
		"tan":   one("tan", math.Tan),
		"asin":  one("asin", math.Asin),
		"acos":  one("acos", math.Acos),
		"atan":  one("atan", math.Atan),
		"atan2": two("atan2", math.Atan2),
		"sqrt":  one("sqrt", math.Sqrt),
		"cbrt":  one("cbrt", math.Cbrt),
		"pow":   two("pow", math.Pow),
		"hypot": two("hypot", math.Hypot),
		"exp":   one("exp", math.Exp),
		"log":   one("log", math.Log),
		"log10": one("log10", math.Log10),
		"abs":   one("abs", math.Abs),
		"floor": one("floor", math.Floor),
		"ceil":  one("ceil", math.Ceil),
		"round": one("round", math.Round),
		"min":   two("min", math.Min),
		"max":   two("max", math.Max),
		"random": func(args []Value) (Value, error) {
			return Num(rand.Float64()), nil
		},
	}
}

func hostFuncs() map[string]HostFunc {
	h := mathFuncs()
	for k, v := range map[string]HostFunc{
		"now": func(args []Value) (Value, error) {
			return Num(float64(time.Now().Unix())), nil
		},
		"read": func(args []Value) (Value, error) {
			if len(args) != 1 || args[0].K != VStr {
				return None(), fmt.Errorf("read wants one file name")
			}
			b, err := os.ReadFile(args[0].Str)
			if err != nil {
				return None(), fmt.Errorf("read: %v", err)
			}
			return Str(string(b)), nil
		},
		"char": func(args []Value) (Value, error) {
			if len(args) != 1 || args[0].K != VNum {
				return None(), fmt.Errorf("char wants one number")
			}
			return Str(string(rune(int(args[0].Num)))), nil
		},
		"write": func(args []Value) (Value, error) {
			if len(args) != 2 || args[0].K != VStr {
				return None(), fmt.Errorf("write wants a file name and the text")
			}
			if err := os.WriteFile(args[0].Str, []byte(args[1].String()), 0644); err != nil {
				return None(), fmt.Errorf("write: %v", err)
			}
			return None(), nil
		},
	} {
		h[k] = v
	}
	return h
}

func runSource(src string) (string, *Compiled, error) {
	return runWith(src, hostFuncs())
}

func runWith(src string, host map[string]HostFunc) (string, *Compiled, error) {
	prog, err := Parse(src)
	if err != nil {
		return "", nil, err
	}
	c, err := Compile(prog)
	if err != nil {
		return "", nil, err
	}
	var out strings.Builder
	if err := Run(c, host, &out); err != nil {
		return out.String(), c, err
	}
	return out.String(), c, nil
}

