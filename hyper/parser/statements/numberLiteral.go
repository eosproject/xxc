package statements

import (
	"github.com/eosproject/xxc/hyper"
	"github.com/shopspring/decimal"
)

type NumberLiteral struct {
	StatementType hyper.StatementType `json:"type"`

	Number  decimal.Decimal `json:"number"`
	Postfix string          `json:"postfix,omitempty"`
}

func (r NumberLiteral) Type() hyper.StatementType {
	return r.StatementType
}
