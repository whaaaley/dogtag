package cli

import (
	"fmt"
	"io"
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		fmt.Fprintln(stdout, "dogtag", version())
		return 0
	}
	fmt.Fprintln(stderr, "dogtag: usage: dogtag --version")
	return 2
}
