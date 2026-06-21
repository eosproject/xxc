package parser

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
)

type functionDeclarationState struct {
	f *statements.FunctionDeclaration
}

func (s *prototypeState) Emit(stmts []hyper.Statement) {
	panic(errWrongExpectation)
}

func (s *functionDeclarationState) Resolve(p *Parser) bool {
	var tok *hyper.Token
	for tok = p.eat(); tok != nil && tok.Type == hyper.TokenIdentifier; tok = p.eat() {
		if s.f.Returns == nil {
			s.f.Returns = []statements.VariableDeclaration{
				{
					StatementType: hyper.VariableDeclarationStatement,
					Typename:      hyper.Typename{Name: hyper.Identifier{Fullname: tok.Token}},
				},
			}
		} else if s.f.Identifier == nil {
			s.f.Identifier = &hyper.Identifier{
				Fullname: tok.Token,
			}
		} else {
			p.back(1)
			p.states.MustPop()

			return true
		}
	}
	if tok == nil {
		return false
	}

	if tok.Token == "(" {
		if s.f.Params != nil {
			p.error(NewUnexpectedError(tok, "after params"))

			return true
		}
		p.pushState(&prototypeState{functionParams: &s.f.Params})

		return true
	} else if tok.Token == "{" {
		if s.f.Body != nil {
			p.error(NewUnexpectedError(tok, "after body"))

			return true
		}
		p.pushState(&blockState{statements: &s.f.Body})

		return true
	} else if tok.IsStatementBreaker() {
		p.states.MustPop()

		return true
	}

	p.error(NewUnexpectedError(tok, "function declaration"))

	return true
}
