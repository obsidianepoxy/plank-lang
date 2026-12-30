package main

import (
	"fmt"
	"io"
	"math"
	"strings"
)

// HostFunc is a function from the outside world that a plank program can call
// with: host "name" with a, b
type HostFunc func(args []Value) (Value, error)

type VM struct {
	c      *Compiled
	host   map[string]HostFunc
	out    io.Writer
	stack  []Value
	globals []Value
	frames []frame
	steps  int
	limit  int
	notes  []note
	marks  [][]Value
}

type note struct {
	Line   int
	Reason string
	Value  bool
}

type frame struct {
	fn      int // -1 = main
	locals  []Value
	retPC   int
}

func NewVM(c *Compiled, host map[string]HostFunc, out io.Writer) *VM {
	vm := &VM{c: c, host: host, out: out, limit: 20_000_000}
	vm.globals = make([]Value, len(c.Names))
	for i := range vm.globals {
		vm.globals[i] = None()
	}
	return vm
}

// Run executes the compiled program and returns everything it said.
func Run(c *Compiled, host map[string]HostFunc, out io.Writer) error {
	return NewVM(c, host, out).RunMain()
}

// RunMain runs the top level of the program, from the first instruction.
func (vm *VM) RunMain() error {
	vm.stack = vm.stack[:0]
	vm.frames = []frame{{fn: -1, retPC: -1}}
	vm.steps = 0
	_, err := vm.loop(0, false)
	return err
}

// HasFunc reports whether the program defines a function with this name.
func (c *Compiled) HasFunc(name string) bool {
	for _, f := range c.Funcs {
		if f.Name == name {
			return true
		}
	}
	return false
}

// Call runs one function of the program again, with the state it already has.
// It is how the browser draws a frame at a time.
func (vm *VM) Call(name string, args []Value) (Value, error) {
	idx := -1
	for i, f := range vm.c.Funcs {
		if f.Name == name {
			idx = i
			break
		}
	}
	if idx < 0 {
		return None(), fmt.Errorf("there is no function named %s", name)
	}
	if len(args) != vm.c.Funcs[idx].Params {
		return None(), fmt.Errorf("%s wants %d value(s), you gave %d", name, vm.c.Funcs[idx].Params, len(args))
	}
	vm.stack = vm.stack[:0]
	vm.frames = []frame{{fn: idx, locals: args, retPC: -1}}
	vm.steps = 0
	return vm.loop(vm.c.Funcs[idx].Entry, true)
}

