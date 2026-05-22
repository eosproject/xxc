package hyper

import (
	"fmt"
	"strings"
)

type Error interface {
	GetToken() Token
	BareMsg() string
	Error() string
}

func PrettyPrint(e Error, source string) string {
	lineNum := e.GetToken().Line + 1
	colNum := e.GetToken().Column + 1

	var buf strings.Builder

	// Error header (red)
	fmt.Fprintf(&buf, "\033[1;31merror\033[0m: %s\n", e.BareMsg())

	// Location (blue arrow)
	fmt.Fprintf(&buf, "  \033[1;34m-->\033[0m %d:%d\n", lineNum, colNum)

	// Show the invalid token
	if e.GetToken().Token != "" {
		fmt.Fprintf(&buf, "   \033[1;34m|\033[0m \033[1;31m%s\033[0m\n", e.GetToken().Token)
	}

	return buf.String()
}
