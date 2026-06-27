package vm

import "github.com/eosproject/xxc/hyper"

var TypeString = Typename{
	TypeID: hyper.Identifier{
		Fullname: "string",
	},
}

type StringValue struct {
	s string
}

func NewStringValue(s string) *StringValue {
	return &StringValue{
		s: s,
	}
}

func (s *StringValue) Type() *Typename {
	return new(TypeString)
}

func (s *StringValue) String() string {
	return s.s
}

type ValueStringer interface {
	String() string
}

type StringLiteral struct {
	s string
}

func NewStringLiteral(s string) *StringLiteral {
	return &StringLiteral{
		s: s,
	}
}

func (s *StringLiteral) Eval(*Context) ([]Value, error) {
	return []Value{
		&StringValue{
			s: s.s,
		},
	}, nil
}
