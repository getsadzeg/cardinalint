# Corpus scorecard

Runs cardinalint over two sets of real repos, each pinned to a commit, and scores the diagnostics against hand labels. The sets are scored separately:

- **Study**: the 31 repos of the study (`research/`) plus the bifrost and gofr anchors. The analyzer is developed against this set.
- **Held-out**: the 13 repos of `research/heldout/`, labelled before the analyzer existed. It is only scored. Don't tune the analyzer against its results. Its scope rules apply the same v1 definition as the study's, and its `-sinks` flags come only from the labels' `sinks_config` column (none are needed today).

```sh
go run ./corpus/fetch               # shallow-fetch each repo at its SHA into corpus/repos/ (gitignored); add ids to fetch a subset
go run ./corpus/score               # build the analyzer, analyze, write corpus/SCORECARD.md and corpus/scorecard.json
go run ./corpus/score -set study    # score one set only: study or heldout (marked as a partial run)
go run ./corpus/expected            # only after editing the research CSVs, anchors.json or the scope rules
```

`repos.json` lists each repo's SHA, its set (`"set": "heldout"`, absent for the study set), the package dirs to analyze and its analyzer flags (e.g. `-sinks`; dropped with a warning while the analyzer lacks the flag). When a repo's go.mod is newer than the scorer's default (`defaultToolchain`), it also pins a `toolchain`, which `score` fetches into the module cache and puts first on PATH.

`go run ./corpus/expected` writes:
- `expected.json`: the study set, one entry per sink line of `research/callsites.csv` (rows `S<n>`) plus the anchors from `anchors.json` (rows `A<n>`).
- `expected_heldout.json`: the held-out set, from `research/heldout/callsites.csv` (rows `H<n>`) and `callsites_supplement.csv` (rows `HS<n>`).
- `research/heldout/callsites_scope.csv`: every held-out row's scope under the current rules (`in_scope`, `in_scope_reason`) next to its original `v1_in_scope`. The labelled CSVs are never rewritten.

Each row has the study's verdict and its v1 scope. The scope rules live in `expected/main.go`. Rows with a client-controlled origin (raw request data, route template, ID, or any unbounded row) each need an explicit rule there; other origin categories are out of scope by category. v1 covers values from an incoming server request (net/http, gorilla, chi, gin, echo, fasthttp, fiber, gf, and gRPC incoming metadata): raw path and Host, path parameters, any header or incoming metadata value, client IP, and fiber `c.Route().Path` inside the app's ErrorHandler unless every status code of a request that matched no route (400, 404, 405, 408, 413, 431, 501, 502) is replaced by a constant. The value must reach the label within one package, across packages through concrete functions or methods (on the source or the sink side), or across an interface that has a `-sinks` entry.

The scorecard counts in-scope **unbounded** rows as findings to catch. In-scope bounded rows (for example guarded fiber routes) are listed separately and must stay quiet. In-scope unclear rows are listed for review. A row marked `disputed` in `origins.json` was labelled bounded by the study and counts as unclear, with the reason there.

`score` analyzes one repo at a time (`-j`) and runs 4 processes at a time and stops one that uses more than its share of 8 GiB (`-maxmem`); its package is then reported as not analyzed. A second `score` on the same machine waits for the first.

Fetched code is compiled by `go vet` (`CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=mod`), never run or generated. The compiled packages take up more than 10 GB in Go's build cache; a first run takes several minutes. `score` exits non-zero only on harness errors; misses, false alarms and repo load errors are reported in the scorecard.
