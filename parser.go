package main

import "fmt"

type parser struct {
	toks []Token
	pos  int
}

func Parse(src string) (*Program, error) {
	toks, err := Lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	prog := &Program{}

	p.skipNewlines()
	for !p.at(TEOF) {
		if p.at(KTo) {
			f, err := p.funcDecl()
			if err != nil {
				return nil, err
			}
			prog.Funcs = append(prog.Funcs, f)
		} else {
			s, err := p.stmt()
			if err != nil {
				return nil, err
			}
			prog.Main = append(prog.Main, s)
		}
		if err := p.endOfLine(); err != nil {
			return nil, err
		}
		p.skipNewlines()
	}
	return prog, nil
}

func (p *parser) peek() Token { return p.toks[p.pos] }
func (p *parser) at(k TokKind) bool {
	return p.peek().Kind == k
}
func (p *parser) take() Token {
	t := p.toks[p.pos]
	if t.Kind != TEOF {
		p.pos++
	}
	return t
}
func (p *parser) want(k TokKind, what string) (Token, error) {
	if !p.at(k) {
		return Token{}, fmt.Errorf("line %d: I wanted %s, not %s", p.peek().Line, what, p.peek())
	}
	return p.take(), nil
}
func (p *parser) skipNewlines() {
	for p.at(TNewline) {
		p.take()
	}
}
func (p *parser) endOfLine() error {
	if p.at(TEOF) || p.at(TNewline) {
		return nil
	}
	return fmt.Errorf("line %d: %s is left over at the end of the line", p.peek().Line, p.peek())
}

func (p *parser) funcDecl() (*FuncDecl, error) {
	to := p.take() // "to"
	name, err := p.want(TName, "a name after to")
	if err != nil {
		return nil, err
	}
	f := &FuncDecl{Name: name.Text, L: to.Line}
	if p.at(KWith) {
		p.take()
		for {
			n, err := p.want(TName, "a parameter name")
			if err != nil {
				return nil, err
			}
			f.Params = append(f.Params, n.Text)
			if !p.at(TokKind(',')) {
				break
			}
			p.take()
		}
	}
	if err := p.endOfLine(); err != nil {
		return nil, err
	}
	body, _, err := p.block()
	if err != nil {
		return nil, err
	}
	f.Body = body
	return f, nil
}

// block reads statements until "done" (or "otherwise"), and eats the closing word.
func (p *parser) block() ([]Stmt, TokKind, error) {
	var out []Stmt
	p.skipNewlines()
	for {
		if p.at(KDone) || p.at(KOtherwise) {
			k := p.take().Kind
			return out, k, nil
		}
		if p.at(TEOF) {
			return nil, TEOF, fmt.Errorf("line %d: this block has no done", p.peek().Line)
		}
		s, err := p.stmt()
		if err != nil {
			return nil, TEOF, err
		}
		out = append(out, s)
		if err := p.endOfLine(); err != nil {
			return nil, TEOF, err
		}
		p.skipNewlines()
	}
}

// because "a reason" may follow the condition of an if or a while.
func (p *parser) because() (string, error) {
	if !p.at(KBecause) {
		return "", nil
	}
	p.take()
	if !p.at(TString) {
		return "", fmt.Errorf("line %d: because wants a reason in quotes", p.peek().Line)
	}
	return p.take().Text, nil
}

