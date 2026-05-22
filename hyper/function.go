package hyper

// import (
// 	"strings"
// )

// type FunctionArgument struct {
// 	Type     string `json:"type"`
// 	Name     string `json:"name"`
// 	Default  Value  `json:"default,omitempty"`
// 	Variadic bool   `json:"variadic,omitempty"`
// }

// type FunctionReturn struct {
// 	Type    string `json:"type"`
// 	Name    string `json:"name,omitempty"`
// 	Default Value  `json:"default,omitempty"`
// }

// type Function struct {
// 	Args    []FunctionArgument `json:"args"`
// 	Returns []FunctionReturn   `json:"return_types,omitempty"`
// 	Body    []Statement        `json:"body"`
// }

// func (v Function) TypeFlags() ValueTypeFlags {
// 	return InvocableValueType
// }

// func (v Function) Type() string {
// 	var bldr strings.Builder
// 	if len(v.Returns) == 0 {
// 		_, _ = bldr.WriteString("void")
// 	} else if len(v.Returns) == 1 {
// 		_, _ = bldr.WriteString(v.Returns[0].Type)
// 	} else {
// 		_, _ = bldr.WriteString("[")
// 		for i, v := range v.Returns {
// 			_, _ = bldr.WriteString(v.Type)
// 			if i > 0 {
// 				_, _ = bldr.WriteString(",")
// 			}
// 		}
// 		_, _ = bldr.WriteString("]")
// 	}
// 	_, _ = bldr.WriteString("(")
// 	for i, v := range v.Args {
// 		_, _ = bldr.WriteString(v.Type)
// 		if i > 0 {
// 			_, _ = bldr.WriteString(",")
// 		}
// 	}
// 	_, _ = bldr.WriteString(")")

// 	return bldr.String()
// }

// // func (v Function) Invoke(i Interpreter, args map[string]Value) (returns []Value, err error) {
// // 	child := i.NewSpace()
// // 	for k, v := range args {
// // 		if err = child.Define(k, v); err != nil {
// // 			return nil, fmt.Errorf("failed to define variable: %w", err)
// // 		}
// // 	}

// // 	var val Value

// // 	for i, v := range v.Body {
// // 		val, err = v.Eval(child)
// // 		if err != nil {
// // 			return nil, fmt.Errorf("eval statement #%d: %w", i, err)
// // 		}
// // 	}

// // 	if len(v.Returns) == 0 {
// // 		return nil, nil
// // 	} else if val == nil {
// // 		if v.Returns[0].Default == nil {
// // 			return nil, fmt.Errorf("no expected value returned")
// // 		}
// // 		val = v.Returns[0].Default
// // 	}

// // 	if val.Type() != v.Returns[0].Type {
// // 		return nil, fmt.Errorf("unexpected type of return value: %s", val.Type())
// // 	}

// // 	return []Value{val}, nil
// // }

// func (v Function) ExpectedArgs() []FunctionArgument {
// 	return v.Args
// }
