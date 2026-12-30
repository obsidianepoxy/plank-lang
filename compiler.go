package main

import "fmt"

type compiler struct {
	c         *Compiled
	fnIdx     int // -1 = main
	locals    map[string]int
	numLocals int
	loopEnds  [][]int // patches for "bail"
}

func Compile(p *Program) (*Compiled, error) {
	c := &Compiled{}
	fnIndex := map[string]int{}
	for i, f := range p.Funcs {
		if _, dup := fnIndex[f.Name]; dup {
			return nil, fmt.Errorf("line %d: there are two functions named %s", f.L, f.Name)
		}
		fnIndex[f.Name] = i
		c.Funcs = append(c.Funcs, &Func{Name: f.Name, Params: len(f.Params)})
	}

	main := &compiler{c: c, fnIdx: -1, locals: map[string]int{}}
	for _, s := range p.Main {
		if err := main.stmt(s); err != nil {
			return nil, err
		}
	}
	main.emit(OpHalt, 0, 0, 0)

	for i, f := range p.Funcs {
		c.Funcs[i].Entry = len(c.Code)
		cc := &compiler{c: c, fnIdx: i, locals: map[string]int{}}
		for j, name := range f.Params {
			cc.locals[name] = j
		}
		cc.numLocals = len(f.Params)
		for _, s := range f.Body {
			if err := cc.stmt(s); err != nil {
				return nil, err
			}
		}
		// falling off the end gives back nothing
		cc.emit(OpPushConst, cc.constIdx(None()), 0, 0)
		cc.emit(OpRet, 0, 0, 0)
		c.Funcs[i].Locals = cc.numLocals
	}
	return c, nil
}

func (cc *compiler) emit(op Op, arg, arg2, line int) int {
	cc.c.Code = append(cc.c.Code, Instr{Op: op, Arg: arg, Arg2: arg2, Line: line})
	return len(cc.c.Code) - 1
}

func (cc *compiler) patch(at int) { cc.c.Code[at].Arg = len(cc.c.Code) }

func (cc *compiler) constIdx(v Value) int {
	for i, c := range cc.c.Consts {
		if Equal(c, v) {
			return i
		}
	}
	cc.c.Consts = append(cc.c.Consts, v)
	return len(cc.c.Consts) - 1
}

func (cc *compiler) globalIdx(name string) int {
	for i, n := range cc.c.Names {
		if n == name {
			return i
		}
	}
	cc.c.Names = append(cc.c.Names, name)
	return len(cc.c.Names) - 1
}

func (cc *compiler) hasGlobal(name string) bool {
	for _, n := range cc.c.Names {
		if n == name {
			return true
		}
	}
	return false
}

func (cc *compiler) local(name string) (int, bool) {
	if cc.fnIdx < 0 {
		return 0, false
	}
	s, ok := cc.locals[name]
	return s, ok
}