func (p *parser) stmt() (Stmt, error) {
	t := p.peek()
	switch t.Kind {
	case KMake:
		p.take()
		n, err := p.want(TName, "a name after make")
		if err != nil {
			return nil, err
		}
		if _, err := p.want(KBe, "be"); err != nil {
			return nil, err
		}
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &MakeStmt{Name: n.Text, V: e, L: t.Line}, nil

	case KSet:
		p.take()
		n, err := p.want(TName, "a name after set")
		if err != nil {
			return nil, err
		}
		if p.at(KAt) {
			p.take()
			idx, err := p.expr()
			if err != nil {
				return nil, err
			}
			if _, err := p.want(KTo, "to"); err != nil {
				return nil, err
			}
			v, err := p.expr()
			if err != nil {
				return nil, err
			}
			return &SetAtStmt{Name: n.Text, I: idx, V: v, L: t.Line}, nil
		}
		if _, err := p.want(KTo, "to"); err != nil {
			return nil, err
		}
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &SetStmt{Name: n.Text, V: e, L: t.Line}, nil

	case KShow:
		p.take()
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &ShowStmt{V: e, L: t.Line}, nil

	case KSay:
		p.take()
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &SayStmt{V: e, L: t.Line}, nil

	case KGive:
		p.take()
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &GiveStmt{V: e, L: t.Line}, nil

	case KBail:
		p.take()
		return &BailStmt{L: t.Line}, nil

	case KWhy:
		p.take()
		return &WhyStmt{L: t.Line}, nil

	case KRemember:
		p.take()
		return &RememberStmt{L: t.Line}, nil

	case KRewind:
		p.take()
		return &RewindStmt{L: t.Line}, nil

	case KPush:
		p.take()
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.want(KTo, "to"); err != nil {
			return nil, err
		}
		n, err := p.want(TName, "the list to push into")
		if err != nil {
			return nil, err
		}
		return &PushStmt{V: e, Target: n.Text, L: t.Line}, nil

	case KIf:
		p.take()
		cond, err := p.expr()
		if err != nil {
			return nil, err
		}
		reason, err := p.because()
		if err != nil {
			return nil, err
		}
		if err := p.endOfLine(); err != nil {
			return nil, err
		}
		then, stop, err := p.block()
		if err != nil {
			return nil, err
		}
		s := &IfStmt{Cond: cond, Reason: reason, Then: then, L: t.Line}
		if stop == KOtherwise {
			elseBody, stop2, err := p.block()
			if err != nil {
				return nil, err
			}
			if stop2 != KDone {
				return nil, fmt.Errorf("line %d: otherwise has no done", t.Line)
			}
			s.Else = elseBody
		}
		return s, nil

	case KWhile:
		p.take()
		cond, err := p.expr()
		if err != nil {
			return nil, err
		}
		reason, err := p.because()
		if err != nil {
			return nil, err
		}
		if err := p.endOfLine(); err != nil {
			return nil, err
		}
		body, _, err := p.block()
		if err != nil {
			return nil, err
		}
		return &WhileStmt{Cond: cond, Reason: reason, Body: body, L: t.Line}, nil

	case KTo:
		return nil, fmt.Errorf("line %d: to starts a function — put it at the top of the file", t.Line)
	}

	// anything else that is a value is a statement on its own: a call, a host call, a number
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &ExprStmt{V: e, L: t.Line}, nil
}

/* ---------- expressions ---------- */

func (p *parser) expr() (Expr, error) { return p.or() }

func (p *parser) or() (Expr, error) {
	left, err := p.and()
	if err != nil {
		return nil, err
	}
	for p.at(KOr) {
		op := p.take()
		right, err := p.and()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op.Kind, X: left, Y: right, L: op.Line}
	}
	return left, nil
}

func (p *parser) and() (Expr, error) {
	left, err := p.cmp()
	if err != nil {
		return nil, err
	}
	for p.at(KAnd) {
		op := p.take()
		right, err := p.cmp()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op.Kind, X: left, Y: right, L: op.Line}
	}
	return left, nil
}

func (p *parser) cmp() (Expr, error) {
	left, err := p.add()
	if err != nil {
		return nil, err
	}
	if p.at(KIs) {
		op := p.take()
		kind := KCmpIs
		negate := false
		if p.at(KNot) {
			p.take()
			negate = true
		}
		if p.at(KUnder) {
			p.take()
			kind = KCmpLt
		} else if p.at(KOver) {
			p.take()
			kind = KCmpGt
		}
		right, err := p.add()
		if err != nil {
			return nil, err
		}
		cmp := Expr(&Binary{Op: kind, X: left, Y: right, L: op.Line})
		if negate {
			return &Unary{Op: KNot, X: cmp, L: op.Line}, nil
		}
		return cmp, nil
	}
	return left, nil
}

