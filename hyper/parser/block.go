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
	switch tok.Type {
	case hyper.TokenEOF:
		return false
	case hyper.TokenKeyword:
		return s.resolveKeywordFirst(p)
	case hyper.TokenIdentifier:
		return s.resolveIdentifierFirst(p)
	}

	if tok.Token == "}" && !s.root {
		p.states.MustPop()

		return true
	}

	p.error(NewUnexpectedError(p.tok(0)))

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
		// case hyper.TokenOperator:
		// 	return p.resolveExpression()
	}

	p.error(NewUnexpectedError(p.tok(0)))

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

		p.pushState(fds)
		s.emit(funcDecl)

		return fds.Resolve(p)
	}

	p.error(NewUnexpectedError(tok))

	return true
}

func (s *blockState) resolveKeywordFirst(p *Parser) bool {
	switch p.tok(0).Token {
	case "package", "import":
		if !s.root {
			p.error(NewUnexpectedError(p.tok(0)))

			return true
		}
		return s.resolvePackageControl(p)
	}
	p.error(NewUnexpectedError(p.tok(0)))

	return true
}

// func (s *blockState) resolveOperatorFirst() bool {

// }
// func (s *blockState) resolveExpression() bool {

// }

func (s *blockState) resolvePackageControl(p *Parser) bool {
	ctl := statements.PackageControl{
		StatementType: hyper.PackageControlStatement,
		ControlType:   statements.PackageControlType(p.tok(0).Token),
	}
	idExpected := true

	for tok := p.peek(); tok != nil; tok = p.peek() {
		if tok.IsStatementBreaker() {
			s.emit(ctl)
			p.eat()

			return true
		}
		if idExpected {
			if tok.Type != hyper.TokenIdentifier {
				p.error(NewUnexpectedError(tok))

				return true
			}
			ctl.PkgPath += tok.Token
		} else {
			if tok.Token != "." {
				s.emit(ctl)

				return true
			}
			ctl.PkgPath += "."
		}

		p.eat()
		idExpected = !idExpected
	}

	return false
}
