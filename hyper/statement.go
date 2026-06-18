package hyper

type StatementType string

const (
	PackageControlStatement      StatementType = "pkg_control"
	VariableDeclarationStatement StatementType = "var_decl"
	FunctionDeclarationStatement StatementType = "func_decl"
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

type Typename struct {
	Const bool       `json:"const,omitempty"`
	Name  Identifier `json:"indentifier"`
}
