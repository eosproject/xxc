package parser

import (
	"errors"
	"sync"

	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/internal/helpers"
)

type State interface {
	Resolve(*Parser) bool
}

func (p *Parser) pushState(st State) {
	p.states.Push(st)
}

type Parser struct {
	mu sync.Mutex

	rootStateStatements []hyper.Statement
	rootState           *blockState
	states              helpers.Stack[State]

	inwork  []hyper.Token
	breaker int
	pointer int

	errors []error
	fatal  error
}

func New() *Parser {
	bs := blockState{
		root: true,
	}
	psr := &Parser{
		rootState: &bs,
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

func (p *Parser) state() State {
	lead := p.states.Leading()
	if lead == nil {
		return p.rootState
	}

	return *lead
}

func (p *Parser) Feed(tokens []hyper.Token) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.inwork = append(p.inwork, tokens...)
	p.pointer = 0
	p.breaker = 0
	p.errors = nil

	for p.state().Resolve(p) {
		if p.fatal != nil {
			return p.fatal
		}
		p.breaker = p.pointer
	}

	p.inwork = p.inwork[p.breaker:]

	return errors.Join(p.errors...)
}

func (p *Parser) Statements() []hyper.Statement {
	return p.rootStateStatements
}
