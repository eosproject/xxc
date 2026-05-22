package statements

import "github.com/eosproject/xxc/hyper"

type PackageControlType string

const (
	PackageControlImport  PackageControlType = "import"
	PackageControlPackage PackageControlType = "package"
)

type PackageControl struct {
	StatementType hyper.StatementType `json:"type"`

	ControlType PackageControlType `json:"control_type"`
	PkgPath     string             `json:"pkg_path,omitempty"`
}

func (r PackageControl) Type() hyper.StatementType {
	return r.StatementType
}
