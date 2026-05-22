package parser

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
)

type prototypeState struct {
	functionParams *statements.FunctionDeclaration
}

func (s *prototypeState) scope() scope {
	return scopePrototype
}

func (s *prototypeState) emit(statement hyper.Statement) {
	varDecl, ok := statement.(statements.VariableDeclaration)
	if !ok {
		panic(errWrongExpectation)
	}

	switch {
	case s.functionParams != nil:
		s.functionParams.Params = append(s.functionParams.Params, varDecl)
	}
}

func (p *Parser) resolvePrototype() bool {
	tok := p.eat()
	if tok == nil {
		return false
	}
	if tok.Token == ")" {
		p.states.MustPop()

		return true
	}

	decl := statements.VariableDeclaration{
		StatementType: hyper.VariableDeclarationStatement,
	}
	if tok.Type != hyper.TokenIdentifier {
		// here may be variadics
		p.error(NewUnexpectedError(tok))

		return true
	}
	decl.Typename = hyper.Typename{
		Name: hyper.Identifier{
			Fullname: tok.Token,
		},
	}

	tok = p.eat()
	if tok == nil {
		return false
	}
	if tok.Type == hyper.TokenIdentifier {
		decl.Identifier = &hyper.Identifier{
			Fullname: tok.Token,
		}
		tok = p.eat()
		if tok == nil {
			return false
		}
	}

	if tok.Token != "," && tok.Token != ")" {
		p.error(NewUnexpectedError(tok))

		return true
	}

	p.state().emit(decl)

	if tok.Token == ")" {
		p.states.MustPop()
	}

	return true
}
