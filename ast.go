package main

type Expr interface{ Line() int }

type NumLit struct {
	V float64
	L int
}
type StrLit struct {
	V string
	L int
}
type BoolLit struct {
	V bool
	L int
}
type NoneLit struct{ L int }
type NameRef struct {
	Name string
	L    int
}
type Unary struct {
	Op TokKind
	X  Expr
	L  int
}
type Binary struct {
	Op   TokKind
	X, Y Expr
	L    int
}
type Call struct {
	Name string
	Args []Expr
	L    int
}
type ListLit struct {
	Items []Expr
	L     int
}
type Index struct {
	X, I Expr
	L    int
}
type SizeOf struct {
	X Expr
	L int
}
type Join struct {
	A, B Expr
	L    int
}
type HostCall struct {
	Name Expr
	Args []Expr
	L    int
}

func (e *NumLit) Line() int   { return e.L }
func (e *StrLit) Line() int   { return e.L }
func (e *BoolLit) Line() int  { return e.L }
func (e *NoneLit) Line() int  { return e.L }
func (e *NameRef) Line() int  { return e.L }
func (e *Unary) Line() int    { return e.L }
func (e *Binary) Line() int   { return e.L }
func (e *Call) Line() int     { return e.L }
func (e *ListLit) Line() int  { return e.L }
func (e *Index) Line() int    { return e.L }
func (e *SizeOf) Line() int   { return e.L }
func (e *Join) Line() int     { return e.L }
func (e *HostCall) Line() int { return e.L }

type Stmt interface{ Line() int }

type MakeStmt struct {
	Name string
	V    Expr
	L    int
}
type SetStmt struct {
	Name string
	V    Expr
	L    int
}
type SayStmt struct {
	V Expr
	L int
}
type IfStmt struct {
	Cond   Expr
	Reason string
	Then   []Stmt
	Else   []Stmt
	L      int
}
type WhileStmt struct {
	Cond   Expr
	Reason string
	Body   []Stmt
	L      int
}
type FuncDecl struct {
	Name   string
	Params []string
	Body   []Stmt
	L      int
}
type GiveStmt struct {
	V Expr
	L int
}
type BailStmt struct{ L int }
type ShowStmt struct {
	V Expr
	L int
}
type WhyStmt struct{ L int }
type RememberStmt struct{ L int }
type RewindStmt struct{ L int }

type ExprStmt struct {
	V Expr
	L int
}

type SetAtStmt struct {
	Name string
	I    Expr
	V    Expr
	L    int
}
type PushStmt struct {
	V      Expr
	Target string
	L      int
}

func (s *MakeStmt) Line() int  { return s.L }
func (s *SetStmt) Line() int   { return s.L }
func (s *SayStmt) Line() int   { return s.L }
func (s *IfStmt) Line() int    { return s.L }
func (s *WhileStmt) Line() int { return s.L }
func (s *FuncDecl) Line() int  { return s.L }
func (s *GiveStmt) Line() int  { return s.L }
func (s *BailStmt) Line() int  { return s.L }
func (s *ShowStmt) Line() int  { return s.L }
func (s *SetAtStmt) Line() int { return s.L }
func (s *ExprStmt) Line() int  { return s.L }
func (s *WhyStmt) Line() int     { return s.L }
func (s *RememberStmt) Line() int { return s.L }
func (s *RewindStmt) Line() int   { return s.L }
func (s *PushStmt) Line() int  { return s.L }

// Program is a whole file.
type Program struct {
	Funcs []*FuncDecl
	Main  []Stmt
}
