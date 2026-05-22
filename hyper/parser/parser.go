package parser

import (
	"errors"
	"sync"

	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
	"github.com/eosproject/xxc/internal/helpers"
)

// type route int

// const (
// 	nullRoute route = iota

// 	// uncertain routes
// 	startWithIDRoute
// 	declarationRoute

// 	// certain routes
// 	packageControlRoute
// 	functionDeclarationRoute
// 	variableDeclarationRoute
// 	functionInvocationRoute
// )

type scope int

const (
	scopeRootBlock scope = iota
	scopePrototype
	scopeBlock
)

type unfinishedFunctionDeclaration struct {
	returns []statements.VariableDeclaration
	params  []statements.VariableDeclaration
	body    []hyper.Statement
}

type state struct {
	scope               scope
	unfinishedStatement any
	statements          []hyper.Statement
	lastScopeStatements []hyper.Statement
}

type Parser struct {
	mu        sync.Mutex
	rootState state
	states    helpers.Stack[state]

	inwork  []hyper.Token
	breaker int
	pointer int

	errors []error
	fatal  error
}

func New() *Parser {
	return &Parser{
		rootState: state{
			scope: scopeBlock,
		},
	}
}

func (p *Parser) tok(offset int) *hyper.Token {
	if p.breaker+offset >= len(p.inwork) {
		return nil
	}
	return &p.inwork[p.breaker+offset]

}

func (p *Parser) peek() *hyper.Token {
	if p.pointer >= len(p.inwork) {
		return nil
	}
	return &p.inwork[p.pointer]
}

func (p *Parser) eat() *hyper.Token {
	if p.pointer >= len(p.inwork) {
		return nil
	}
	token := p.inwork[p.pointer]
	p.pointer++
	return &token
}

func (p *Parser) error(err error) {
	p.errors = append(p.errors, err)
}

func (p *Parser) state() *state {
	lead := p.states.Leading()
	if lead == nil {
		return &p.rootState
	}

	return lead
}

func (p *Parser) isRootBlock() bool {
	return p.states.Empty()
}

func (p *Parser) resolveBlock() bool {
	tok := p.eat()
	if tok == nil {
		return false
	}
	switch tok.Type {
	case hyper.TokenEOF:
		return false
	case hyper.TokenKeyword:
		return p.resolveKeywordFirst()
	// case hyper.TokenOperator:
	// 	return p.resolveOperatorFirst()
	case hyper.TokenIdentifier:
		return p.resolveIdentifierFirst()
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
		typename := hyper.Typename{
			Name: hyper.Identifier{
				Fullname: p.tok(0).Token,
			},
		}
		ident := hyper.Identifier{
			Fullname: p.tok(1).Token,
		}
		f = &statements.FunctionDeclaration{
			StatementType: hyper.FunctionDeclarationStatement,
			Identifier:    &ident,
			Returns: []statements.VariableDeclaration{
				{
					StatementType: hyper.VariableDeclarationStatement,
					Typename:      typename,
				},
			},
		}
	}

	if stmts := p.state().lastScopeStatements; stmts != nil {
		for _, v := range stmts {
			varDecl, ok := v.(statements.VariableDeclaration)
			if !ok {
				p.fatal = errors.New("wrong statement")
			}
			f.Params = append(f.Params, varDecl)
		}
		p.state().lastScopeStatements = nil
	}

	tok := p.peek()
	if tok == nil {
		return false
	}
	switch tok.Type {
	case hyper.TokenIdentifier:
		p.state().statements = append(p.state().statements, f)
		p.state().unfinishedStatement = nil

		return true
		// 	return p.resolveDeclaration()
		// case hyper.TokenKeyword:
		// 	// idk
	}
	if tok.Token == "(" {
		if f.Params != nil {
			p.error(NewUnexpectedError(tok))

			return true
		}
		p.state().unfinishedStatement = f
		p.states.Push(state{
			scope: scopePrototype,
		})
		p.eat()

		return true
	} else if tok.IsStatementBreaker() {
		p.eat()

		p.state().statements = append(p.state().statements, f)
		p.state().unfinishedStatement = nil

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
			p.state().statements = append(p.state().statements, statements.PackageControl{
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
				p.state().statements = append(p.state().statements, statements.PackageControl{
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

func (p *Parser) resolvePrototype() bool {
	decl := statements.VariableDeclaration{
		StatementType: hyper.VariableDeclarationStatement,
	}

	tok := p.eat()
	if tok == nil {
		return false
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

	p.state().statements = append(p.state().statements, decl)

	if tok.Token == ")" {
		state := p.states.MustPop()
		p.state().lastScopeStatements = state.statements
	}

	return true
}

func (p *Parser) Feed(tokens []hyper.Token) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.inwork = append(p.inwork, tokens...)
	p.pointer = 0
	p.breaker = 0
	p.errors = nil

	for p.resolve() {
		if p.fatal != nil {
			return p.fatal
		}
		p.breaker = p.pointer
	}

	p.inwork = p.inwork[p.breaker:]

	return errors.Join(p.errors...)
}

func (p *Parser) resolve() bool {
	if p.state().unfinishedStatement != nil {
		switch unfinished := p.state().unfinishedStatement.(type) {
		case *statements.FunctionDeclaration:
			return p.resolveFunctionDeclaration(unfinished)
		}
	}

	switch p.state().scope {
	case scopeBlock:
		return p.resolveBlock()
	case scopePrototype:
		return p.resolvePrototype()
	}

	return false
}

func (p *Parser) Statements() []hyper.Statement {
	return p.rootState.statements
}
