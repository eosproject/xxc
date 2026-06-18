package statements

import (
	"github.com/eosproject/xxc/hyper"
)

type Identifier struct {
	StatementType hyper.StatementType `json:"type"`

	Identifier hyper.Identifier `json:"identifier"`
}

func (r Identifier) Type() hyper.StatementType {
	return r.StatementType
}
