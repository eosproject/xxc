package parser

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
	"github.com/shopspring/decimal"
)

type expressionState struct {
	emissionFunc func(hyper.Statement)
	root, anchor *expressionStatement
	latestParser *Parser
}

func (s *expressionState) Resolve(p *Parser) bool {
	s.latestParser = p
	for tok := p.eat(); tok != nil; tok = p.eat() {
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
		s.pushOperator(tok)

		return
	}

	if tok.IsBraceClosing() {
		if s.anchor == nil {
			s.latestParser.error(NewUnexpectedError(tok, "unopened brace"))
		}
		node := s.anchor

		for node.parent != nil && node.braced == nil {
			node = node.parent
		}

		if node.braced == nil {
			s.latestParser.error(NewUnexpectedError(tok, "unopened brace"))
		}

		s.anchor = node

		return
	}

	s.push(tok)
}

func (s *expressionState) push(tok *hyper.Token) {
	leaf := s.nud(tok)

	if leaf == nil {
		return
	}

	if s.root == nil {
		s.root = leaf
		s.anchor = leaf

		return
	}

	if s.anchor.brace != "" {
		if s.anchor.braced != nil {
			s.latestParser.error(NewUnexpectedError(tok, "after closed brace"))
			return
		}
		s.anchor.braced = leaf
	} else {
		if s.anchor.second != nil {
			s.latestParser.error(NewUnexpectedError(tok, "after finished binary expression"))
			return
		}
		s.anchor.second = leaf
	}

	leaf.parent = s.anchor
	s.anchor = leaf
}

func (s *expressionState) pushOperator(tok *hyper.Token) {
	if s.anchor == nil {
		s.latestParser.error(NewUnexpectedError(tok, "beginning of expression expected"))

		return
	}
	node := s.anchor

	for node.parent != nil && node.parent.braced == nil && !precede(tok.Token, node.parent.operation) {
		node = node.parent
	}

	if node.operation != "" && node.second == nil {
		s.latestParser.error(NewUnexpectedError(tok, "finishing of binary expression expected"))

		return
	}

	newOp := &expressionStatement{first: node, operation: tok.Token, parent: node.parent}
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

func splitValueUnit(s string) (unit, value string) {
	i := len(s)
	for i > 0 {
		c := s[i-1]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			i--
		} else {
			break
		}
	}
	return s[i:], s[:i]
}

func (s *expressionState) nud(tok *hyper.Token) *expressionStatement {
	switch tok.Type {
	case hyper.TokenNumber:
		_, value := splitValueUnit(tok.Token)

		return &expressionStatement{
			number: new(decimal.RequireFromString(value)), //TODO: consider postfixes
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

	s.latestParser.error(NewUnexpectedError(tok, "expression"))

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
	default:
		panic(errWrongExpectation)
	}
	switch op2 {
	case "==", "<", ">", "<=", ">=":
		op2prec = 0
	case "+", "-":
		op2prec = 10
	case "*", "/":
		op2prec = 20
	default:
		panic(errWrongExpectation)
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

func (s *expressionStatement) statement() hyper.Statement { // TODO: check unfulfilled statements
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
