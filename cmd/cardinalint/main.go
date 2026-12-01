// Command cardinalint runs the cardinalint analyzer on packages through
// go vet, which analyzes one package per process and caches the results.
// It is also the vet tool itself.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/getsadzeg/cardinalint"
)

const usage = `cardinalint reports metric labels whose values can come from unbounded request data.

Usage: cardinalint [-sinks=...] [-json] [go vet and build flags] packages

It runs go vet -vettool=cardinalint with the same arguments. Run "go doc
github.com/getsadzeg/cardinalint" for what it tracks.
`

func main() {
	args := os.Args[1:]
	if vetCall(args) {
		singlechecker.Main(cardinalint.Analyzer)
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	self, err := os.Executable()
	if err != nil {
		fail(err)
	}
	cmd := exec.Command("go", append([]string{"vet", "-vettool=" + self}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			os.Exit(max(ee.ExitCode(), 1))
		}
		fail(err)
	}
}

// vetCall reports whether go vet runs this process as its tool: with -V=full,
// with -flags, or with a config file as the last argument.
func vetCall(args []string) bool {
	if len(args) == 0 {
		return false
	}
	return strings.HasPrefix(args[0], "-V=") || args[0] == "-flags" || strings.HasSuffix(args[len(args)-1], ".cfg")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "cardinalint:", err)
	os.Exit(2)
}
