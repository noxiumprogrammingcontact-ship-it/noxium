package main

import (
	"strings"
)

type TokKind int

const (
	TokEOF TokKind = iota
	TokIdent
	TokNumber
	TokString
	TokLParen
	TokRParen
	TokLBrace
	TokRBrace
	TokLBracket
	TokRBracket
	TokComma
	TokColon
	TokSemi
	TokDot
	TokEq
	TokEqEq
	TokBang
	TokBangEq
	TokLt
	TokLtEq
	TokGt
	TokGtEq
	TokPlus
	TokMinus
	TokStar
	TokSlash
	TokPercent
	TokArrow
	TokColonEq
	TokPlusEq
	TokMinusEq
	TokNewline
)

type Token struct {
	Kind      TokKind
	Text      string
	Line, Col int
}

func lex(src string) []Token {
	var out []Token
	line, col := 1, 1
	runes := []rune(src)
	i := 0
	for i < len(runes) {
		ch := runes[i]
		if ch == ' ' || ch == '\t' || ch == '\r' {
			i++
			col++
			continue
		}
		if ch == '\n' {
			out = append(out, Token{TokNewline, "\n", line, col})
			i++
			line++
			col = 1
			continue
		}
		if ch == '/' && i+1 < len(runes) && runes[i+1] == '/' {
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
			continue
		}
		if ch == '#' {
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
			continue
		}
		if ch == '"' {
			j := i + 1
			var b strings.Builder
			for j < len(runes) && runes[j] != '"' {
				if runes[j] == '\\' && j+1 < len(runes) {
					j++
					switch runes[j] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					case '\\':
						b.WriteByte('\\')
					case '"':
						b.WriteByte('"')
					case '{':
						b.WriteString("\\{")
					case '}':
						b.WriteString("\\}")
					default:
						b.WriteRune(runes[j])
					}
					j++
					continue
				}
				b.WriteRune(runes[j])
				j++
			}
			if j < len(runes) {
				j++
			}
			out = append(out, Token{TokString, b.String(), line, col})
			col += (j - i)
			i = j
			continue
		}
		if ch >= '0' && ch <= '9' {
			j := i
			for j < len(runes) && ((runes[j] >= '0' && runes[j] <= '9') || runes[j] == '.') {
				j++
			}
			out = append(out, Token{TokNumber, string(runes[i:j]), line, col})
			col += (j - i)
			i = j
			continue
		}
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' {
			j := i
			for j < len(runes) && ((runes[j] >= 'a' && runes[j] <= 'z') || (runes[j] >= 'A' && runes[j] <= 'Z') || (runes[j] >= '0' && runes[j] <= '9') || runes[j] == '_') {
				j++
			}
			out = append(out, Token{TokIdent, string(runes[i:j]), line, col})
			col += (j - i)
			i = j
			continue
		}
		two := ""
		if i+1 < len(runes) {
			two = string(runes[i : i+2])
		}
		switch two {
		case "==":
			out = append(out, Token{TokEqEq, two, line, col})
			i += 2
			col += 2
			continue
		case "!=":
			out = append(out, Token{TokBangEq, two, line, col})
			i += 2
			col += 2
			continue
		case "<=":
			out = append(out, Token{TokLtEq, two, line, col})
			i += 2
			col += 2
			continue
		case ">=":
			out = append(out, Token{TokGtEq, two, line, col})
			i += 2
			col += 2
			continue
		case "->":
			out = append(out, Token{TokArrow, two, line, col})
			i += 2
			col += 2
			continue
		case ":=":
			out = append(out, Token{TokColonEq, two, line, col})
			i += 2
			col += 2
			continue
		case "+=":
			out = append(out, Token{TokPlusEq, two, line, col})
			i += 2
			col += 2
			continue
		case "-=":
			out = append(out, Token{TokMinusEq, two, line, col})
			i += 2
			col += 2
			continue
		}
		switch ch {
		case '(':
			out = append(out, Token{TokLParen, "(", line, col})
		case ')':
			out = append(out, Token{TokRParen, ")", line, col})
		case '{':
			out = append(out, Token{TokLBrace, "{", line, col})
		case '}':
			out = append(out, Token{TokRBrace, "}", line, col})
		case '[':
			out = append(out, Token{TokLBracket, "[", line, col})
		case ']':
			out = append(out, Token{TokRBracket, "]", line, col})
		case ',':
			out = append(out, Token{TokComma, ",", line, col})
		case ':':
			out = append(out, Token{TokColon, ":", line, col})
		case ';':
			out = append(out, Token{TokSemi, ";", line, col})
		case '.':
			out = append(out, Token{TokDot, ".", line, col})
		case '=':
			out = append(out, Token{TokEq, "=", line, col})
		case '!':
			out = append(out, Token{TokBang, "!", line, col})
		case '<':
			out = append(out, Token{TokLt, "<", line, col})
		case '>':
			out = append(out, Token{TokGt, ">", line, col})
		case '+':
			out = append(out, Token{TokPlus, "+", line, col})
		case '-':
			out = append(out, Token{TokMinus, "-", line, col})
		case '*':
			out = append(out, Token{TokStar, "*", line, col})
		case '/':
			out = append(out, Token{TokSlash, "/", line, col})
		case '%':
			out = append(out, Token{TokPercent, "%", line, col})
		default:
			// skip unknown
		}
		i++
		col++
	}
	out = append(out, Token{TokEOF, "", line, col})
	return out
}
