package main

import "fmt"

type TokKind int

const (
	TEOF TokKind = iota
	TNewline
	TNumber
	TString
	TName

	// keywords
	KMake
	KBe
	KSet
	KTo
	KSay
	KIf
	KOtherwise
	KWhile
	KDone
	KGive
	KBail
	KPush
	KList
	KOf
	KAt
	KSize
	KJoin
	KWith
	KAnd
	KOr
	KNot
	KIs
	KUnder
	KOver
	KPlus
	KMinus
	KTimes
	KMod
	KTrue
	KFalse
	KNothing
	KHost
	KShow
	KBecause
	KWhy
	KRemember
	KRewind
)

// comparison kinds used by the parser (they share words with other tokens)
const (
	KCmpIs TokKind = 1000 + iota
	KCmpLt
	KCmpGt
)

var keywords = map[string]TokKind{
	"make": KMake, "be": KBe, "set": KSet, "to": KTo, "say": KSay,
	"if": KIf, "otherwise": KOtherwise, "while": KWhile, "done": KDone,
	"give": KGive, "bail": KBail, "push": KPush, "list": KList,
	"of": KOf, "at": KAt, "size": KSize, "join": KJoin, "with": KWith,
	"and": KAnd, "or": KOr, "not": KNot, "is": KIs, "under": KUnder,
	"over": KOver, "plus": KPlus, "minus": KMinus, "times": KTimes,
	"mod": KMod, "true": KTrue, "false": KFalse, "nothing": KNothing,
	"host": KHost, "show": KShow, "because": KBecause, "why": KWhy, "remember": KRemember, "rewind": KRewind,
}

var keywordText = map[TokKind]string{
	KMake: "make", KBe: "be", KSet: "set", KTo: "to", KSay: "say",
	KIf: "if", KOtherwise: "otherwise", KWhile: "while", KDone: "done",
	KGive: "give", KBail: "bail", KPush: "push", KList: "list",
	KOf: "of", KAt: "at", KSize: "size", KJoin: "join", KWith: "with",
	KAnd: "and", KOr: "or", KNot: "not", KIs: "is", KUnder: "under",
	KOver: "over", KPlus: "plus", KMinus: "minus", KTimes: "times",
	KMod: "mod", KTrue: "true", KFalse: "false", KNothing: "nothing",
	KHost: "host", KShow: "show", KBecause: "because", KWhy: "why", KRemember: "remember", KRewind: "rewind",
}

type Token struct {
	Kind TokKind
	Text string
	Num  float64
	Line int
}

func (t Token) String() string {
	switch t.Kind {
	case TEOF:
		return "end of file"
	case TNewline:
		return "end of line"
	case TNumber:
		return fmt.Sprintf("number %s", t.Text)
	case TString:
		return fmt.Sprintf("string %q", t.Text)
	case TName:
		return fmt.Sprintf("name %q", t.Text)
	default:
		return fmt.Sprintf("%q", keywordText[t.Kind])
	}
}