func (p *parser) add() (Expr, error) {
	left, err := p.mul()
	if err != nil {
		return nil, err
	}
	for p.at(KPlus) || p.at(KMinus) {
		op := p.take()
		right, err := p.mul()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op.Kind, X: left, Y: right, L: op.Line}
	}
	return left, nil
}

func (p *parser) mul() (Expr, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	for p.at(KTimes) || p.at(KOver) || p.at(KMod) {
		op := p.take()
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op.Kind, X: left, Y: right, L: op.Line}
	}
	return left, nil
}

func (p *parser) unary() (Expr, error) {
	if p.at(KNot) {
		t := p.take()
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &Unary{Op: KNot, X: x, L: t.Line}, nil
	}
	if p.at(KMinus) {
		t := p.take()
		x, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &Unary{Op: KMinus, X: x, L: t.Line}, nil
	}
	return p.postfix()
}

func (p *parser) postfix() (Expr, error) {
	x, err := p.primary()
	if err != nil {
		return nil, err
	}
	for p.at(KAt) {
		t := p.take()
		idx, err := p.primary()
		if err != nil {
			return nil, err
		}
		x = &Index{X: x, I: idx, L: t.Line}
	}
	return x, nil
}

func (p *parser) primary() (Expr, error) {
	t := p.peek()
	switch t.Kind {
	case TNumber:
		p.take()
		return &NumLit{V: t.Num, L: t.Line}, nil
	case TString:
		p.take()
		return &StrLit{V: t.Text, L: t.Line}, nil
	case KTrue:
		p.take()
		return &BoolLit{V: true, L: t.Line}, nil
	case KFalse:
		p.take()
		return &BoolLit{V: false, L: t.Line}, nil
	case KNothing:
		p.take()
		return &NoneLit{L: t.Line}, nil
	case TokKind('('):
		p.take()
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.want(TokKind(')'), ")"); err != nil {
			return nil, err
		}
		return e, nil
	case KList:
		p.take()
		if _, err := p.want(KOf, "of after list"); err != nil {
			return nil, err
		}
		lit := &ListLit{L: t.Line}
		for {
			e, err := p.expr()
			if err != nil {
				return nil, err
			}
			lit.Items = append(lit.Items, e)
			if !p.at(TokKind(',')) {
				break
			}
			p.take()
		}
		return lit, nil
	case KSize:
		p.take()
		if _, err := p.want(KOf, "of after size"); err != nil {
			return nil, err
		}
		x, err := p.postfix()
		if err != nil {
			return nil, err
		}
		return &SizeOf{X: x, L: t.Line}, nil
	case KJoin:
		p.take()
		a, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.want(KWith, "with"); err != nil {
			return nil, err
		}
		b, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &Join{A: a, B: b, L: t.Line}, nil
	case KHost:
		p.take()
		name, err := p.primary()
		if err != nil {
			return nil, err
		}
		hc := &HostCall{Name: name, L: t.Line}
		if p.at(KWith) {
			p.take()
			for {
				a, err := p.expr()
				if err != nil {
					return nil, err
				}
				hc.Args = append(hc.Args, a)
				if !p.at(TokKind(',')) {
					break
				}
				p.take()
			}
		}
		return hc, nil
	case TName:
		p.take()
		if p.at(KOf) {
			p.take()
			call := &Call{Name: t.Text, L: t.Line}
			for {
				a, err := p.unary()
				if err != nil {
					return nil, err
				}
				call.Args = append(call.Args, a)
				if !p.at(TokKind(',')) {
					break
				}
				p.take()
			}
			return call, nil
		}
		return &NameRef{Name: t.Text, L: t.Line}, nil
	}
	return nil, fmt.Errorf("line %d: %s cannot be used here — I wanted a value", t.Line, t)
}
