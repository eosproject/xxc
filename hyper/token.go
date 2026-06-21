package hyper

import (
	"fmt"
	"slices"
)

type TokenType int

const (
	TokenComment       TokenType = -1
	TokenUnknown       TokenType = 0
	TokenKeyword       TokenType = 1
	TokenIdentifier    TokenType = 2
	TokenStringLiteral TokenType = 3
	TokenNumber        TokenType = 4
	TokenOperator      TokenType = 5
	TokenEOF           TokenType = 6
)

func (t TokenType) MarshalJSON() (res []byte, err error) {
	switch t {
	case TokenComment:
		return []byte("\"comment\""), nil
	case TokenUnknown:
		return []byte("\"unknown\""), nil
	case TokenKeyword:
		return []byte("\"keyword\""), nil
	case TokenIdentifier:
		return []byte("\"identifier\""), nil
	case TokenStringLiteral:
		return []byte("\"string_literal\""), nil
	case TokenNumber:
		return []byte("\"number\""), nil
	case TokenOperator:
		return []byte("\"operator\""), nil
	}

	return nil, fmt.Errorf("unexpected token type: %d", t)
}

func (t *TokenType) UnmarshalJSON(data []byte) (err error) {
	switch string(data) {
	case "\"comment\"":
		*t = TokenComment
	case "\"unknown\"":
		*t = TokenUnknown
	case "\"keyword\"":
		*t = TokenKeyword
	case "\"identifier\"":
		*t = TokenIdentifier
	case "\"string_literal\"":
		*t = TokenStringLiteral
	case "\"number\"":
		*t = TokenNumber
	case "\"operator\"":
		*t = TokenOperator
	default:
		return fmt.Errorf("unknown token type: %s", data)
	}

	return nil
}

type Token struct {
	Token  string    `json:"token"`
	Type   TokenType `json:"type"`
	Line   int       `json:"line"`
	Column int       `json:"column"`
}

func (t Token) IsStatementBreaker() bool {
	return t.Type == TokenEOF || t.Token == ";"
}

var EOFToken = Token{
	Type: TokenEOF,
}

var binaryOperators = []string{
	"and",
	"or",
	"xor",
	"not",
	"<<",
	">>",
	"!=",
	"<=",
	">=",
	"==",
	// "+=",
	// "-=",
	// "*=",
	// "/=",
	// "^=",
	// "|=",
	// "&=",
	// "%=",
	// "++",
	// "--",
	// "::",
	// "[[",
	// "]]",
	"&&",
	"||",
	"<",
	">",
	// "!",
	// "=",
	"+",
	"-",
	"*",
	"/",
	"~",
	// "@",
	// "?",
	// ":",
	// ";",
	"&",
	"|",
	"^",
	// "[",
	// "]",
	// "(",
	// ")",
	// "{",
	// "}",
	// ",",
	// ".",
	"%",
}

func (t Token) IsBinaryOperation() bool {
	return slices.Contains(binaryOperators, t.Token)
}

func (t Token) IsBraceOpening() bool {
	return t.Token == "(" || t.Token == "["
}

func (t Token) IsBraceClosing() bool {
	return t.Token == ")" || t.Token == "]"
}
