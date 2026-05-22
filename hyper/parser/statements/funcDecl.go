package statements

import (
	"github.com/eosproject/xxc/hyper"
)

type FunctionDeclaration struct {
	StatementType hyper.StatementType `json:"type"`

	Identifier *hyper.Identifier     `json:"identifier,omitempty"`
	Returns    []VariableDeclaration `json:"returns,omitempty"`
	Params     []VariableDeclaration `json:"params,omitempty"`
	Body       []hyper.Statement     `json:"body,omitempty"`
}

func (r FunctionDeclaration) Type() hyper.StatementType {
	return r.StatementType
}
