package vm

import (
	"context"
	"fmt"

	"github.com/eosproject/xxc/hyper"
)

type Value interface {
	Type() *Typename
}

type Typename struct {
	TypeID hyper.Identifier
	// Constant bool
}

func (t *Typename) Compare(other *Typename) bool {
	return t.TypeID.Fullname == other.TypeID.Fullname
	//  && t.Constant == other.Constant
}
func (t *Typename) IsVoid() bool {
	return t.TypeID.Fullname == "void"
	//  && t.Constant == other.Constant
}

type Variable struct {
	value    Value
	typename *Typename
}

func (v *Variable) Set(value Value) {
	v.value = value
}
func (v *Variable) Get() Value {
	return v.value
}
func (v *Variable) Type() *Typename {
	return v.typename
}

func NewVariable(v Value) *Variable {
	return &Variable{
		value:    v,
		typename: v.Type(),
	}
}

type Scope struct {
	parent *Scope

	variables map[hyper.Identifier]*Variable
}

type AlreadyDefinedError struct {
	id hyper.Identifier
}

func (e AlreadyDefinedError) Error() string {
	return fmt.Sprintf(
		"\"%s\" has been already defined",
		e.id.Fullname,
	)
}

type UndefinedReferenceError struct {
	id hyper.Identifier
}

func (e UndefinedReferenceError) Error() string {
	return fmt.Sprintf(
		"undefined reference: \"%s\"",
		e.id.Fullname,
	)
}

func NewAlreadyDefinedError(id hyper.Identifier) *AlreadyDefinedError {
	return &AlreadyDefinedError{
		id: id,
	}
}

func (s *Scope) Define(id hyper.Identifier, variable *Variable) error {
	if _, ok := s.variables[id]; ok {
		return NewAlreadyDefinedError(id)
	}
	s.variables[id] = variable

	return nil
}

func (s *Scope) Lookup(id hyper.Identifier) *Variable {
	for scope := s; scope != nil; scope = s.parent {
		v := scope.variables[id]
		if v != nil {
			return v
		}
	}

	return nil
}

func (s *Scope) Child() *Scope {
	return &Scope{
		parent:    s,
		variables: map[hyper.Identifier]*Variable{},
	}

}

type VM struct{}

type Context struct {
	ctx   context.Context
	scope *Scope
	vm    *VM
}

func New(ctx context.Context) *Context { // TODO: consider about context deadlines and values idk
	return &Context{
		ctx: ctx,
		scope: &Scope{
			variables: map[hyper.Identifier]*Variable{},
		},
		vm: &VM{},
	}
}

func (c *Context) New() *Context {
	return &Context{
		ctx:   c.ctx,
		scope: c.scope.Child(),
		vm:    c.vm,
	}
}

func (c *Context) Scope() *Scope {
	return c.scope
}

type Evaluatable interface {
	Eval(ctx *Context) ([]Value, error)
}