func (vm *VM) loop(pc int, inCall bool) (Value, error) {
	c := vm.c
	for {
		if pc < 0 || pc >= len(c.Code) {
			return None(), fmt.Errorf("the program ran off the end of its own code")
		}
		in := c.Code[pc]
		vm.steps++
		if vm.steps > vm.limit {
			return None(), fmt.Errorf("line %d: this program has taken %d steps — it is probably stuck in a loop", in.Line, vm.limit)
		}
		pc++

		fail := func(err error) error {
			return fmt.Errorf("line %d: %v", in.Line, err)
		}

		switch in.Op {
		case OpPushConst:
			vm.push(c.Consts[in.Arg])
		case OpPop:
			if _, err := vm.pop(); err != nil {
				return None(), fail(err)
			}
		case OpLoadGlobal:
			vm.push(vm.globals[in.Arg])
		case OpStoreGlobal:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			vm.globals[in.Arg] = v
		case OpLoadLocal:
			f := &vm.frames[len(vm.frames)-1]
			if in.Arg >= len(f.locals) {
				return None(), fail(fmt.Errorf("there is no value in slot %d", in.Arg))
			}
			vm.push(f.locals[in.Arg])
		case OpStoreLocal:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			f := &vm.frames[len(vm.frames)-1]
			for len(f.locals) <= in.Arg {
				f.locals = append(f.locals, None())
			}
			f.locals[in.Arg] = v
		case OpAdd, OpSub, OpMul, OpDiv, OpMod:
			b, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			a, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			if in.Op == OpAdd && (a.K == VStr || b.K == VStr) {
				vm.push(Str(a.String() + b.String()))
				continue
			}
			x, err := number(a, "math")
			if err != nil {
				return None(), fail(err)
			}
			y, err := number(b, "math")
			if err != nil {
				return None(), fail(err)
			}
			switch in.Op {
			case OpAdd:
				vm.push(Num(x + y))
			case OpSub:
				vm.push(Num(x - y))
			case OpMul:
				vm.push(Num(x * y))
			case OpDiv:
				if y == 0 {
					return None(), fail(fmt.Errorf("you cannot divide by zero"))
				}
				vm.push(Num(x / y))
			case OpMod:
				if y == 0 {
					return None(), fail(fmt.Errorf("you cannot take a number mod zero"))
				}
				vm.push(Num(math.Mod(x, y)))
			}
		case OpNeg:
			a, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			x, err := number(a, "minus")
			if err != nil {
				return None(), fail(err)
			}
			vm.push(Num(-x))
		case OpNot:
			a, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			vm.push(Bool(!a.Truthy()))
		case OpEq:
			b, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			a, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			vm.push(Bool(Equal(a, b)))
		case OpNe:
			b, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			a, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			vm.push(Bool(!Equal(a, b)))
		case OpLt, OpGt:
			b, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			a, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			x, err := number(a, "a comparison")
			if err != nil {
				return None(), fail(err)
			}
			y, err := number(b, "a comparison")
			if err != nil {
				return None(), fail(err)
			}
			if in.Op == OpLt {
				vm.push(Bool(x < y))
			} else {
				vm.push(Bool(x > y))
			}
		case OpJump:
			pc = in.Arg
		case OpJumpIfFalse:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			if !v.Truthy() {
				pc = in.Arg
			}
		case OpJumpIfFalseKeep:
			v, err := vm.peek()
			if err != nil {
				return None(), fail(err)
			}
			if !v.Truthy() {
				pc = in.Arg
			}
		case OpJumpIfTrueKeep:
			v, err := vm.peek()
			if err != nil {
				return None(), fail(err)
			}
			if v.Truthy() {
				pc = in.Arg
			}
		case OpPrint:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			fmt.Fprintln(vm.out, v.String())
		case OpCall:
			args := make([]Value, in.Arg2)
			for i := in.Arg2 - 1; i >= 0; i-- {
				v, err := vm.pop()
				if err != nil {
					return None(), fail(err)
				}
				args[i] = v
			}
			fn := c.Funcs[in.Arg]
			if len(vm.frames) > 1000 {
				return None(), fail(fmt.Errorf("the call stack is 1000 deep — is %s calling itself forever?", fn.Name))
			}
			vm.frames = append(vm.frames, frame{fn: in.Arg, locals: args, retPC: pc})
			pc = fn.Entry
		case OpRet:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			if len(vm.frames) == 1 {
				if inCall {
					vm.frames = vm.frames[:0]
					return v, nil
				}
				return None(), fail(fmt.Errorf("give only works inside a to block"))
			}
			top := vm.frames[len(vm.frames)-1]
			vm.frames = vm.frames[:len(vm.frames)-1]
			pc = top.retPC
			vm.push(v)
		case OpMakeList:
			items := make([]Value, in.Arg)
			for i := in.Arg - 1; i >= 0; i-- {
				v, err := vm.pop()
				if err != nil {
					return None(), fail(err)
				}
				items[i] = v
			}
			vm.push(List(items))
		case OpIndex:
			iv, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			xv, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			if xv.K != VList && xv.K != VStr {
				return None(), fail(fmt.Errorf("only a list or a string can be read at a position, not a %s", xv.TypeName()))
			}
			n, err := number(iv, "a position")
			if err != nil {
				return None(), fail(err)
			}
			i := int(n)
			if float64(i) != n {
				return None(), fail(fmt.Errorf("a position must be a whole number"))
			}
			if xv.K == VStr {
				if i < 0 || i >= len(xv.Str) {
					return None(), fail(fmt.Errorf("position %d is outside the string (it has %d letters)", i, len(xv.Str)))
				}
				vm.push(Str(string(xv.Str[i])))
				continue
			}
			if i < 0 || i >= len(xv.List) {
				return None(), fail(fmt.Errorf("position %d is outside the list (it has %d items)", i, len(xv.List)))
			}
			vm.push(xv.List[i])
		case OpSize:
			xv, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			switch xv.K {
			case VList:
				vm.push(Num(float64(len(xv.List))))
			case VStr:
				vm.push(Num(float64(len(xv.Str))))
			default:
				return None(), fail(fmt.Errorf("size needs a list or a string, not a %s", xv.TypeName()))
			}
		case OpPushTo:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			xv, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			if xv.K != VList {
				return None(), fail(fmt.Errorf("push needs a list, not a %s", xv.TypeName()))
			}
			xv.List = append(xv.List, v)
			vm.push(xv)
		case OpJoin:
			b, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			a, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			vm.push(Str(a.String() + b.String()))
		case OpHost:
			args := make([]Value, in.Arg)
			for i := in.Arg - 1; i >= 0; i-- {
				v, err := vm.pop()
				if err != nil {
					return None(), fail(err)
				}
				args[i] = v
			}
			nameV, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			if nameV.K != VStr {
				return None(), fail(fmt.Errorf("host wants the name of a host function as a string"))
			}
			h, ok := vm.host[nameV.Str]
			if !ok {
				names := make([]string, 0, len(vm.host))
				for n := range vm.host {
					names = append(names, n)
				}
				return None(), fail(fmt.Errorf("there is no host function called %q (here: %s)", nameV.Str, strings.Join(names, ", ")))
			}
			v, err := h(args)
			if err != nil {
				return None(), fail(err)
			}
			vm.push(v)
		case OpShow:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			fmt.Fprint(vm.out, v.String())
		case OpSetIndex:
			v, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			iv, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			xv, err := vm.pop()
			if err != nil {
				return None(), fail(err)
			}
			if xv.K != VList {
				return None(), fail(fmt.Errorf("only a list can have an item set, not a %s", xv.TypeName()))
			}
			n, err := number(iv, "a position")
			if err != nil {
				return None(), fail(err)
			}
			i := int(n)
			if float64(i) != n {
				return None(), fail(fmt.Errorf("a position must be a whole number"))
			}
			if i < 0 || i >= len(xv.List) {
				return None(), fail(fmt.Errorf("position %d is outside the list (it has %d items)", i, len(xv.List)))
			}
			xv.List[i] = v
			vm.push(xv)
		case OpNote:
			v, err := vm.peek()
			if err != nil {
				return None(), fail(err)
			}
			vm.notes = append(vm.notes, note{Line: in.Line, Reason: c.Consts[in.Arg].Str, Value: v.Truthy()})
			if len(vm.notes) > 64 {
				vm.notes = vm.notes[len(vm.notes)-64:]
			}
		case OpWhy:
			if len(vm.notes) == 0 {
				fmt.Fprintln(vm.out, "nothing to explain yet")
				break
			}
			n := vm.notes[len(vm.notes)-1]
			verdict := "false"
			if n.Value {
				verdict = "true"
			}
			fmt.Fprintf(vm.out, "line %d: %s — %s\n", n.Line, n.Reason, verdict)
		case OpRemember:
			mark := make([]Value, len(vm.globals))
			copy(mark, vm.globals)
			vm.marks = append(vm.marks, mark)
		case OpRewind:
			if len(vm.marks) == 0 {
				return None(), fail(fmt.Errorf("there is nothing to rewind to — write remember first"))
			}
			mark := vm.marks[len(vm.marks)-1]
			vm.marks = vm.marks[:len(vm.marks)-1]
			copy(vm.globals, mark)
		case OpHalt:
			return None(), nil
		default:
			return None(), fail(fmt.Errorf("unknown instruction %d", in.Op))
		}
	}
}

func (vm *VM) push(v Value) { vm.stack = append(vm.stack, v) }

func (vm *VM) pop() (Value, error) {
	if len(vm.stack) == 0 {
		return None(), fmt.Errorf("the stack ran dry")
	}
	v := vm.stack[len(vm.stack)-1]
	vm.stack = vm.stack[:len(vm.stack)-1]
	return v, nil
}

func (vm *VM) peek() (Value, error) {
	if len(vm.stack) == 0 {
		return None(), fmt.Errorf("the stack ran dry")
	}
	return vm.stack[len(vm.stack)-1], nil
}
