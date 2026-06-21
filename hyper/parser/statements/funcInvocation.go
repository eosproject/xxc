package statements

import (
	"github.com/eosproject/xxc/hyper"
)

type FunctionInvocation struct {
	StatementType hyper.StatementType `json:"type"`

	Func hyper.Statement   `json:"func"`
	Args []hyper.Statement `json:"args,omitempty"`
}

func (r FunctionInvocation) Type() hyper.StatementType {
	return r.StatementType
}
