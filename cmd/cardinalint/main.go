// Command cardinalint runs the cardinalint analyzer on packages through
// go vet, which analyzes one package per process and caches the results.
// It is also the vet tool itself.
package main

import (
	"errors"
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/getsadzeg/cardinalint"
)

const usage = `cardinalint %s

Usage: cardinalint [-sinks=...] [-json] [go vet and build flags] packages

It runs go vet -vettool=cardinalint with the same arguments.

-sinks: %s
`

// Older versions do not distinguish in the vet cache whether a package was
// only analyzed for its importers, and then lose its warnings.
const minGo = "go1.26.10"

func main() {
	args := os.Args[1:]
	if vetCall(args) {
		singlechecker.Main(cardinalint.Analyzer)
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		a := cardinalint.Analyzer
		fmt.Fprintf(os.Stderr, usage, a.Doc, a.Flags.Lookup("sinks").Usage)
		os.Exit(2)
	}
	if err := checkSinks(args); err != nil {
		fail(err)
	}
	self, err := os.Executable()
	if err != nil {
		fail(err)
	}
	if strings.ContainsFunc(self, unicode.IsSpace) {
		fail(fmt.Errorf("go vet cannot run a tool with a space in its path: %q", self))
	}
	if err := checkGo(); err != nil {
		fail(err)
	}
	fail(run(append([]string{"go", "vet", "-vettool=" + self}, args...)))
}

// vetCall reports whether go vet runs this process as its tool: with -V=full,
// with -flags, or with a config file as the last argument.
func vetCall(args []string) bool {
	if len(args) == 0 {
		return false
	}
	return strings.HasPrefix(args[0], "-V=") || args[0] == "-flags" || strings.HasSuffix(args[len(args)-1], ".cfg")
}

// checkSinks parses the -sinks values, which go vet would leave to the tool
// process of every package.
func checkSinks(args []string) error {
	for i, arg := range args {
		if arg == "--" {
			break
		}
		name, value, ok := strings.Cut(arg, "=")
		if name != "-sinks" && name != "--sinks" {
			continue
		}
		if !ok {
			if i+1 == len(args) {
				break
			}
			value = args[i+1]
		}
		if err := cardinalint.Analyzer.Flags.Set("sinks", value); err != nil {
			return err
		}
	}
	return nil
}

// checkGo checks the version of the go command selected for the current
// directory. Versions that are not valid (development builds) pass.
func checkGo() error {
	cmd := exec.Command("go", "env", "-json=false", "GOVERSION") // GOFLAGS may have -json
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	found, _, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	built, _, _ := strings.Cut(runtime.Version(), " ")
	if !version.IsValid(found) {
		return nil
	}
	if version.Compare(found, minGo) < 0 {
		return fmt.Errorf("the go command here is %s; cardinalint needs %s or newer (GOTOOLCHAIN=%s fetches it)", found, minGo, minGo)
	}
	// go/types refuses packages of a newer language version than its own.
	if version.IsValid(built) && version.Compare(version.Lang(found), version.Lang(built)) > 0 {
		return fmt.Errorf("the go command here is %s, but cardinalint was built with %s; reinstall cardinalint with %s", found, built, found)
	}
	return nil
}

// fail exits with the code of a go command that failed, or else prints err.
func fail(err error) {
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		os.Exit(max(ee.ExitCode(), 1))
	}
	fmt.Fprintln(os.Stderr, "cardinalint:", err)
	os.Exit(2)
}
