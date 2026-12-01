// Command analyzer is cmd/cardinalint with a memory limit, for the scorer.
package main

import (
	"log"

	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/getsadzeg/cardinalint"
	"github.com/getsadzeg/cardinalint/corpus/internal/memguard"
)

func main() {
	if err := memguard.Start(); err != nil {
		log.Fatal(err)
	}
	singlechecker.Main(cardinalint.Analyzer)
}
