package vm

import (
	"fmt"

	"github.com/eosproject/xxc/hyper"
)

type NativeFunc struct {
	fn func(ctx *Context, args []Value) ([]Value, error)
}

func (f *NativeFunc) Invoke(ctx *Context, args []Value) ([]Value, error) {
	return f.fn(ctx, args) //nolint:wrapcheck
}

func (f *NativeFunc) Type() *Typename {
	return &TypeInvocable
}

func InitSTDLIB(ctx *Context) error {
	DefineNativeFunc(ctx, hyper.Identifier{Fullname: "io.print"}, func(ctx *Context, args []Value) ([]Value, error) {
		for _, v := range args {
			str, ok := v.(ValueStringer)
			if !ok {
				fmt.Print("<!str>")
			} else {
				fmt.Print(str)
			}
		}
		return nil, nil
	})

	return nil
}

func DefineNativeFunc(ctx *Context, id hyper.Identifier, fn func(ctx *Context, args []Value) ([]Value, error)) error {
	return ctx.scope.Define(id, NewVariable(&NativeFunc{
		fn: fn,
	})) //nolint:wrapcheck
}