func (cc *compiler) stmt(s Stmt) error {
	switch s := s.(type) {
	case *MakeStmt:
		if err := cc.expr(s.V); err != nil {
			return err
		}
		if cc.fnIdx >= 0 {
			slot := cc.numLocals
			cc.numLocals++
			cc.locals[s.Name] = slot
			cc.emit(OpStoreLocal, slot, 0, s.L)
		} else {
			cc.emit(OpStoreGlobal, cc.globalIdx(s.Name), 0, s.L)
		}

	case *SetStmt:
		if slot, ok := cc.local(s.Name); ok {
			if err := cc.expr(s.V); err != nil {
				return err
			}
			cc.emit(OpStoreLocal, slot, 0, s.L)
			return nil
		}
		if !cc.hasGlobal(s.Name) {
			return fmt.Errorf("line %d: %s was never made — write make %s be ... first", s.L, s.Name, s.Name)
		}
		if err := cc.expr(s.V); err != nil {
			return err
		}
		cc.emit(OpStoreGlobal, cc.globalIdx(s.Name), 0, s.L)

	case *ExprStmt:
		if err := cc.expr(s.V); err != nil {
			return err
		}
		cc.emit(OpPop, 0, 0, s.L)

	case *SayStmt:
		if err := cc.expr(s.V); err != nil {
			return err
		}
		cc.emit(OpPrint, 0, 0, s.L)

	case *ShowStmt:
		if err := cc.expr(s.V); err != nil {
			return err
		}
		cc.emit(OpShow, 0, 0, s.L)

	case *SetAtStmt:
		// load the list, the position and the value, then write the element back
		if slot, ok := cc.local(s.Name); ok {
			cc.emit(OpLoadLocal, slot, 0, s.L)
			if err := cc.expr(s.I); err != nil {
				return err
			}
			if err := cc.expr(s.V); err != nil {
				return err
			}
			cc.emit(OpSetIndex, 0, 0, s.L)
			cc.emit(OpStoreLocal, slot, 0, s.L)
			return nil
		}
		if !cc.hasGlobal(s.Name) {
			return fmt.Errorf("line %d: %s was never made — write make %s be a list of ... first", s.L, s.Name, s.Name)
		}
		cc.emit(OpLoadGlobal, cc.globalIdx(s.Name), 0, s.L)
		if err := cc.expr(s.I); err != nil {
			return err
		}
		if err := cc.expr(s.V); err != nil {
			return err
		}
		cc.emit(OpSetIndex, 0, 0, s.L)
		cc.emit(OpStoreGlobal, cc.globalIdx(s.Name), 0, s.L)

	case *GiveStmt:
		if cc.fnIdx < 0 {
			return fmt.Errorf("line %d: give only works inside a to block", s.L)
		}
		if err := cc.expr(s.V); err != nil {
			return err
		}
		cc.emit(OpRet, 0, 0, s.L)

	case *WhyStmt:
		cc.emit(OpWhy, 0, 0, s.L)

	case *RememberStmt:
		cc.emit(OpRemember, 0, 0, s.L)

	case *RewindStmt:
		cc.emit(OpRewind, 0, 0, s.L)

	case *BailStmt:
		if len(cc.loopEnds) == 0 {
			return fmt.Errorf("line %d: bail only works inside a while", s.L)
		}
		at := cc.emit(OpJump, 0, 0, s.L)
		top := len(cc.loopEnds) - 1
		cc.loopEnds[top] = append(cc.loopEnds[top], at)

	case *PushStmt:
		if slot, ok := cc.local(s.Target); ok {
			cc.emit(OpLoadLocal, slot, 0, s.L)
			if err := cc.expr(s.V); err != nil {
				return err
			}
			cc.emit(OpPushTo, 0, 0, s.L)
			cc.emit(OpStoreLocal, slot, 0, s.L)
			return nil
		}
		if !cc.hasGlobal(s.Target) {
			return fmt.Errorf("line %d: %s was never made — write make %s be a list of ... first", s.L, s.Target, s.Target)
		}
		cc.emit(OpLoadGlobal, cc.globalIdx(s.Target), 0, s.L)
		if err := cc.expr(s.V); err != nil {
			return err
		}
		cc.emit(OpPushTo, 0, 0, s.L)
		cc.emit(OpStoreGlobal, cc.globalIdx(s.Target), 0, s.L)

	case *IfStmt:
		if err := cc.expr(s.Cond); err != nil {
			return err
		}
		if s.Reason != "" {
			cc.emit(OpNote, cc.constIdx(Str(s.Reason)), 0, s.L)
		}
		jf := cc.emit(OpJumpIfFalse, 0, 0, s.L)
		for _, t := range s.Then {
			if err := cc.stmt(t); err != nil {
				return err
			}
		}
		if len(s.Else) > 0 {
			j := cc.emit(OpJump, 0, 0, s.L)
			cc.patch(jf)
			for _, e := range s.Else {
				if err := cc.stmt(e); err != nil {
					return err
				}
			}
			cc.patch(j)
		} else {
			cc.patch(jf)
		}

	case *WhileStmt:
		start := len(cc.c.Code)
		if err := cc.expr(s.Cond); err != nil {
			return err
		}
		if s.Reason != "" {
			cc.emit(OpNote, cc.constIdx(Str(s.Reason)), 0, s.L)
		}
		jf := cc.emit(OpJumpIfFalse, 0, 0, s.L)
		cc.loopEnds = append(cc.loopEnds, nil)
		for _, b := range s.Body {
			if err := cc.stmt(b); err != nil {
				return err
			}
		}
		cc.emit(OpJump, start, 0, s.L)
		end := len(cc.c.Code)
		cc.c.Code[jf].Arg = end
		for _, at := range cc.loopEnds[len(cc.loopEnds)-1] {
			cc.c.Code[at].Arg = end
		}
		cc.loopEnds = cc.loopEnds[:len(cc.loopEnds)-1]

	default:
		return fmt.Errorf("line %d: I cannot compile that statement", s.Line())
	}
	return nil
}

