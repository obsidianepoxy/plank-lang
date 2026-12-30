package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Kind int

const (
	VNum Kind = iota
	VStr
	VBool
	VList
	VNone
)

type Value struct {
	K    Kind
	Num  float64
	Str  string
	Bool bool
	List []Value
}

func Num(n float64) Value  { return Value{K: VNum, Num: n} }
func Str(s string) Value   { return Value{K: VStr, Str: s} }
func Bool(b bool) Value    { return Value{K: VBool, Bool: b} }
func None() Value          { return Value{K: VNone} }
func List(items []Value) Value { return Value{K: VList, List: items} }

func (v Value) TypeName() string {
	switch v.K {
	case VNum:
		return "number"
	case VStr:
		return "string"
	case VBool:
		return "true or false"
	case VList:
		return "list"
	}
	return "nothing"
}

func (v Value) Truthy() bool {
	switch v.K {
	case VNum:
		return v.Num != 0
	case VStr:
		return v.Str != ""
	case VBool:
		return v.Bool
	case VList:
		return len(v.List) > 0
	}
	return false
}

func (v Value) String() string {
	switch v.K {
	case VNum:
		if v.Num == math.Trunc(v.Num) && math.Abs(v.Num) < 1e15 {
			return strconv.FormatInt(int64(v.Num), 10)
		}
		return strconv.FormatFloat(v.Num, 'g', -1, 64)
	case VStr:
		return v.Str
	case VBool:
		if v.Bool {
			return "true"
		}
		return "false"
	case VList:
		parts := make([]string, len(v.List))
		for i, x := range v.List {
			parts[i] = x.Repr()
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return "nothing"
}

// Repr is how a value looks inside a list: strings get quotes.
func (v Value) Repr() string {
	if v.K == VStr {
		return strconv.Quote(v.Str)
	}
	return v.String()
}

func Equal(a, b Value) bool {
	if a.K != b.K {
		return false
	}
	switch a.K {
	case VNum:
		return a.Num == b.Num
	case VStr:
		return a.Str == b.Str
	case VBool:
		return a.Bool == b.Bool
	case VList:
		if len(a.List) != len(b.List) {
			return false
		}
		for i := range a.List {
			if !Equal(a.List[i], b.List[i]) {
				return false
			}
		}
		return true
	}
	return true
}

func number(v Value, what string) (float64, error) {
	if v.K != VNum {
		return 0, fmt.Errorf("%s needs a number, not a %s", what, v.TypeName())
	}
	return v.Num, nil
}
