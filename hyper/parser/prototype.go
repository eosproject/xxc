package parser

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
)

type prototypeState struct {
	functionParams *[]statements.VariableDeclaration
	invocationArgs *[]hyper.Statement
}

func (s *prototypeState) Resolve(p *Parser) bool {
	tok := p.eat()
	if tok == nil {
		return false
	}
	if tok.Token == ")" {
		p.states.MustPop()

		return true
	}

	switch {
	case s.functionParams != nil:
		if !s.resolveVarDecl(tok, p) {
			return false
		}
	case s.invocationArgs != nil:
		p.back(1)
		p.pushState(&expressionState{
			emissionFunc: func(stmt hyper.Statement) {
				*s.invocationArgs = append(*s.invocationArgs, stmt)
			},
		})

		return true
	}

	if tok.Token == ")" {
		p.states.MustPop()
	}

	return true
}

func (s *prototypeState) resolveVarDecl(tok *hyper.Token, p *Parser) bool {
	decl := statements.VariableDeclaration{
		StatementType: hyper.VariableDeclarationStatement,
	}
	if tok.Type != hyper.TokenIdentifier {
		// here may be variadics
		p.error(NewUnexpectedError(tok, "prototype typename"))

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
		p.error(NewUnexpectedError(tok, "prototype"))

		return true
	}

	*s.functionParams = append(*s.functionParams, decl)

	return true
}
