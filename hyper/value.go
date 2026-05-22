package hyper

// import (
// 	"github.com/eosproject/xxc/internal/helpers"
// )

// type ValueTypeFlags uint16

// const (
// 	IntegerValueType       ValueTypeFlags = 1 << 0
// 	FloatingPointValueType ValueTypeFlags = 1 << 1
// 	StringValueType        ValueTypeFlags = 1 << 2
// 	ReferenceValueType     ValueTypeFlags = 1 << 3
// 	UnsignedValueType      ValueTypeFlags = 1 << 4
// 	InterfaceValueType     ValueTypeFlags = 1 << 5
// 	ClassValueType         ValueTypeFlags = 1 << 6
// 	SharedValueType        ValueTypeFlags = 1 << 7
// 	InvocableValueType     ValueTypeFlags = 1 << 8
// 	MutableValueType       ValueTypeFlags = 1 << 9
// )

// type Value interface {
// 	Type() string
// 	TypeFlags() ValueTypeFlags
// }

// type StringValue interface {
// 	String() string
// }

// type IntegerValue interface {
// 	Int64() int64
// 	Uint64() uint64
// }

// type FloatingValue interface {
// 	Float64() float64
// }

// type ReferenceValue interface {
// 	GetReferencedValue() Value
// }

// type InvocableValue interface {
// 	ExpectedArgTypes() []string
// 	Invoke(i Interpreter, args map[string]Value) (returns []Value, err error)
// }

// type stringValue string

// func NewStringValue(str string) Value {
// 	return helpers.New(stringValue(str))
// }

// func (v stringValue) String() string {
// 	return string(v)
// }

// func (v stringValue) TypeFlags() ValueTypeFlags {
// 	return StringValueType
// }

// func (v stringValue) Type() string {
// 	return "string"
// }
