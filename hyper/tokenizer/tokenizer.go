package tokenizer

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/eosproject/xxc/hyper"
)

var keywords = []string{
	"class",
	"const",
	"copyable",
	"extension",
	"for",
	"if",
	"import",
	"interface",
	"namespace",
	"noexcept",
	"package",
	"private",
	"protected",
	"public",
	"throw",
}

var wordTokenOperators = []string{
	"and",
	"or",
	"xor",
	"not",
}

var threeSymTokenOperators = []string{
	"<<=",
	">>=",
	"...",
}

var twoSymTokenOperators = []string{
	"<<",
	">>",
	"!=",
	"<=",
	">=",
	"==",
	"+=",
	"-=",
	"*=",
	"/=",
	"^=",
	"|=",
	"&=",
	"%=",
	"++",
	"--",
	"::",
	"[[",
	"]]",
	"&&",
	"||",
}
var operators = []string{
	"<",
	">",
	"!",
	"=",
	"+",
	"-",
	"*",
	"/",
	"~",
	"@",
	"?",
	":",
	";",
	"&",
	"|",
	"^",
	"[",
	"]",
	"(",
	")",
	"{",
	"}",
	",",
	".",
	"%",
}

const supportedOpSymbols = `!@~%^&*()-+=:;<>[]{}/.,|?`

type TokenizerError struct {
	Token hyper.Token
	Msg   string
}

func NewTokenizerError(tok hyper.Token) *TokenizerError {
	return &TokenizerError{
		Token: tok,
		Msg:   "unexpected token",
	}
}

func (t TokenizerError) GetToken() hyper.Token {
	return t.Token
}
func (t TokenizerError) BareMsg() string {
	return t.Msg
}

func (p TokenizerError) Error() string {
	return fmt.Sprintf("%s \"%s\" at %d:%d", p.Msg, p.Token.Token, p.Token.Line, p.Token.Column)
}

type Tokenizer struct {
	lastType  hyper.TokenType
	remainder string

	line, lastLine, column, lastColumn int

	instring rune

	commentedOut     int
	lineTokenComment bool

	lastSym rune

	accumulator *hyper.Token

	errors []*TokenizerError

	collector []hyper.Token
}

func NewTokenizer() *Tokenizer {
	return &Tokenizer{
		line: 1,
	}
}

func (t *Tokenizer) closeUnfinished(appendix []rune) (tk hyper.Token) {
	tkt := t.remainder
	t.remainder = ""
	if len(appendix) > 0 {
		tkt += string(appendix)
	}

	tk = hyper.Token{
		Token:  tkt,
		Type:   t.lastType,
		Line:   t.lastLine,
		Column: t.lastColumn,
	}
	t.lastType = hyper.TokenUnknown

	return tk
}

