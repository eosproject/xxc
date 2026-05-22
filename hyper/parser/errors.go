package parser

import (
	"errors"
	"fmt"

	"github.com/eosproject/xxc/hyper"
)

type ParserError interface {
	Token() hyper.Token
}

type UnexpectedError struct {
	tok *hyper.Token
}

func (e UnexpectedError) Error() string {
	return fmt.Sprintf(
		"unexpected token %q at line %d, column %d",
		e.tok.Token,
		e.tok.Line,
		e.tok.Column,
	)
}

func (e UnexpectedError) Token() hyper.Token {
	return *e.tok
}

func NewUnexpectedError(tok *hyper.Token) *UnexpectedError {
	return &UnexpectedError{
		tok: tok,
	}
}

var errWrongExpectation = errors.New("wrong expectation")
