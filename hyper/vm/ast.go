package vm

import (
	"fmt"

	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
)

func ProcessAST(stmts []hyper.Statement) (evals []Evaluatable, err error) {
	for _, v := range stmts {
		eval, err := processStatement(v)
		if err != nil {
			return nil, fmt.Errorf("process statement: %w", err)
		} else if eval == nil {
			continue
		}
		evals = append(evals, eval)
	}

	return evals, nil
}

func processStatement(st hyper.Statement) (eval Evaluatable, err error) {
	switch stmt := st.(type) {
	case *statements.FunctionDeclaration:
		funct, err := NewFunction(stmt)
		if err != nil {
			return nil, fmt.Errorf("new function: %w", err)
		}
		id := stmt.Identifier
		if id == nil {
			id = &hyper.Identifier{
				Fullname: "__unnamed_function", // TODO: pass some data idk
			}
		}
		decl := NewFunctionDeclaration(*id, funct)

		return decl, nil
	case *statements.FunctionInvocation:
		funID, ok := stmt.Func.(*statements.IdentifierReference)
		if !ok {
			return nil, fmt.Errorf("non identifier invocations are still unsupported") // TODO: may be supported at early stage btw
		}
		args, err := ProcessAST(stmt.Args)
		if err != nil {
			return nil, fmt.Errorf("process args: %w", err)
		}

		return NewFunctionInvocation(funID.Identifier, args), nil
	case *statements.PackageControl:
		// do nothing
		return nil, nil
	case *statements.StringLiteral:
		return NewStringLiteral(stmt.String), nil
	}

	return nil, fmt.Errorf("unrecognized statement type: %s", st.Type())
}
