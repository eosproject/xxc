package parser

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
)

type blockState struct {
	root bool

	statements *[]hyper.Statement
	unfinished hyper.Statement
}

func (s *blockState) emit(statement hyper.Statement) {
	*s.statements = append(*s.statements, statement)
}

func (s *blockState) Resolve(p *Parser) bool {
	tok := p.eat()
	if tok == nil {
		return false
	}
	if tok.IsStatementBreaker() {
		return true
	}

	if tok.Token == "}" && !s.root {
		p.states.MustPop()

		return true
	}

	switch tok.Type {
	case hyper.TokenEOF:
		return false
	case hyper.TokenKeyword:
		p.back(1)
		return s.resolveKeywordFirst(p)
	case hyper.TokenIdentifier:
		return s.resolveIdentifierFirst(p)
	case hyper.TokenOperator, hyper.TokenNumber, hyper.TokenStringLiteral:
		p.back(1)
		return s.resolveOperatorFirst(p)
	}

	p.error(NewUnexpectedError(tok, "block"))

	return true
}

func (s *blockState) resolveIdentifierFirst(p *Parser) bool {
	tok := p.eat()
	if tok == nil {
		return false
	}
	switch tok.Type {
	case hyper.TokenIdentifier:
		return s.resolveDeclaration(p)
	// case hyper.TokenKeyword:
	// 	// idk
	case hyper.TokenOperator:
		p.back(2)
		p.pushState(&expressionState{
			emissionFunc: s.emit,
		})

		return true
		// 	return p.resolveExpression()
	}

	p.error(NewUnexpectedError(tok, "after identifier"))

	return true
}

func (s *blockState) resolveDeclaration(p *Parser) bool {
	tok := p.peek()
	if tok == nil {
		return false
	}
	switch tok.Type {
	// case hyper.TokenIdentifier:
	// 	return p.resolveDeclaration()
	// case hyper.TokenKeyword:
	// 	// idk
	}

	if tok.Token == "(" {
		funcDecl := &statements.FunctionDeclaration{
			StatementType: hyper.FunctionDeclarationStatement,
		}

		fds := &functionDeclarationState{f: funcDecl}

		p.back(2)
		p.pushState(fds)
		s.emit(funcDecl)

		return true
	}

	p.error(NewUnexpectedError(tok, "declaration"))

	return true
}

func (s *blockState) resolveKeywordFirst(p *Parser) bool {
	switch tok := p.eat(); tok.Token {
	case "package", "import":
		if !s.root {
			p.error(NewUnexpectedError(tok, "non-root block"))

			return true
		}
		return s.resolvePackageControl(p, tok)
	default:
		p.error(NewUnexpectedError(tok, "block"))
	}

	return true
}

func (s *blockState) resolveOperatorFirst(p *Parser) bool {
	// now only expressions are supported
	p.pushState(&expressionState{
		emissionFunc: s.emit,
	})

	return true
}

// func (s *blockState) resolveExpression() bool {

// }

func (s *blockState) resolvePackageControl(p *Parser, firstTok *hyper.Token) bool {
	ctl := &statements.PackageControl{
		StatementType: hyper.PackageControlStatement,
		ControlType:   statements.PackageControlType(firstTok.Token),
	}
	idExpected := true

	for tok := p.eat(); tok != nil; tok = p.eat() {
		if tok.IsStatementBreaker() {
			s.emit(ctl)

			return true
		}
		if idExpected {
			if tok.Type != hyper.TokenIdentifier {
				p.error(NewUnexpectedError(tok, "package control"))

				return true
			}
			ctl.PkgPath += tok.Token
		} else {
			if tok.Token != "." {
				s.emit(ctl)
				p.back(1)

				return true
			}
			ctl.PkgPath += "."
		}

		idExpected = !idExpected
	}

	return false
}
