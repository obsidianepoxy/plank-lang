package main

import "fmt"

type Op byte

const (
	OpPushConst Op = iota
	OpPop
	OpLoadGlobal
	OpStoreGlobal
	OpLoadLocal
	OpStoreLocal
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpMod
	OpNeg
	OpNot
	OpEq
	OpNe
	OpLt
	OpGt
	OpJump
	OpJumpIfFalse
	OpJumpIfFalseKeep
	OpJumpIfTrueKeep
	OpPrint
	OpCall
	OpRet
	OpMakeList
	OpIndex
	OpSize
	OpPushTo
	OpJoin
	OpHost
	OpShow
	OpSetIndex
	OpNote
	OpWhy
	OpRemember
	OpRewind
	OpHalt
)

var opNames = map[Op]string{
	OpPushConst: "PUSH", OpPop: "POP", OpLoadGlobal: "LOAD_G", OpStoreGlobal: "STORE_G",
	OpLoadLocal: "LOAD_L", OpStoreLocal: "STORE_L", OpAdd: "ADD", OpSub: "SUB", OpMul: "MUL",
	OpDiv: "DIV", OpMod: "MOD", OpNeg: "NEG", OpNot: "NOT", OpEq: "EQ", OpNe: "NE",
	OpLt: "LT", OpGt: "GT", OpJump: "JUMP", OpJumpIfFalse: "JUMP_IF_FALSE",
	OpJumpIfFalseKeep: "JUMP_IF_FALSE_KEEP", OpJumpIfTrueKeep: "JUMP_IF_TRUE_KEEP",
	OpPrint: "PRINT", OpCall: "CALL", OpRet: "RET", OpMakeList: "LIST", OpIndex: "INDEX",
	OpSize: "SIZE", OpPushTo: "PUSH_TO", OpJoin: "JOIN", OpHost: "HOST", OpShow: "SHOW", OpSetIndex: "SET_INDEX", OpNote: "NOTE", OpWhy: "WHY",
	OpRemember: "REMEMBER", OpRewind: "REWIND", OpHalt: "HALT",
}

type Instr struct {
	Op   Op
	Arg  int
	Arg2 int
	Line int
}

type Func struct {
	Name   string
	Params int
	Entry  int
	Locals int
}

type Compiled struct {
	Code   []Instr
	Consts []Value
	Names  []string
	Funcs  []*Func
}

// Disassemble is what `plank dump` prints.
func (c *Compiled) Disassemble() string {
	out := ""
	out += fmt.Sprintf("; %d instructions, %d constants, %d globals, %d functions\n", len(c.Code), len(c.Consts), len(c.Names), len(c.Funcs))
	for i, f := range c.Funcs {
		out += fmt.Sprintf("; func %d %s/%d at %d\n", i, f.Name, f.Params, f.Entry)
	}
	for pc, in := range c.Code {
		line := fmt.Sprintf("%4d  %-20s", pc, opNames[in.Op])
		switch in.Op {
		case OpPushConst:
			line += fmt.Sprintf(" %d ; %s", in.Arg, c.Consts[in.Arg].Repr())
		case OpLoadGlobal, OpStoreGlobal:
			line += fmt.Sprintf(" %d ; %s", in.Arg, c.Names[in.Arg])
		case OpLoadLocal, OpStoreLocal:
			line += fmt.Sprintf(" %d", in.Arg)
		case OpJump, OpJumpIfFalse, OpJumpIfFalseKeep, OpJumpIfTrueKeep:
			line += fmt.Sprintf(" %d", in.Arg)
		case OpCall:
			line += fmt.Sprintf(" %s/%d", c.Funcs[in.Arg].Name, in.Arg2)
		case OpHost:
			line += fmt.Sprintf(" argc=%d", in.Arg)
		case OpMakeList:
			line += fmt.Sprintf(" %d", in.Arg)
		case OpNote:
			line += fmt.Sprintf(" %d ; %q", in.Arg, c.Consts[in.Arg].Str)
		}
		out += line + "\n"
	}
	return out
}
