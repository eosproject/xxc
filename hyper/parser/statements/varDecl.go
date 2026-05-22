package statements

import "github.com/eosproject/xxc/hyper"

type VariableDeclaration struct {
	StatementType hyper.StatementType `json:"type"`

	Typename   hyper.Typename    `json:"typename"`
	Identifier *hyper.Identifier `json:"identifier,omitempty"`
}

func (r VariableDeclaration) Type() hyper.StatementType {
	return r.StatementType
}
