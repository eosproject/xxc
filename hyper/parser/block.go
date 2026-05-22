package parser

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
)

type blockState struct {
	statements *[]hyper.Statement
	unfinished hyper.Statement
}

func (s *blockState) scope() scope {
	return scopeBlock
}

func (s *blockState) emit(statement hyper.Statement) {
	*s.statements = append(*s.statements, statement)
}

func (p *Parser) resolveBlock() bool {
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
		return p.resolveKeywordFirst()
	case hyper.TokenIdentifier:
		return p.resolveIdentifierFirst()
	}

	if tok.Token == "}" && !p.isRootBlock() {
		p.states.MustPop()

		return true
	}

	p.error(NewUnexpectedError(p.tok(0)))

	return true
}

func (p *Parser) resolveIdentifierFirst() bool {
	tok := p.eat()
	if tok == nil {
		return false
	}
	switch tok.Type {
	case hyper.TokenIdentifier:
		return p.resolveDeclaration()
		// case hyper.TokenKeyword:
		// 	// idk
		// case hyper.TokenOperator:
		// 	return p.resolveExpression()
	}

	p.error(NewUnexpectedError(p.tok(0)))

	return true
}

func (p *Parser) resolveDeclaration() bool {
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
		return p.resolveFunctionDeclaration(nil)
	}

	p.error(NewUnexpectedError(tok))

	return true
}

func (p *Parser) resolveFunctionDeclaration(f *statements.FunctionDeclaration) bool {
	if f == nil {
		f = &statements.FunctionDeclaration{
			StatementType: hyper.FunctionDeclarationStatement,
			Identifier: &hyper.Identifier{
				Fullname: p.tok(1).Token,
			},
			Returns: []statements.VariableDeclaration{
				{
					StatementType: hyper.VariableDeclarationStatement,
					Typename: hyper.Typename{
						Name: hyper.Identifier{
							Fullname: p.tok(0).Token,
						},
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
		p.state().emit(f)
		p.state().unfinished = nil

		return true
	}
	if tok.Token == "(" {
		if f.Params != nil {
			p.error(NewUnexpectedError(tok))

			return true
		}
		p.state().unfinished = f
		p.pushState(&prototypeState{functionParams: f})
		p.eat()

		return true
	} else if tok.Token == "{" {
		if f.Body != nil {
			p.error(NewUnexpectedError(tok))

			return true
		}
		p.state().unfinished = f
		p.pushState(&blockState{statements: &f.Body})
		p.eat()

		return true
	} else if tok.IsStatementBreaker() {
		p.state().emit(f)
		p.state().unfinished = nil
		p.eat()

		return true
	}

	p.error(NewUnexpectedError(tok))

	return true
}

func (p *Parser) resolveKeywordFirst() bool {
	switch p.tok(0).Token {
	case "package", "import":
		if !p.isRootBlock() {
			p.error(NewUnexpectedError(p.tok(0)))

			return true
		}
		return p.resolvePackageControl()
	}
	p.error(NewUnexpectedError(p.tok(0)))

	return true
}

// func (p *Parser) resolveOperatorFirst() bool {

// }
// func (p *Parser) resolveExpression() bool {

// }

func (p *Parser) resolvePackageControl() bool {
	idExpected := true
	concatPackageName := ""
	for tok := p.peek(); tok != nil; tok = p.peek() {
		if tok.IsStatementBreaker() {
			p.state().emit(statements.PackageControl{
				StatementType: hyper.PackageControlStatement,
				ControlType:   statements.PackageControlType(p.tok(0).Token),
				PkgPath:       concatPackageName,
			})
			p.eat()

			return true
		}
		if idExpected {
			if tok.Type != hyper.TokenIdentifier {
				p.error(NewUnexpectedError(tok))

				return true
			}
			concatPackageName += tok.Token
		} else {
			if tok.Token != "." {
				p.state().emit(statements.PackageControl{
					StatementType: hyper.PackageControlStatement,
					ControlType:   statements.PackageControlType(p.tok(0).Token),
					PkgPath:       concatPackageName,
				})

				return true
			}
			concatPackageName += "."
		}

		p.eat()
		idExpected = !idExpected
	}

	return false
}
