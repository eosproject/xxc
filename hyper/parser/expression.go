package parser

// import "github.com/eosproject/xxc/hyper"

// type expressionState struct {
// 	statements *[]hyper.Statement
// 	helpers.St
// }

// func (s *expressionState) scope() scope {
// 	return scopeBlock
// }

// func (s *expressionState) emit(statement hyper.Statement) {
// 	*s.statements = append(*s.statements, statement)
// }

// func (p *Parser) resolveExpression() bool {
// 	tok := p.eat()

// 	switch tok.Type {
// 	case hyper.TokenIdentifier:
// 		next := p.peek()
// 		if next.Token == "(" {
// 			// emit func call with new prototype state pushed
// 		}
// 		// emit identifier stmt

// 	case hyper.TokenOperator:
// 		// emit possibly binary operation if allowed
// 	case hyper.TokenNumber:
// 		// emit numeric literal
// 	}

// 	// a() + 2 * (n * 4)
// 	/*
// 	   	[a               ]
// 	   	[a()            ]
// 	    [a()+?          ]
// 	   	[a()+?,2        ]
// 	   	[a()+?,2*?      ]
// 	   	[a()+?,2*?,(n*4)] <- sub-expression parsed
// 	   	[a()+?,2*(n*4)  ]
// 	   	[a()+(2*(n*4))  ]
// 	*/

// 	// a() * 2 + (n * 4)
// 	/*
// 	   	[               ]
// 	   	[a()            ]
// 	    [a()*?          ]
// 	   	[a()*?,2        ]
// 	   	[(a()*2)+?      ]
// 	   	[(a()*2)+?,(n*4)] <- sub-expr
// 	   	[(a()*2)+(n*4)  ]
// 	*/

// }
// func (p *Parser) resolveExpressionNud() bool {
// 	tok := p.peek()

// }
