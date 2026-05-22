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

type state interface {
	scope() scope
	emit(statement hyper.Statement)
}

type parserState struct {
	state
	unfinished hyper.Statement
}

func (p *parserState) emitUnfinished() {
	p.emit(p.unfinished)
	p.unfinished = nil
}

type Parser struct {
	mu sync.Mutex

	rootStateStatements []hyper.Statement
	rootState           *parserState
	states              helpers.Stack[*parserState]

	inwork  []hyper.Token
	breaker int
	pointer int

	errors []error
	fatal  error
}

func New() *Parser {
	var bs blockState
	psr := &Parser{
		rootState: &parserState{
			state: &bs,
		},
	}
	bs.statements = &psr.rootStateStatements

	return psr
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

func (p *Parser) state() *parserState {
	lead := p.states.Leading()
	if lead == nil {
		return p.rootState
	}

	return *lead
}

func (p *Parser) pushState(st state) {
	p.states.Push(&parserState{state: st})
}

func (p *Parser) isRootBlock() bool {
	return p.states.Empty()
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
	if p.state().unfinished != nil {
		switch unfinished := p.state().unfinished.(type) {
		case *statements.FunctionDeclaration:
			return p.resolveFunctionDeclaration(unfinished)
		}
	}

	switch p.state().scope() {
	case scopeBlock:
		return p.resolveBlock()
	case scopePrototype:
		return p.resolvePrototype()
	}

	return false
}

func (p *Parser) Statements() []hyper.Statement {
	return p.rootStateStatements
}
