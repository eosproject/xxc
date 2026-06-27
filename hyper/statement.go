package hyper

type StatementType string

const (
	PackageControlStatement      StatementType = "pkg_control"
	VariableDeclarationStatement StatementType = "var_decl"
	FunctionDeclarationStatement StatementType = "func_decl"
	FunctionInvocationStatement  StatementType = "func_invoke"
	IdentifierReferenceStatement StatementType = "identifier_reference"
	NumberLiteralStatement       StatementType = "num_literal"
	StringLiteralStatement       StatementType = "str_literal"
	BinaryOperationStatement     StatementType = "binary_operation"
)

type Statement interface {
	Type() StatementType
}

type ExpressionStatement interface {
	Statement
	Precedence() int
}

type Identifier struct {
	Fullname string `json:"fullname"`
}

func NewIdentifier(s string) *Identifier {
	return &Identifier{
		Fullname: s,
	}
}

type Typename struct {
	Const bool       `json:"const,omitempty"`
	Name  Identifier `json:"indentifier"`
}
