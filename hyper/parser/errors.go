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
	tok   *hyper.Token
	where string
}

func (e UnexpectedError) Error() string {
	return fmt.Sprintf(
		"unexpected token %q at line %d, column %d on %s",
		e.tok.Token,
		e.tok.Line,
		e.tok.Column,
		e.where,
	)
}

func (e UnexpectedError) Token() hyper.Token {
	return *e.tok
}

func NewUnexpectedError(tok *hyper.Token, where string) *UnexpectedError {
	return &UnexpectedError{
		tok:   tok,
		where: where,
	}
}

var errWrongExpectation = errors.New("wrong expectation")
