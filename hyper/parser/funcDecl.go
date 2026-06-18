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
	if s.f.Identifier == nil { // WORKAROUND
		s.f.Identifier = &hyper.Identifier{
			Fullname: p.tok(1).Token,
		}
		s.f.Returns = []statements.VariableDeclaration{
			{
				StatementType: hyper.VariableDeclarationStatement,
				Typename: hyper.Typename{
					Name: hyper.Identifier{
						Fullname: p.tok(0).Token,
					},
				},
			},
		}
	}

	tok := p.peek()
	if tok == nil {
		return false
	}
	switch tok.Type {
	case hyper.TokenIdentifier:
		p.states.MustPop()

		return true
	}
	if tok.Token == "(" {
		if s.f.Params != nil {
			p.error(NewUnexpectedError(tok))

			return true
		}
		p.pushState(&prototypeState{functionParams: s.f})
		p.eat()

		return true
	} else if tok.Token == "{" {
		if s.f.Body != nil {
			p.error(NewUnexpectedError(tok))

			return true
		}
		p.pushState(&blockState{statements: &s.f.Body})
		p.eat()

		return true
	} else if tok.IsStatementBreaker() {
		p.states.MustPop()
		p.eat()

		return true
	}

	p.error(NewUnexpectedError(tok))

	return true
}
