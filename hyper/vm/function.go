package vm

import (
	"errors"
	"fmt"
	"slices"

	"github.com/eosproject/xxc/hyper"
	"github.com/eosproject/xxc/hyper/parser/statements"
)

var ErrWrongArgumentsAmount = errors.New("wrong arguments amount")
var ErrWrongReturnsAmount = errors.New("wrong returns amount")
var ErrWrongArgumentType = errors.New("wrong argument type")
var ErrWrongReturnType = errors.New("wrong return type")
var ErrUnsupportedReturnsCount = errors.New("unsupported returns count")
var ErrNonInvocable = errors.New("non-invocable")
var ErrNullValueInvocation = errors.New("null value invocation")

var TypeInvocable = Typename{ //TODO: replace with actual prototype
	TypeID: hyper.Identifier{
		Fullname: "invocable",
	},
}

type Function struct {
	body            []Evaluatable
	expectedArgs    map[hyper.Identifier]Typename
	expectedReturns []Typename
}

func (f *Function) Invoke(ctx *Context, args []Value) ([]Value, error) {
	ctx = ctx.New()

	if len(args) != len(f.expectedArgs) {
		return nil, ErrWrongArgumentsAmount
	}

	i := 0
	for k, v := range f.expectedArgs {
		if !v.Compare(args[i].Type()) {
			return nil, ErrWrongArgumentType
		}
		ctx.scope.Define(k, NewVariable(args[i]))
		i++
	}

	var returns []Value
	var err error
	for _, v := range f.body {
		if returns, err = v.Eval(ctx); err != nil {
			return nil, err //nolint:wrapcheck
		}
	}

	expectedReturnsAmount := 0
	for i := range f.expectedReturns {
		if f.expectedReturns[i].IsVoid() {
			continue
		}
		if !f.expectedReturns[i].Compare(returns[i].Type()) {
			return nil, ErrWrongReturnType
		}
		expectedReturnsAmount++
	}
	if len(returns) != expectedReturnsAmount {
		return nil, ErrWrongReturnsAmount
	}

	return returns, nil
}

func NewFunction(stmt *statements.FunctionDeclaration) (*Function, error) {
	var f Function
	var err error

	for i, v := range stmt.Params {
		id := v.Identifier
		if id == nil {
			id = &hyper.Identifier{
				Fullname: fmt.Sprintf("__unnamed_argument%d", i),
			}
		}
		f.expectedArgs[*id] = Typename{
			TypeID: v.Typename.Name,
		}
	}

	for _, v := range stmt.Returns { //TODO: named returns??
		f.expectedReturns = append(f.expectedReturns, Typename{
			TypeID: v.Typename.Name,
		})
	}

	if f.body, err = ProcessAST(stmt.Body); err != nil {
		return nil, err //nolint:wrapcheck
	}

	return &f, nil
}

func (i *Function) Type() *Typename {
	return &TypeInvocable
}

type ValueInvoker interface {
	Invoke(ctx *Context, args []Value) ([]Value, error)
}

type FunctionInvocation struct {
	name hyper.Identifier
	args []Evaluatable
}

func NewFunctionInvocation(name hyper.Identifier, args []Evaluatable) *FunctionInvocation {
	return &FunctionInvocation{
		name: name,
		args: slices.Clone(args),
	}
}

func (i *FunctionInvocation) Eval(ctx *Context) ([]Value, error) {
	funcvar := ctx.scope.Lookup(i.name)
	if funcvar == nil {
		return nil, UndefinedReferenceError{
			id: i.name,
		}
	} else if !funcvar.Type().Compare(&TypeInvocable) {
		return nil, ErrNonInvocable
	}
	fn := funcvar.Get()
	if fn == nil {
		return nil, ErrNullValueInvocation
	}

	var args []Value
	for _, v := range i.args {
		returns, err := v.Eval(ctx)
		if err != nil {
			return nil, err //nolint:wrapcheck
		} else if len(returns) != 1 {
			return nil, ErrUnsupportedReturnsCount
		}
		args = append(args, returns[0])
	}

	returns, err := fn.(ValueInvoker).Invoke(ctx, args)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}

	return returns, nil
}

type FunctionDeclaration struct {
	name  hyper.Identifier
	funct *Function
}

func NewFunctionDeclaration(name hyper.Identifier, funct *Function) *FunctionDeclaration {
	return &FunctionDeclaration{
		name:  name,
		funct: funct,
	}
}

func (d *FunctionDeclaration) Eval(ctx *Context) ([]Value, error) {
	err := ctx.scope.Define(d.name, NewVariable(d.funct))
	if err != nil {
		return nil, err //nolint:wrapcheck
	}

	return []Value{
		d.funct,
	}, nil
}