func (t *Tokenizer) firstPhaseTokenize(code []rune) (tokens []hyper.Token) {
	offset := 0
	for i, v := range code {
		if t.instring != 0 {
			if t.lastSym != '\\' && v == t.instring {
				tokens = append(tokens, t.closeUnfinished(code[offset:i]))
				offset = i + 1
				t.lastLine = t.line
				t.lastColumn = t.column + 1
				t.instring = 0
			}
		} else if v == '*' && t.lastSym == '/' {
			t.lastType = hyper.TokenComment
			offset = i + 1
			t.lastLine = t.line
			t.lastColumn = t.column + 1
			t.commentedOut++
		} else if t.commentedOut > 0 {
			if v == '/' && t.lastSym == '*' {
				t.commentedOut--
				if t.commentedOut == 0 {
					tokens = append(tokens, t.closeUnfinished(code[offset:max(offset, i-1)]))
				}
			}
		} else if v == '/' && t.lastSym == '/' {
			t.lastType = hyper.TokenComment
			offset = i + 1
			t.lastLine = t.line
			t.lastColumn = t.column + 1
			t.lineTokenComment = true
		} else if t.lineTokenComment {
			if v == '\n' {
				tokens = append(tokens, t.closeUnfinished(code[offset:i]))
				offset = i + 1
				t.lastLine = t.line
				t.lastColumn = t.column + 1
				t.lineTokenComment = false
			}
		} else if v == '"' || v == '\'' || v == '`' {
			if t.lastType != hyper.TokenUnknown {
				tokens = append(tokens, t.closeUnfinished(code[offset:i]))
			}
			t.lastType = hyper.TokenStringLiteral
			offset = i + 1
			t.lastLine = t.line
			t.lastColumn = t.column + 1
			t.instring = v
		} else if v == ' ' || v == '\t' || v == '\n' {
			if offset != i {
				tokens = append(tokens, t.closeUnfinished(code[offset:i]))
			}
			offset = i + 1
			t.lastLine = t.line
			t.lastColumn = t.column + 1
		} else if l := unicode.ToLower(v); l >= 'a' && l <= 'z' || l == '_' {
			if t.lastType != hyper.TokenNumber && t.lastType != hyper.TokenIdentifier {
				if t.lastType != hyper.TokenUnknown {
					tokens = append(tokens, t.closeUnfinished(code[offset:i]))
				}
				t.lastType = hyper.TokenIdentifier
				offset = i
				t.lastLine = t.line
				t.lastColumn = t.column
			}

		} else if v >= '0' && v <= '9' {
			if t.lastType != hyper.TokenNumber && t.lastType != hyper.TokenIdentifier {
				if t.lastType != hyper.TokenUnknown {
					tokens = append(tokens, t.closeUnfinished(code[offset:i]))
				}
				t.lastType = hyper.TokenNumber
				offset = i
				t.lastLine = t.line
				t.lastColumn = t.column
			}
		} else if strings.Contains(supportedOpSymbols, string(v)) {
			if t.lastType != hyper.TokenOperator {
				if t.lastType != hyper.TokenUnknown {
					tokens = append(tokens, t.closeUnfinished(code[offset:i]))
				}
				t.lastType = hyper.TokenOperator
				offset = i
				t.lastLine = t.line
				t.lastColumn = t.column
			}
		} else {
			t.errors = append(t.errors, &TokenizerError{
				Msg: "unexpected symbol",
				Token: hyper.Token{
					Token:  string(code[i]),
					Type:   hyper.TokenUnknown,
					Line:   t.line,
					Column: t.column,
				},
			})
		}

		if v == '\n' {
			t.line++
			t.column = 0
		} else {
			t.column++
		}

		t.lastSym = v
	}
	if offset < len(code) {
		t.remainder = string(code[offset:])
	} else {
		t.remainder = ""
	}

	return tokens
}

var (
	opseq = [][]string{nil, operators, twoSymTokenOperators, threeSymTokenOperators}
)

func (t *Tokenizer) operatorFraction(incoming hyper.Token) (result []hyper.Token) {
	for len(incoming.Token) > 0 {
		found := false
		for i := 3; i > 0; i-- {
			if len(incoming.Token) >= i && slices.Contains(opseq[i], incoming.Token[:i]) {
				result = append(result, hyper.Token{Token: incoming.Token[:i], Type: hyper.TokenOperator, Line: incoming.Line, Column: incoming.Column})
				incoming.Token = incoming.Token[i:]
				incoming.Column += i

				found = true
				break
			}
		}
		if !found {
			t.errors = append(t.errors, &TokenizerError{
				Token: incoming,
				Msg:   "unknown operator",
			})
		}
	}

	return result
}

