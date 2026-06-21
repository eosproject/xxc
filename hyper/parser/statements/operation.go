package statements

import "github.com/eosproject/xxc/hyper"

type BinaryOperation struct {
	StatementType hyper.StatementType `json:"type"`

	Left      hyper.Statement `json:"left,omitempty"`
	Right     hyper.Statement `json:"right,omitempty"`
	Operation string          `json:"operation"`
}

func (r BinaryOperation) Type() hyper.StatementType {
	return r.StatementType
}
