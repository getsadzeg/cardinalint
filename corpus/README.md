# Corpus scorecard

Runs cardinalint over the 31 repos of the study (`research/`) plus the bifrost and gofr anchors, each pinned to a commit, and scores the diagnostics against the study's labels.

```sh
go run ./corpus/fetch      # shallow-fetch each repo at its SHA into corpus/repos/ (gitignored); add ids to fetch a subset
go run ./corpus/score      # build cmd/cardinalint, analyze, write corpus/SCORECARD.md and corpus/scorecard.json
go run ./corpus/expected   # only after editing research/callsites.csv, anchors.json or the scope rules
```

`repos.json` lists each repo's SHA, the package dirs to analyze, its analyzer flags (e.g. `-sinks`; dropped with a warning while the analyzer lacks the flag) and, when its go.mod is newer than the local go, a pinned `toolchain` that `score` fetches into the module cache and puts first on PATH. `expected.json` holds one entry per study sink line with each row's verdict and v1 scope; scope rules live in `expected/main.go`, anchor findings in `anchors.json`. Fetched code is only type-checked (`CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=mod`), never built, run or generated. `score` exits non-zero only on harness errors; misses, false alarms and repo load errors are reported in the scorecard.
