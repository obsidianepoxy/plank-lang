// plank — a small language that reads like a sentence.
//
//	plank run file.plk    compile and run a program
//	plank dump file.plk   print the bytecode
//	plank repl            try things line by line
package main

import (
	"fmt"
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

func hostFuncs() map[string]HostFunc {
	return map[string]HostFunc{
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
	}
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

