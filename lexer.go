package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Lex turns source into tokens. A comment starts with "psst" and runs to the end of the line.
func Lex(src string) ([]Token, error) {
	var out []Token
	line := 1
	i := 0
	n := len(src)

	for i < n {
		c := src[i]

		// spaces (not newlines)
		if c == ' ' || c == '\t' || c == '\r' {
			i++
			continue
		}
		if c == '\n' {
			out = append(out, Token{Kind: TNewline, Line: line})
			line++
			i++
			continue
		}
		// comment: psst ...
		if strings.HasPrefix(src[i:], "psst") && (i+4 >= n || !isNameByte(src[i+4])) {
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		// string
		if c == '"' {
			start := line
			i++
			var b strings.Builder
			closed := false
			for i < n {
				ch := src[i]
				if ch == '"' {
					i++
					closed = true
					break
				}
				if ch == '\n' {
					return nil, fmt.Errorf("line %d: the string is not closed before the end of the line", start)
				}
				if ch == '\\' {
					if i+1 >= n {
						break
					}
					switch src[i+1] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					case '\\':
						b.WriteByte('\\')
					case '"':
						b.WriteByte('"')
					default:
						return nil, fmt.Errorf("line %d: \\%c is not an escape I know (try \\n \\t \\\\ \\\")", line, src[i+1])
					}
					i += 2
					continue
				}
				b.WriteByte(ch)
				i++
			}
			if !closed {
				return nil, fmt.Errorf("line %d: the string is not closed", start)
			}
			out = append(out, Token{Kind: TString, Text: b.String(), Line: start})
			continue
		}
		// number
		if c >= '0' && c <= '9' {
			start := i
			for i < n && ((src[i] >= '0' && src[i] <= '9') || src[i] == '.') {
				i++
			}
			text := src[start:i]
			v, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: %q is not a number", line, text)
			}
			out = append(out, Token{Kind: TNumber, Text: text, Num: v, Line: line})
			continue
		}
		// name or keyword
		if isNameStart(c) {
			start := i
			for i < n && isNameByte(src[i]) {
				i++
			}
			text := src[start:i]
			if k, ok := keywords[text]; ok {
				out = append(out, Token{Kind: k, Text: text, Line: line})
			} else {
				out = append(out, Token{Kind: TName, Text: text, Line: line})
			}
			continue
		}
		// punctuation
		switch c {
		case '-':
			out = append(out, Token{Kind: KMinus, Text: "-", Line: line})
			i++
			continue
		case ',', '(', ')':
			out = append(out, Token{Kind: TokKind(int(c)), Text: string(c), Line: line})
			i++
			continue
		}
		return nil, fmt.Errorf("line %d: I do not know the character %q", line, string(c))
	}

	out = append(out, Token{Kind: TEOF, Line: line})
	return out, nil
}

func isNameStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isNameByte(c byte) bool {
	return isNameStart(c) || (c >= '0' && c <= '9')
}