func (cc *compiler) expr(e Expr) error {
	switch e := e.(type) {
	case *NumLit:
		cc.emit(OpPushConst, cc.constIdx(Num(e.V)), 0, e.L)
	case *StrLit:
		cc.emit(OpPushConst, cc.constIdx(Str(e.V)), 0, e.L)
	case *BoolLit:
		cc.emit(OpPushConst, cc.constIdx(Bool(e.V)), 0, e.L)
	case *NoneLit:
		cc.emit(OpPushConst, cc.constIdx(None()), 0, e.L)

	case *NameRef:
		if slot, ok := cc.local(e.Name); ok {
			cc.emit(OpLoadLocal, slot, 0, e.L)
			return nil
		}
		if cc.hasGlobal(e.Name) {
			cc.emit(OpLoadGlobal, cc.globalIdx(e.Name), 0, e.L)
			return nil
		}
		// a function that takes nothing can be called by its name alone
		for i, f := range cc.c.Funcs {
			if f.Name == e.Name && f.Params == 0 {
				cc.emit(OpCall, i, 0, e.L)
				return nil
			}
		}
		return fmt.Errorf("line %d: I have never heard of %s", e.L, e.Name)

	case *Unary:
		if err := cc.expr(e.X); err != nil {
			return err
		}
		if e.Op == KNot {
			cc.emit(OpNot, 0, 0, e.L)
		} else {
			cc.emit(OpNeg, 0, 0, e.L)
		}

	case *Binary:
		if e.Op == KAnd || e.Op == KOr {
			if err := cc.expr(e.X); err != nil {
				return err
			}
			var jump int
			if e.Op == KAnd {
				jump = cc.emit(OpJumpIfFalseKeep, 0, 0, e.L)
			} else {
				jump = cc.emit(OpJumpIfTrueKeep, 0, 0, e.L)
			}
			cc.emit(OpPop, 0, 0, e.L)
			if err := cc.expr(e.Y); err != nil {
				return err
			}
			cc.patch(jump)
			return nil
		}
		if err := cc.expr(e.X); err != nil {
			return err
		}
		if err := cc.expr(e.Y); err != nil {
			return err
		}
		switch e.Op {
		case KPlus:
			cc.emit(OpAdd, 0, 0, e.L)
		case KMinus:
			cc.emit(OpSub, 0, 0, e.L)
		case KTimes:
			cc.emit(OpMul, 0, 0, e.L)
		case KOver:
			cc.emit(OpDiv, 0, 0, e.L)
		case KMod:
			cc.emit(OpMod, 0, 0, e.L)
		case KCmpIs:
			cc.emit(OpEq, 0, 0, e.L)
		case KCmpLt:
			cc.emit(OpLt, 0, 0, e.L)
		default:
			cc.emit(OpGt, 0, 0, e.L)
		}

	case *Call:
		idx := -1
		for i, f := range cc.c.Funcs {
			if f.Name == e.Name {
				idx = i
				break
			}
		}
		if idx < 0 {
			return fmt.Errorf("line %d: there is no function named %s", e.L, e.Name)
		}
		if len(e.Args) != cc.c.Funcs[idx].Params {
			return fmt.Errorf("line %d: %s wants %d value(s), you gave %d", e.L, e.Name, cc.c.Funcs[idx].Params, len(e.Args))
		}
		for _, a := range e.Args {
			if err := cc.expr(a); err != nil {
				return err
			}
		}
		cc.emit(OpCall, idx, len(e.Args), e.L)

	case *ListLit:
		for _, it := range e.Items {
			if err := cc.expr(it); err != nil {
				return err
			}
		}
		cc.emit(OpMakeList, len(e.Items), 0, e.L)

	case *Index:
		if err := cc.expr(e.X); err != nil {
			return err
		}
		if err := cc.expr(e.I); err != nil {
			return err
		}
		cc.emit(OpIndex, 0, 0, e.L)

	case *SizeOf:
		if err := cc.expr(e.X); err != nil {
			return err
		}
		cc.emit(OpSize, 0, 0, e.L)

	case *Join:
		if err := cc.expr(e.A); err != nil {
			return err
		}
		if err := cc.expr(e.B); err != nil {
			return err
		}
		cc.emit(OpJoin, 0, 0, e.L)

	case *HostCall:
		if err := cc.expr(e.Name); err != nil {
			return err
		}
		for _, a := range e.Args {
			if err := cc.expr(a); err != nil {
				return err
			}
		}
		cc.emit(OpHost, len(e.Args), 0, e.L)

	default:
		return fmt.Errorf("line %d: I cannot compile that expression", e.Line())
	}
	return nil
}
