package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// ── Tokens ────────────────────────────────────────────────────────────────────

type TokenKind string

const (
	TIdent   TokenKind = "IDENT"
	TNumber  TokenKind = "NUMBER"
	TLParen  TokenKind = "LPAREN"
	TRParen  TokenKind = "RPAREN"
	TLBrace  TokenKind = "LBRACE"
	TRBrace  TokenKind = "RBRACE"
	TLSquare TokenKind = "LSQUARE"
	TRSquare TokenKind = "RSQUARE"
	TReturn  TokenKind = "RETURN"
	TSemi    TokenKind = "SEMI"
	TComma   TokenKind = "COMMA"
	TPlus    TokenKind = "PLUS"
	TMinus   TokenKind = "MINUS"
	TStar    TokenKind = "STAR"
	TSlash   TokenKind = "SLASH"
	TEOF     TokenKind = "EOF"
)

type Token struct {
	Kind  TokenKind
	Value string
}

// ── Lexer ─────────────────────────────────────────────────────────────────────

func lex(src string) []Token {
	keywords := map[string]TokenKind{
		"return": TReturn,
	}
	singles := map[byte]TokenKind{
		'(': TLParen, ')': TRParen,
		'{': TLBrace, '}': TRBrace,
		'[': TLSquare, ']': TRSquare,
		'+': TPlus, '-': TMinus,
		'*': TStar, '/': TSlash,
		';': TSemi, ',': TComma,
	}

	var tokens []Token
	i := 0
	for i < len(src) {
		ch := src[i]
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' {
			i++
			continue
		}
		if kind, ok := singles[ch]; ok {
			tokens = append(tokens, Token{kind, string(ch)})
			i++
			continue
		}
		if ch >= '0' && ch <= '9' {
			j := i
			for j < len(src) && src[j] >= '0' && src[j] <= '9' {
				j++
			}
			tokens = append(tokens, Token{TNumber, src[i:j]})
			i = j
			continue
		}
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' {
			j := i
			for j < len(src) && ((src[j] >= 'a' && src[j] <= 'z') || (src[j] >= 'A' && src[j] <= 'Z') || src[j] == '_' || (src[j] >= '0' && src[j] <= '9')) {
				j++
			}
			word := src[i:j]
			kind := TIdent
			if k, ok := keywords[word]; ok {
				kind = k
			}
			tokens = append(tokens, Token{kind, word})
			i = j
			continue
		}
		fmt.Fprintf(os.Stderr, "unknown char: %c\n", ch)
		i++
	}
	tokens = append(tokens, Token{TEOF, ""})
	return tokens
}

// ── AST ───────────────────────────────────────────────────────────────────────

type Node map[string]any

// ── Parser ────────────────────────────────────────────────────────────────────

type Parser struct {
	tokens []Token
	pos    int
}

func (p *Parser) peek() Token {
	return p.tokens[p.pos]
}

func (p *Parser) eat() Token {
	t := p.tokens[p.pos]
	p.pos++
	return t
}

func (p *Parser) expect(kind TokenKind) Token {
	t := p.eat()
	if t.Kind != kind {
		fmt.Fprintf(os.Stderr, "expected %s got %s (%q)\n", kind, t.Kind, t.Value)
		os.Exit(1)
	}
	return t
}

// ── Pratt expression parser ───────────────────────────────────────────────────

var bindingPower = map[TokenKind]int{
	TPlus:  10,
	TMinus: 10,
	TStar:  20,
	TSlash: 20,
}

func (p *Parser) parseExpr(minPow int) Node {
	left := p.nud()

	for {
		next := p.peek()
		pow, isOp := bindingPower[next.Kind]
		if !isOp || pow <= minPow {
			break
		}
		op := p.eat()
		right := p.parseExpr(pow)
		left = Node{"kind": "BinaryExpr", "op": op.Value, "left": left, "right": right}
	}

	// postfix: call operator  foo()
	for p.peek().Kind == TLParen {
		p.eat()
		args := []Node{}
		for p.peek().Kind != TRParen {
			args = append(args, p.parseExpr(0))
			if p.peek().Kind == TComma {
				p.eat()
			}
		}
		p.expect(TRParen)
		left = Node{"kind": "CallExpr", "callee": left, "args": args}
	}

	return left
}

func (p *Parser) nud() Node {
	t := p.eat()

	switch t.Kind {
	case TNumber:
		return Node{"kind": "Number", "value": t.Value}

	case TIdent:
		return Node{"kind": "Identifier", "name": t.Value}

	case TMinus:
		operand := p.parseExpr(100)
		return Node{"kind": "UnaryExpr", "op": "-", "operand": operand}

	case TLParen:
		expr := p.parseExpr(0)
		p.expect(TRParen)
		return expr

	case TLSquare:
		// [] lambda: [](){ body }
		p.expect(TRSquare)
		p.expect(TLParen)
		params := p.parseParams()
		p.expect(TRParen)
		body := p.parseBlock()
		return Node{"kind": "Lambda", "params": params, "body": body}
	}

	fmt.Fprintf(os.Stderr, "unexpected token in nud: %s (%q)\n", t.Kind, t.Value)
	os.Exit(1)
	return nil
}

// ── Statement / structure parsers ─────────────────────────────────────────────

func (p *Parser) parseParams() []Node {
	var params []Node
	for p.peek().Kind != TRParen {
		typ := p.eat()
		name := p.expect(TIdent)
		params = append(params, Node{"kind": "Param", "type": typ.Value, "name": name.Value})
		if p.peek().Kind == TComma {
			p.eat()
		}
	}
	return params
}

func (p *Parser) parseBlock() Node {
	p.expect(TLBrace)
	var stmts []Node
	for p.peek().Kind != TRBrace {
		stmts = append(stmts, p.parseStatement())
	}
	p.expect(TRBrace)
	return Node{"kind": "Block", "statements": stmts}
}

func (p *Parser) parseStatement() Node {
	if p.peek().Kind == TReturn {
		p.eat()
		val := p.parseExpr(0)
		p.expect(TSemi)
		return Node{"kind": "ReturnStmt", "value": val}
	}
	fmt.Fprintf(os.Stderr, "unexpected statement token: %s\n", p.peek().Kind)
	os.Exit(1)
	return nil
}

func (p *Parser) parseFunction() Node {
	retType := p.eat()
	name := p.expect(TIdent)
	p.expect(TLParen)
	params := p.parseParams()
	p.expect(TRParen)
	body := p.parseBlock()
	return Node{
		"kind":       "FunctionDecl",
		"returnType": retType.Value,
		"name":       name.Value,
		"params":     params,
		"body":       body,
	}
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	src := `
		bebra that(int a) {
			return 2 * (a + [](){ return a; }());
		}
	`

	tokens := lex(src)
	p := &Parser{tokens: tokens}
	ast := p.parseFunction()

	out, _ := json.MarshalIndent(ast, "", "  ")
	fmt.Println(string(out))
}
