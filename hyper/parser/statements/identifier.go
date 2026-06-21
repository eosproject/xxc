package statements

import (
	"github.com/eosproject/xxc/hyper"
)

type IdentifierReference struct {
	StatementType hyper.StatementType `json:"type"`

	Identifier hyper.Identifier `json:"identifier"`
}

func (r IdentifierReference) Type() hyper.StatementType {
	return r.StatementType
}
