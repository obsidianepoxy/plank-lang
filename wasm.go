//go:build js && wasm

package main

import (
	"fmt"
	"strings"
	"syscall/js"
)

// a session is one compiled program with its own state, so a page can call a
// function in it again and again (one call per frame) without losing the variables.
type session struct {
	vm  *VM
	c   *Compiled
	buf *strings.Builder
}

var sessions = map[int]*session{}
var nextSession = 1

func toJS(v Value) interface{} {
	switch v.K {
	case VNum:
		return v.Num
	case VStr:
		return v.Str
	case VBool:
		return v.Bool
	case VList:
		out := make([]interface{}, len(v.List))
		for i, x := range v.List {
			out[i] = toJS(x)
		}
		return out
	}
	return nil
}

// drawing goes out to the page: window.plankDraw(op, ...args)
func draw(op string, args []Value) (Value, error) {
	call := make([]interface{}, 0, len(args)+1)
	call = append(call, op)
	for _, a := range args {
		call = append(call, toJS(a))
	}
	js.Global().Call("plankDraw", call...)
	return None(), nil
}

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
		"random": func(args []Value) (Value, error) {
			return Num(js.Global().Get("Math").Call("random").Float()), nil
		},
		"sin": mathHost("sin"),
		"cos": mathHost("cos"),
		"sqrt": mathHost("sqrt"),
		"abs": mathHost("abs"),
		"floor": mathHost("floor"),
		"width": func(args []Value) (Value, error) {
			return Num(js.Global().Call("plankSize").Index(0).Float()), nil
		},
		"height": func(args []Value) (Value, error) {
			return Num(js.Global().Call("plankSize").Index(1).Float()), nil
		},
		"clear": func(args []Value) (Value, error) { return draw("clear", args) },
		"rect":  func(args []Value) (Value, error) { return draw("rect", args) },
		"circle": func(args []Value) (Value, error) {
			return draw("circle", args)
		},
		"line": func(args []Value) (Value, error) { return draw("line", args) },
		"text": func(args []Value) (Value, error) { return draw("text", args) },
	}
}

// mathHost wraps a Math.* function: host "sin" with x
func mathHost(name string) HostFunc {
	return func(args []Value) (Value, error) {
		if len(args) != 1 || args[0].K != VNum {
			return None(), fmt.Errorf("%s wants one number", name)
		}
		return Num(js.Global().Get("Math").Call(name, args[0].Num).Float()), nil
	}
}

func main() {
	js.Global().Set("plankNew", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 1 {
			return map[string]interface{}{"ok": false, "error": "no source given", "out": ""}
		}
		prog, err := Parse(args[0].String())
		if err != nil {
			return map[string]interface{}{"ok": false, "error": err.Error(), "out": ""}
		}
		c, err := Compile(prog)
		if err != nil {
			return map[string]interface{}{"ok": false, "error": err.Error(), "out": ""}
		}
		buf := &strings.Builder{}
		vm := NewVM(c, hostFuncsJS(), buf)
		runErr := vm.RunMain()
		id := nextSession
		nextSession++
		sessions[id] = &session{vm: vm, c: c, buf: buf}
		out := buf.String()
		buf.Reset()
		res := map[string]interface{}{
			"ok":       runErr == nil,
			"out":      out,
			"id":       id,
			"hasFrame": c.HasFunc("frame"),
		}
		if runErr != nil {
			res["error"] = runErr.Error()
		}
		return res
	}))

	js.Global().Set("plankCall", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) < 2 {
			return map[string]interface{}{"ok": false, "error": "plankCall wants a session and a name"}
		}
		s, ok := sessions[args[0].Int()]
		if !ok {
			return map[string]interface{}{"ok": false, "error": "that program is not running any more"}
		}
		var callArgs []Value
		if len(args) > 2 && !args[2].IsUndefined() && !args[2].IsNull() {
			callArgs = []Value{Num(args[2].Float())}
		}
		v, err := s.vm.Call(args[1].String(), callArgs)
		out := s.buf.String()
		s.buf.Reset()
		if err != nil {
			return map[string]interface{}{"ok": false, "error": err.Error(), "out": out}
		}
		return map[string]interface{}{"ok": true, "value": v.String(), "out": out}
	}))

	js.Global().Set("plankDrop", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) > 0 {
			delete(sessions, args[0].Int())
		}
		return nil
	}))

	js.Global().Set("plankDump", js.FuncOf(func(this js.Value, args []js.Value) interface{} {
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
	}))

	select {}
}