func (t *Tokenizer) parseEscaping(v hyper.Token) hyper.Token {
	var builder strings.Builder
	escaped := false
	line := v.Line
	column := v.Column
	for _, vt := range v.Token {
		if escaped {
			switch vt {
			case 'n':
				_, _ = builder.WriteRune('\n')
			case '0':
				_, _ = builder.WriteRune(0)
			case 't':
				_, _ = builder.WriteRune('\t')
			case '"':
				_, _ = builder.WriteRune('"')
			case '\'':
				_, _ = builder.WriteRune('\'')
			case '`':
				_, _ = builder.WriteRune('`')
			case 'r':
				_, _ = builder.WriteRune('\r')
			case 'b':
				_, _ = builder.WriteRune('\b')
			case 'a':
				_, _ = builder.WriteRune('\a')
			case 'v':
				_, _ = builder.WriteRune('\v')
			case '\\':
				_, _ = builder.WriteRune('\\')
			case '\n':
				_, _ = builder.WriteRune('\n')
			default:
				t.errors = append(t.errors, &TokenizerError{
					Msg: "invalid escaping sequence",
					Token: hyper.Token{
						Token:  string(vt),
						Type:   hyper.TokenStringLiteral,
						Line:   line,
						Column: column,
					},
				})
			}
			escaped = false
		} else if vt == '\\' {
			escaped = true
		} else {
			_, _ = builder.WriteRune(vt)
		}

		if vt == '\n' {
			line++
			column = 0
		} else {
			column++
		}
	}
	v.Token = builder.String()

	return v
}

// keywordize, merging and splitting op sequences, slicing number literals, escaping sequences etc
func (t *Tokenizer) secondPhaseTokenize(tokens []hyper.Token) (result []hyper.Token) {
	for _, v := range tokens {
		switch v.Type {
		case hyper.TokenOperator:
			if t.accumulator != nil {
				if v.Token == "." && t.accumulator.Type == hyper.TokenNumber {
					t.accumulator.Token += v.Token

					continue
				} else if (v.Token == "::" || v.Token == ".") && t.accumulator.Type == hyper.TokenIdentifier {
					t.accumulator.Token += v.Token

					continue
				} else {
					result = append(result, *t.accumulator)
				}
			}

			ops := t.operatorFraction(v)
			if len(ops) > 1 {
				result = append(result, ops[:len(ops)-1]...)
			}
			if len(ops) > 0 {
				last := ops[len(ops)-1]
				t.accumulator = &last
			}
		case hyper.TokenStringLiteral:
			v := t.parseEscaping(v)
			if t.accumulator != nil {
				if t.accumulator.Type == hyper.TokenStringLiteral {
					t.accumulator.Token += v.Token
				} else {
					result = append(result, *t.accumulator)
					t.accumulator = &v
				}
			} else {
				t.accumulator = &v
			}
		case hyper.TokenNumber:
			if t.accumulator != nil {
				if t.accumulator.Token == "." || t.accumulator.Type == hyper.TokenNumber {
					t.accumulator.Type = hyper.TokenNumber
					t.accumulator.Token += v.Token
				} else {
					result = append(result, *t.accumulator)
					t.accumulator = &v
				}
			} else {
				t.accumulator = &v
			}
		case hyper.TokenIdentifier:
			if slices.Contains(wordTokenOperators, v.Token) {
				v.Type = hyper.TokenOperator
			}
			if slices.Contains(keywords, v.Token) {
				v.Type = hyper.TokenKeyword
			}
			if t.accumulator != nil {
				if strings.HasSuffix(t.accumulator.Token, "::") || t.accumulator.Token[len(t.accumulator.Token)-1] == '.' {
					t.accumulator.Token += v.Token
				} else {
					result = append(result, *t.accumulator)
					t.accumulator = &v
				}
			} else {
				t.accumulator = &v
			}
		default:
			if t.accumulator != nil {
				result = append(result, *t.accumulator)
				t.accumulator = nil
			}
			result = append(result, v)
		}
	}
	return result
}

func (t *Tokenizer) Tokenize(code string) []hyper.Token {
	tokens := t.firstPhaseTokenize([]rune(code))
	lastToken := t.closeUnfinished(nil)
	if lastToken.Type != hyper.TokenUnknown {
		tokens = append(tokens, lastToken)
	}

	tokens = t.secondPhaseTokenize(tokens)
	if t.accumulator != nil {
		tokens = append(tokens, *t.accumulator)
	}

	return tokens
}

func (t *Tokenizer) Load() []hyper.Token {
	return t.collector
}

func (t *Tokenizer) Write(data []byte) (int, error) {
	t.collector = append(t.collector, t.Tokenize(string(data))...)

	return len(data), nil
}

func (t *Tokenizer) GetErrors() []*TokenizerError {
	return t.errors
}
