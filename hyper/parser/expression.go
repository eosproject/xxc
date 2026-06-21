package parser

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
	"github.com/shopspring/decimal"
)

// import "github.com/eosproject/xxc/hyper"

type expressionState struct {
	emissionFunc func(hyper.Statement)
	root, anchor *expressionStatement
}

func (s *expressionState) Resolve(p *Parser) bool {
	for tok := p.eat(); tok != nil; tok = p.eat() {
		println(s.root.track())
		if tok.IsStatementBreaker() {
			p.back(1)
			if stmt := s.root.statement(); stmt != nil {
				s.emissionFunc(stmt)
			}
			p.states.MustPop()
			return true
		}
		s.resolve(tok)
	}
	return true
}

func (s *expressionState) resolve(tok *hyper.Token) {
	if tok.IsBinaryOperation() {
		s.pushOperator(tok.Token)

		return
	}

	if tok.IsBraceClosing() {
		node := s.anchor

		for node.parent != nil && node.braced == nil {
			node = node.parent
		}

		s.anchor = node

		return
	}

	s.push(nud(tok))
}

/*

nil
A{brace}
{braceA{1}}
{braceA{{1}+}}
P{brace{{1}+A{1}}}
A{brace{{1}+{1}}}


*/

func (s *expressionState) push(leaf *expressionStatement) {
	if s.root == nil {
		s.root = leaf
		s.anchor = leaf

		return
	}

	if s.anchor.brace != "" {
		s.anchor.braced = leaf
	} else {
		s.anchor.second = leaf
	}

	leaf.parent = s.anchor
	s.anchor = leaf
}

func (s *expressionState) pushOperator(op string) {
	node := s.anchor

	for node.parent != nil && node.parent.braced == nil && !precede(op, node.parent.operation) {
		node = node.parent
	}

	newOp := &expressionStatement{first: node, operation: op, parent: node.parent}
	if node.parent != nil {
		if node.parent.braced != nil {
			node.parent.braced = newOp
		} else {
			node.parent.second = newOp
		}
	} else {
		s.root = newOp
	}
	node.parent = newOp
	s.anchor = newOp
}

func nud(tok *hyper.Token) *expressionStatement {
	switch tok.Type {
	case hyper.TokenNumber:
		return &expressionStatement{
			number: new(decimal.RequireFromString(tok.Token)), //TODO: consider postfixes
		}
	case hyper.TokenStringLiteral:
		return &expressionStatement{
			string: new(tok.Token),
		}
	case hyper.TokenIdentifier:
		return &expressionStatement{
			identifier: &hyper.Identifier{
				Fullname: tok.Token,
			},
		}
	}

	if tok.IsBraceOpening() {
		return &expressionStatement{
			brace: tok.Token,
		}
	}

	return nil
}

func precede(op1, op2 string) bool {
	if op1 == "" || op2 == "" {
		return false
	}

	var op1prec, op2prec int
	switch op1 {
	case "==", "<", ">", "<=", ">=":
		op1prec = 0
	case "+", "-":
		op1prec = 10
	case "*", "/":
		op1prec = 20
	}
	switch op2 {
	case "==", "<", ">", "<=", ">=":
		op2prec = 0
	case "+", "-":
		op2prec = 10
	case "*", "/":
		op2prec = 20
	}

	return op1prec > op2prec
}

type expressionStatement struct {
	parent          *expressionStatement
	first, second   *expressionStatement
	operation       string
	prefix, postfix bool
	braced          *expressionStatement
	brace           string

	identifier *hyper.Identifier
	number     *decimal.Decimal
	string     *string
}

// func (s *expressionStatement) rightmostUnfinished() *expressionStatement {
// 	if s == nil {
// 		return nil
// 	}

// 	v := s
// 	for v.operation != "" && v.second != nil {
// 		v = v.second
// 	}

// 	if v.operation == "" {
// 		return nil
// 	}

// 	return v
// }

func (s *expressionStatement) statement() hyper.Statement {
	if s == nil {
		return nil
	}

	if s.number != nil {
		return &statements.NumberLiteral{
			StatementType: hyper.NumberLiteralStatement,
			Number:        *s.number,
		}
	}

	if s.string != nil {
		return &statements.StringLiteral{
			StatementType: hyper.StringLiteralStatement,
			String:        *s.string,
		}
	}

	if s.identifier != nil {
		return &statements.IdentifierReference{
			StatementType: hyper.IdentifierReferenceStatement,
			Identifier:    *s.identifier,
		}
	}

	if s.operation != "" && !s.postfix && !s.prefix {
		if s.first == nil || s.second == nil {
			return nil
		}
		return &statements.BinaryOperation{
			StatementType: hyper.BinaryOperationStatement,
			Left:          s.first.statement(),
			Right:         s.second.statement(),
			Operation:     s.operation,
		}
	}

	if s.braced != nil {
		return s.braced.statement()
	}

	return nil
}

func (s *expressionStatement) track() string {
	if s == nil {
		return "null"
	}

	if s.number != nil {
		return s.number.String()
	}

	if s.string != nil {
		return "\"" + *s.string + "\""
	}

	if s.identifier != nil {
		return s.identifier.Fullname
	}

	if s.operation != "" && !s.postfix && !s.prefix {
		return "(" + s.first.track() + " " + s.operation + " " + s.second.track() + ")"
	}

	if s.brace != "" {
		return "{" + s.braced.track() + "}"
	}

	return "unknown"

}
