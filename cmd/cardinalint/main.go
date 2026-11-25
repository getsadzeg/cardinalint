// Command cardinalint runs the cardinalint analyzer.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/getsadzeg/cardinalint"
)

func main() { singlechecker.Main(cardinalint.Analyzer) }
