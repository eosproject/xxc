package statements

import (
	"github.com/eosproject/xxc/hyper"
)

type StringLiteral struct {
	StatementType hyper.StatementType `json:"type"`

	String string `json:"string"`
}

func (r StringLiteral) Type() hyper.StatementType {
	return r.StatementType
}
