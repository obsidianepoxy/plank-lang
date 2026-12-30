//go:build js && wasm

package main

import (
	"fmt"
	"strings"
	"syscall/js"
)

// host functions available to a plank program inside the browser
func hostFuncsJS() map[string]HostFunc {
	return map[string]HostFunc{
		"now": func(args []Value) (Value, error) {
			return Num(float64(js.Global().Get("Date").Call("now").Int()) / 1000), nil
		},
		"char": func(args []Value) (Value, error) {
			if len(args) != 1 || args[0].K != VNum {
				return None(), fmt.Errorf("char wants one number")
			}
			return Str(string(rune(int(args[0].Num)))), nil
		},
		"alert": func(args []Value) (Value, error) {
			if len(args) != 1 {
				return None(), fmt.Errorf("alert wants one thing to show")
			}
			js.Global().Call("alert", args[0].String())
			return None(), nil
		},
		"prompt": func(args []Value) (Value, error) {
			q := "?"
			if len(args) > 0 {
				q = args[0].String()
			}
			res := js.Global().Call("prompt", q)
			if res.IsNull() || res.IsUndefined() {
				return None(), nil
			}
			return Str(res.String()), nil
		},
	}
}

func main() {
	run := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 1 {
			return map[string]interface{}{"ok": false, "error": "no source given", "out": ""}
		}
		out, _, err := runWith(args[0].String(), hostFuncsJS())
		if err != nil {
			return map[string]interface{}{"ok": false, "error": err.Error(), "out": out}
		}
		return map[string]interface{}{"ok": true, "error": "", "out": out}
	})

	dump := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 1 {
			return ""
		}
		prog, err := Parse(args[0].String())
		if err != nil {
			return "error: " + err.Error()
		}
		c, err := Compile(prog)
		if err != nil {
			return "error: " + err.Error()
		}
		return strings.TrimRight(c.Disassemble(), "\n")
	})

	js.Global().Set("plankRun", run)
	js.Global().Set("plankDump", dump)
	select {}
}
