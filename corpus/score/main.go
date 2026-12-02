// Command score builds cardinalint (corpus/analyzer) from the current tree, runs it over the
// fetched corpus and scores the diagnostics against corpus/expected.json.
// Usage: go run ./corpus/score [-j N] [-maxmem GiB] [-set all|study|heldout] [id...]
//
// It writes corpus/SCORECARD.md and corpus/scorecard.json. The study set
// (the study's repos plus anchors) and the held-out set (research/heldout/),
// both described in research/study.md, are scored separately: the study set
// is what the analyzer is developed against, the held-out set is only
// scored. Don't tune the analyzer against the held-out results; its -sinks flags come only from
// the labels' sinks_config column. -set study or -set heldout scores one set
// and marks the scorecard as a partial run.
//
// Commands:
//
//	go run ./corpus/fetch      # check out each repo of repos.json at its SHA (gitignored)
//	go run ./corpus/score      # build the analyzer, analyze, write the scorecard
//	go run ./corpus/expected   # only after editing the research CSVs, anchors.json or the scope rules
//
// The scorecard counts in-scope unbounded rows as findings to catch.
// In-scope bounded rows (for example guarded fiber routes) must stay quiet,
// and in-scope unclear rows are listed for review; a bounded row marked
// disputed in origins.json counts as unclear.
//
// go vet runs 4 processes (vetProcs) at a time, which share -maxmem; one that
// exceeds its share is stopped and its package reported as not analyzed. A
// second scorer on the same machine waits for the first. A first run takes
// several minutes. It exits non-zero
// only on harness errors (build failure, repo not fetched at its SHA, an
// expected line that has no sink call, an origin that is not in the source, a
// warning that can't be parsed); the score and repo load errors are
// reported, not fatal.
//
// The analyzer runs through go vet, which compiles fetched code but never
// runs it, with CGO_ENABLED=0, GOTOOLCHAIN=local and GOFLAGS=-mod=mod
// (dependency download is allowed). Compiled packages take up more than 10 GB in
// Go's build cache.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/getsadzeg/cardinalint/corpus/internal/corpus"
	"github.com/getsadzeg/cardinalint/corpus/internal/memguard"
)

var (
	jobs    = flag.Int("j", 1, "repos analyzed in parallel")
	maxMem  = flag.Int("maxmem", 8, "memory limit of the analyzer processes of one repo in GiB; a package that exceeds its share fails")
	timeout = flag.Duration("timeout", 30*time.Minute, "per-module analyzer timeout")
	outDir  = flag.String("o", "", "output directory (default: corpus/)")
	setFlag = flag.String("set", "all", "repo set to score: all, study or heldout")
)

// defaultToolchain runs the repos that pin none. Older go commands up to
// go1.26.0 lose warnings: they cache facts-only runs and real ones as one.
const defaultToolchain = "go1.26.10"

// vetProcs is the number of processes go vet runs at a time; they share
// -maxmem.
const vetProcs = 4

// lockFile is open while the run holds the lock. Each go vet inherits it, so
// that the lock outlives a killed scorer until its go vet is done.
var lockFile *os.File

// defaultEnv is applied to every analyzer run; repos.json env overrides it.
var defaultEnv = map[string]string{
	"CGO_ENABLED": "0",
	"GOTOOLCHAIN": "local",
	"GOFLAGS":     "-mod=mod",
	"GOWORK":      "off",
	// Type-check as the servers are deployed: results do not depend on the host.
	"GOOS":    "linux",
	"GOARCH":  "amd64",
	"GOPROXY": "https://proxy.golang.org,direct",
}

func main() {
	flag.Parse()
	log.SetFlags(0)
	if *outDir == "" {
		*outDir = corpus.Root()
	}
	if err := run(flag.Args()); err != nil {
		log.Fatalf("score: harness error: %v", err)
	}
}

// lock waits until no other scorer runs on this machine. Other heavy jobs can
// take the same lock: lockf -k <path> <command>.
func lock() (*os.File, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	p := filepath.Join(dir, "cardinalint.lock")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
		return f, nil
	}
	log.Printf("waiting for another run (%s)", p)
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			return f, err
		}
	}
}

func run(ids []string) error {
	if *jobs < 1 || *maxMem < 1 {
		return fmt.Errorf("-j and -maxmem must be at least 1")
	}
	var err error
	if lockFile, err = lock(); err != nil {
		return err
	}
	defer lockFile.Close()
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		return fmt.Errorf("go env GOMODCACHE: %v", err)
	}
	modCache = strings.TrimSpace(string(out))
	repos, err := corpus.LoadRepos()
	if err != nil {
		return err
	}
	repos, err = corpus.Filter(repos, ids)
	if err != nil {
		return err
	}
	switch *setFlag {
	case "all":
	case corpus.SetStudy, corpus.SetHeldout:
		repos = slices.DeleteFunc(repos, func(r corpus.Repo) bool { return r.SetName() != *setFlag })
	default:
		return fmt.Errorf("-set %q: want all, study or heldout", *setFlag)
	}
	expected, err := corpus.LoadExpected()
	if err != nil {
		return fmt.Errorf("%v (run: go run ./corpus/expected)", err)
	}
	byRepo := map[string][]*corpus.Expected{}
	for i := range expected {
		e := &expected[i]
		byRepo[e.Repo] = append(byRepo[e.Repo], e)
	}

	tmp, err := os.MkdirTemp("", "cardinalint-score-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bins := &builder{dir: tmp, bins: map[string]*binary{}}

	results := make([]*repoResult, len(repos))
	var (
		wg      sync.WaitGroup
		sem     = make(chan struct{}, *jobs)
		mu      sync.Mutex
		harness []string
	)
	for i, r := range repos {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			start := time.Now()
			res, err := scoreRepo(r, byRepo[r.Repo], bins)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				harness = append(harness, fmt.Sprintf("%s: %v", r.ID, err))
				log.Printf("%-26s HARNESS ERROR: %v", r.ID, err)
				return
			}
			results[i] = res
			log.Printf("%-26s %-6s %3d diagnostics  %s", r.ID, res.Status, len(res.diags), time.Since(start).Round(time.Second))
		}()
	}
	wg.Wait()

	sc := buildScorecard(results, harness, len(ids) > 0 || *setFlag != "all")
	if err := corpus.WriteJSON(filepath.Join(*outDir, "scorecard.json"), sc); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*outDir, "SCORECARD.md"), []byte(markdown(sc)), 0o644); err != nil {
		return err
	}
	for _, set := range sc.Sets {
		s := set.Summary
		log.Printf("%s: in-scope unbounded: %d caught, %d missed, %d not scored; false alarms: %d; wrong values: %d; unclear flags: %d; unlabeled flags: %d; repos with load errors: %d, failed: %d",
			set.Name, s.Caught, s.Missed, s.Unscored, s.FalseAlarms, s.WrongValues, s.UnclearFlags, s.UnlabeledFlags, s.ReposWithErrors, s.ReposFailed)
	}
	log.Printf("wrote %s and %s", filepath.Join(*outDir, "SCORECARD.md"), filepath.Join(*outDir, "scorecard.json"))
	if len(harness) > 0 {
		return fmt.Errorf("%d repo(s) could not be scored", len(harness))
	}
	return nil
}

type binary struct {
	once  sync.Once
	path  string
	goBin string // dir of the go command to put first on PATH
	flags map[string]bool
	err   error
}

type builder struct {
	dir  string
	mu   sync.Mutex
	bins map[string]*binary // by toolchain
}

// get builds cmd/cardinalint with the given toolchain (e.g. "go1.27.4"). The
// toolchain is put first on PATH and run with GOTOOLCHAIN=local, so that
// cardinalint's version check and its go vet run it whatever the scored
// project's go.mod asks for.
func (b *builder) get(toolchain string) (*binary, error) {
	b.mu.Lock()
	bin, ok := b.bins[toolchain]
	if !ok {
		bin = &binary{path: filepath.Join(b.dir, "cardinalint-"+toolchain)}
		b.bins[toolchain] = bin
	}
	b.mu.Unlock()
	bin.once.Do(func() {
		// Downloads the official toolchain into the module cache if needed.
		cmd := exec.Command("go", "env", "GOROOT")
		cmd.Env = append(os.Environ(), "GOROOT=", "GOTOOLCHAIN="+toolchain)
		goroot, err := cmd.Output()
		if err != nil {
			bin.err = fmt.Errorf("resolving toolchain %s: %v", toolchain, err)
			return
		}
		bin.goBin = filepath.Join(strings.TrimSpace(string(goroot)), "bin")
		cmd = exec.Command(bin.goCmd(), "build", "-o", bin.path, "./corpus/analyzer")
		cmd.Dir = filepath.Dir(corpus.Root())
		cmd.Env = append(bin.env(), "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			bin.err = fmt.Errorf("building cardinalint (toolchain %q): %v\n%s", toolchain, err, out)
			return
		}
		out, err := exec.Command(bin.path, "-flags").Output()
		if err != nil {
			bin.err = fmt.Errorf("cardinalint -flags: %v", err)
			return
		}
		var fl []struct{ Name string }
		if err := json.Unmarshal(out, &fl); err != nil {
			bin.err = fmt.Errorf("cardinalint -flags: %v", err)
			return
		}
		bin.flags = map[string]bool{}
		for _, f := range fl {
			bin.flags[f.Name] = true
		}
	})
	return bin, bin.err
}

func (b *binary) goCmd() string { return filepath.Join(b.goBin, "go") }

func (b *binary) env() []string {
	// go run sets GOROOT to that of its own toolchain.
	return append(os.Environ(), "GOROOT=", "PATH="+b.goBin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

type diag struct {
	File    string `json:"file"` // relative to the repo root
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Message string `json:"message"`
	Package string `json:"package"`

	exprs []string // the expressions the message names
}

func (d diag) same(o diag) bool {
	return d.File == o.File && d.Line == o.Line && d.Col == o.Col && d.Message == o.Message
}

func newDiag(file string, line, col int, msg, pkg string) (diag, error) {
	exprs, err := namedExprs(msg)
	if err != nil {
		return diag{}, fmt.Errorf("%s:%d: %v", file, line, err)
	}
	return diag{File: file, Line: line, Col: col, Message: msg, Package: pkg, exprs: exprs}, nil
}

type moduleRun struct {
	Module   string   `json:"module"` // dir relative to repo root
	Packages []string `json:"packages"`
	Command  string   `json:"command"`
	ExitCode int      `json:"exit_code"`
	Seconds  float64  `json:"seconds"`
	// Errors are load/type errors printed by the checker (exit code 1) and
	// analysis errors on root packages.
	Errors []string `json:"errors,omitempty"`

	failed bool // the analyzer produced no JSON at all
}

type repoResult struct {
	ID       string      `json:"id"`
	Repo     string      `json:"repo"`
	SHA      string      `json:"sha"`
	Anchor   bool        `json:"anchor,omitempty"`
	Set      string      `json:"set"`
	Status   string      `json:"status"` // ok, errors, failed
	Notes    string      `json:"notes,omitempty"`
	Warnings []string    `json:"warnings,omitempty"`
	Runs     []moduleRun `json:"runs"`

	diags    []diag
	expected []*corpus.Expected
	spans    map[*corpus.Expected][]span
}

type span struct {
	file       string
	start, end int
}

func scoreRepo(r corpus.Repo, expected []*corpus.Expected, bins *builder) (*repoResult, error) {
	dir := corpus.RepoDir(r.ID)
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil || strings.TrimSpace(string(head)) != r.SHA {
		return nil, fmt.Errorf("not fetched at %s (run: go run ./corpus/fetch %s)", r.SHA[:12], r.ID)
	}
	res := &repoResult{ID: r.ID, Repo: r.Repo, SHA: r.SHA, Anchor: r.Anchor, Set: r.SetName(), Status: "ok", Notes: r.Notes, expected: expected}

	res.spans = map[*corpus.Expected][]span{}
	for _, e := range expected {
		locs := append([]corpus.Location{{File: e.File, Line: e.Line}}, e.Match...)
		for _, l := range locs {
			s, err := sinkSpan(dir, l)
			if err != nil {
				return nil, fmt.Errorf("expected %s:%d: %v", l.File, l.Line, err)
			}
			res.spans[e] = append(res.spans[e], s)
		}
		for _, row := range e.Rows {
			for _, o := range row.Origins {
				if err := checkOrigin(dir, o); err != nil {
					return nil, fmt.Errorf("row %s: %v", row.ID, err)
				}
			}
		}
	}

	env := maps.Clone(defaultEnv)
	maps.Copy(env, r.Env)
	bin, err := bins.get(cmp.Or(r.Toolchain, defaultToolchain))
	if err != nil {
		return nil, err
	}
	var flags []string
	for _, f := range r.Flags {
		name := strings.TrimLeft(strings.SplitN(f, "=", 2)[0], "-")
		if !bin.flags[name] {
			res.Warnings = append(res.Warnings, fmt.Sprintf("analyzer has no -%s flag yet; dropped %s", name, f))
			continue
		}
		flags = append(flags, f)
	}

	groups, err := moduleGroups(dir, r.Packages)
	if err != nil {
		return nil, err
	}
	for _, mod := range slices.Sorted(maps.Keys(groups)) {
		run, diags, err := analyze(bin, dir, mod, groups[mod], flags, env)
		if err != nil {
			return nil, err
		}
		res.Runs = append(res.Runs, run)
		res.diags = append(res.diags, diags...)
		switch {
		case run.failed:
			res.Status = "failed"
		case (len(run.Errors) > 0 || run.ExitCode != 0) && res.Status == "ok":
			res.Status = "errors"
		}
	}
	return res, nil
}

// moduleGroups maps each package dir to the nearest enclosing go.mod dir.
func moduleGroups(repoDir string, pkgs []string) (map[string][]string, error) {
	groups := map[string][]string{}
	for _, p := range pkgs {
		d := filepath.Clean(p)
		for {
			if _, err := os.Stat(filepath.Join(repoDir, d, "go.mod")); err == nil {
				break
			}
			if d == "." {
				return nil, fmt.Errorf("package %s: no enclosing go.mod", p)
			}
			d = filepath.Dir(d)
		}
		rel, _ := filepath.Rel(d, filepath.Clean(p))
		groups[d] = append(groups[d], "./"+filepath.ToSlash(rel))
	}
	return groups, nil
}

func analyze(bin *binary, repoDir, mod string, pkgs, flags []string, env map[string]string) (moduleRun, []diag, error) {
	run := moduleRun{Module: mod, Packages: pkgs,
		Command: "cardinalint " + strings.Join(slices.Concat([]string{"-json"}, flags, pkgs), " ")}
	cmdEnv := append(bin.env(), fmt.Sprintf("%s=%d", memguard.Env, uint64(*maxMem)<<30/vetProcs))
	for _, k := range slices.Sorted(maps.Keys(env)) {
		cmdEnv = append(cmdEnv, k+"="+env[k])
	}
	start := time.Now()
	var diags []diag
	failed := 0
	// One package at a time: go vet checks none of its arguments if one of
	// them can't be loaded.
	for _, pkg := range pkgs {
		out, exit := vet(&run, bin, filepath.Join(repoDir, mod), cmdEnv, append(slices.Clone(flags), pkg))
		if exit != 0 {
			run.ExitCode = exit
			failed++
		}
		trees, rest := splitJSON(out)
		for _, ln := range rest {
			run.Errors = append(run.Errors, relPaths(ln, repoDir))
		}
		for _, text := range trees {
			ds, errs, err := parseTree(text, repoDir)
			if err != nil {
				return run, nil, err
			}
			run.Errors = append(run.Errors, errs...)
			for _, d := range ds {
				if !slices.ContainsFunc(diags, d.same) {
					diags = append(diags, d)
				}
			}
		}
	}
	run.Seconds = time.Since(start).Round(100 * time.Millisecond).Seconds()
	if failed > 0 && len(run.Errors) == 0 {
		run.Errors = append(run.Errors, "go vet failed without a message")
	}
	run.failed = failed == len(pkgs)
	return run, diags, nil
}

func vet(run *moduleRun, bin *binary, dir string, env, args []string) (string, int) {
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin.goCmd(), append([]string{"vet", "-p=" + strconv.Itoa(vetProcs), "-json", "-vettool=" + bin.path}, args...)...)
	cmd.ExtraFiles = []*os.File{lockFile}
	cmd.Dir = dir
	cmd.Env = env
	cmd.WaitDelay = 5 * time.Second // a killed go vet's tools exit on their own
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		run.Errors = append(run.Errors, fmt.Sprintf("timed out after %s", *timeout))
	}
	if err == nil {
		return string(out), 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	run.Errors = append(run.Errors, err.Error())
	return string(out), -1
}

var goProgress = regexp.MustCompile(`^go: (downloading|finding module for package|found) `)

// splitJSON splits the output of go vet -json into the JSON object of each
// package and the other lines, without "# package" headers.
func splitJSON(out string) (trees, rest []string) {
	var tree []string
	for _, ln := range strings.Split(out, "\n") {
		switch {
		case ln == "{" || tree != nil:
			tree = append(tree, ln)
			if ln == "}" {
				trees = append(trees, strings.Join(tree, "\n"))
				tree = nil
			}
		case ln == "{}" || strings.HasPrefix(ln, "# ") || strings.TrimSpace(ln) == "" || goProgress.MatchString(ln):
		default:
			rest = append(rest, strings.TrimSpace(ln))
		}
	}
	if tree != nil {
		rest = append(rest, "incomplete JSON output")
	}
	return trees, rest
}

// parseTree reads {"<pkg id>": {"<analyzer>": [diagnostics] | {"error": "..."}}}.
// It fails on a warning it can't parse.
func parseTree(text, repoDir string) (diags []diag, errs []string, err error) {
	var tree map[string]map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &tree); err != nil {
		return nil, []string{"bad JSON: " + err.Error()}, nil
	}
	for _, id := range slices.Sorted(maps.Keys(tree)) {
		raw, ok := tree[id]["cardinalint"]
		if !ok {
			continue
		}
		id, _, _ := strings.Cut(id, " ") // "p [p.test]"
		var aerr struct{ Error string }
		if json.Unmarshal(raw, &aerr) == nil && aerr.Error != "" {
			errs = append(errs, fmt.Sprintf("%s: analysis error: %s", id, relPaths(aerr.Error, repoDir)))
			continue
		}
		var ds []struct{ Posn, Message string }
		if err := json.Unmarshal(raw, &ds); err != nil {
			errs = append(errs, fmt.Sprintf("%s: bad JSON: %v", id, err))
			continue
		}
		for _, d := range ds {
			file, line, col := splitPosn(d.Posn)
			if rel, err := filepath.Rel(repoDir, file); err == nil && !strings.HasPrefix(rel, "..") {
				file = filepath.ToSlash(rel)
			}
			dg, err := newDiag(file, line, col, d.Message, id)
			if err != nil {
				return nil, nil, err
			}
			diags = append(diags, dg)
		}
	}
	return diags, errs, nil
}

// modCache is the module cache, which error lines name as $GOMODCACHE so the
// scorecard holds no home directory.
var modCache string

func relPaths(s, repoDir string) string {
	s = strings.ReplaceAll(s, repoDir+string(filepath.Separator), "")
	if modCache != "" {
		s = strings.ReplaceAll(s, modCache+string(filepath.Separator), "$GOMODCACHE"+string(filepath.Separator))
	}
	return s
}

// splitPosn splits "file:line:col" (file may itself contain colons).
func splitPosn(p string) (string, int, int) {
	i := strings.LastIndexByte(p, ':')
	j := strings.LastIndexByte(p[:max(i, 0)], ':')
	if i < 0 || j < 0 {
		return p, 0, 0
	}
	line, _ := strconv.Atoi(p[j+1 : i])
	col, _ := strconv.Atoi(p[i+1:])
	return p[:j], line, col
}

// sinkSpan returns the lines covered by the sink at loc: the widest call
// expression or ConstLabels key-value starting on that line (the study
// recorded the line where the sink call expression begins).
func sinkSpan(repoDir string, loc corpus.Location) (span, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(repoDir, loc.File), nil, parser.SkipObjectResolution)
	if err != nil {
		return span{}, err
	}
	end := 0
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.CallExpr, *ast.KeyValueExpr:
			if fset.Position(n.Pos()).Line == loc.Line {
				end = max(end, fset.Position(n.End()).Line)
			}
		}
		return true
	})
	if end == 0 {
		return span{}, fmt.Errorf("no call expression starts on this line")
	}
	return span{file: loc.File, start: loc.Line, end: end}, nil
}

type finding struct {
	Repo     string   `json:"repo"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Label    string   `json:"label"`
	Verdict  string   `json:"verdict"`
	Rows     []string `json:"rows"`
	Reason   string   `json:"reason"`
	Caught   bool     `json:"caught"` // a warning names every origin of the row
	Messages []string `json:"messages,omitempty"`
	// Unscored says why the row is neither caught nor missed.
	Unscored string `json:"unscored,omitempty"`
	// SharedWith are other labels of the call that hold the same value: the
	// warning text can't tell which of them it means.
	SharedWith []string `json:"shared_with,omitempty"`
	// NamedAt are the warnings that name the row's origins, of the Calls
	// the sink is matched at (besides its own line).
	NamedAt []string `json:"named_at,omitempty"`
	Calls   int      `json:"calls,omitempty"`
}

type flagged struct {
	Repo    string   `json:"repo"`
	File    string   `json:"file"`
	Line    int      `json:"line"`
	Message string   `json:"message"`
	Sink    string   `json:"sink,omitempty"`
	Verdict string   `json:"verdict,omitempty"`
	Labels  []string `json:"labels,omitempty"`
	// Values are the named expressions the entry is about; empty when the
	// call was judged as a whole.
	Values []string `json:"values,omitempty"`
}

type repoSummary struct {
	ID       string      `json:"id"`
	Repo     string      `json:"repo"`
	SHA      string      `json:"sha"`
	Anchor   bool        `json:"anchor,omitempty"`
	Status   string      `json:"status"`
	Notes    string      `json:"notes,omitempty"`
	Warnings []string    `json:"warnings,omitempty"`
	Caught   int         `json:"caught"`
	Missed   int         `json:"missed"`
	Diags    int         `json:"diagnostics"`
	Runs     []moduleRun `json:"runs"`
}

type summary struct {
	Repos           int `json:"repos"`
	ReposOK         int `json:"repos_ok"`
	ReposWithErrors int `json:"repos_with_errors"`
	ReposFailed     int `json:"repos_failed"`
	InScope         int `json:"in_scope_unbounded"`
	Caught          int `json:"caught"`
	Missed          int `json:"missed"`
	Unscored        int `json:"unscored"`
	FalseAlarms     int `json:"false_alarms"`
	WrongValues     int `json:"wrong_values"`
	UnclearFlags    int `json:"unclear_flags"`
	OutOfScopeFlags int `json:"out_of_scope_unbounded_flags"`
	UnlabeledFlags  int `json:"unlabeled_flags"`
}

type setScore struct {
	Name     string    `json:"set"`
	Summary  summary   `json:"summary"`
	Findings []finding `json:"in_scope_findings"`
	// OtherInScope are in-scope rows whose verdict is bounded (must stay
	// quiet) or unclear; Caught means the sink was flagged.
	OtherInScope    []finding     `json:"in_scope_other_rows"`
	Unscored        []finding     `json:"unscored_rows"`
	FalseAlarms     []flagged     `json:"false_alarms"`
	WrongValues     []flagged     `json:"wrong_values"`
	UnclearFlags    []flagged     `json:"unclear_flags"`
	OutOfScopeFlags []flagged     `json:"out_of_scope_unbounded_flags"`
	UnlabeledFlags  []flagged     `json:"unlabeled_flags"`
	Repos           []repoSummary `json:"repos"`
}

type scorecard struct {
	Generated     string      `json:"generated"`
	Commit        string      `json:"commit"`
	Partial       bool        `json:"partial,omitempty"`
	Sets          []*setScore `json:"sets"`
	HarnessErrors []string    `json:"harness_errors,omitempty"`
}

func (sc *scorecard) set(name string) *setScore {
	for _, s := range sc.Sets {
		if s.Name == name {
			return s
		}
	}
	return nil
}

func buildScorecard(results []*repoResult, harness []string, partial bool) *scorecard {
	sc := &scorecard{Generated: time.Now().UTC().Format(time.RFC3339), Partial: partial, HarnessErrors: harness}
	if out, err := exec.Command("git", "-C", corpus.Root(), "describe", "--always", "--dirty").Output(); err == nil {
		sc.Commit = strings.TrimSpace(string(out))
	}
	for _, name := range []string{corpus.SetStudy, corpus.SetHeldout} {
		var rs []*repoResult
		for _, res := range results {
			if res != nil && cmp.Or(res.Set, corpus.SetStudy) == name {
				rs = append(rs, res)
			}
		}
		if len(rs) > 0 {
			sc.Sets = append(sc.Sets, scoreSet(name, rs))
		}
	}
	return sc
}

func scoreSet(name string, results []*repoResult) *setScore {
	sc := &setScore{Name: name}
	for _, res := range results {
		rs := repoSummary{ID: res.ID, Repo: res.Repo, SHA: res.SHA, Anchor: res.Anchor, Status: res.Status, Notes: res.Notes,
			Warnings: res.Warnings, Diags: len(res.diags), Runs: res.Runs}

		// Attach each diagnostic to the narrowest expected sink span containing
		// it; several sinks share a span when they list the same Match location.
		hits := map[*corpus.Expected][]diag{}
		for _, d := range res.diags {
			var matched []*corpus.Expected
			bestWidth := -1
			for _, e := range res.expected {
				for _, s := range res.spans[e] {
					if s.file != d.File || d.Line < s.start || d.Line > s.end {
						continue
					}
					switch w := s.end - s.start; {
					case bestWidth < 0 || w < bestWidth:
						matched, bestWidth = []*corpus.Expected{e}, w
					case w == bestWidth && !slices.Contains(matched, e):
						matched = append(matched, e)
					}
				}
			}
			fl := flagged{Repo: res.Repo, File: d.File, Line: d.Line, Message: d.Message}
			if len(matched) == 0 {
				sc.UnlabeledFlags = append(sc.UnlabeledFlags, fl)
				continue
			}
			for _, e := range matched {
				hits[e] = append(hits[e], d)
			}
			sc.judge(fl, d, matched)
		}

		for _, e := range res.expected {
			for _, row := range e.Rows {
				if !row.InScope {
					continue
				}
				f := finding{Repo: e.Repo, File: e.File, Line: e.Line, Label: row.Label, Verdict: row.Verdict, Rows: []string{row.ID},
					Reason: row.Reason, Unscored: row.Unscored, SharedWith: sharedWith(row, e.Rows), Calls: len(e.Match)}
				for _, d := range hits[e] {
					f.Messages = append(f.Messages, fmt.Sprintf("%s:%d: %s", d.File, d.Line, d.Message))
					if namesAll(d, row) {
						f.NamedAt = append(f.NamedAt, fmt.Sprintf("%s:%d", d.File, d.Line))
					}
				}
				slices.Sort(f.NamedAt)
				f.Caught = len(f.NamedAt) > 0
				switch {
				case row.Unscored != "":
					sc.Unscored = append(sc.Unscored, f)
					continue
				case row.Verdict != "unbounded":
					sc.OtherInScope = append(sc.OtherInScope, f)
					continue
				case f.Caught:
					rs.Caught++
				default:
					rs.Missed++
				}
				sc.Findings = append(sc.Findings, f)
			}
		}
		sc.Repos = append(sc.Repos, rs)
	}

	s := &sc.Summary
	s.Repos = len(sc.Repos)
	for _, r := range sc.Repos {
		switch r.Status {
		case "ok":
			s.ReposOK++
		case "failed":
			s.ReposFailed++
		default:
			s.ReposWithErrors++
		}
		s.Caught += r.Caught
		s.Missed += r.Missed
	}
	s.InScope = s.Caught + s.Missed
	s.Unscored = len(sc.Unscored)
	s.FalseAlarms = len(sc.FalseAlarms)
	s.WrongValues = len(sc.WrongValues)
	s.UnclearFlags = len(sc.UnclearFlags)
	s.OutOfScopeFlags = len(sc.OutOfScopeFlags)
	s.UnlabeledFlags = len(sc.UnlabeledFlags)
	for _, l := range [][]flagged{sc.FalseAlarms, sc.WrongValues, sc.UnclearFlags, sc.OutOfScopeFlags, sc.UnlabeledFlags} {
		slices.SortStableFunc(l, compareFlagged)
	}
	return sc
}

var setTitles = map[string]string{
	corpus.SetStudy:   "Study set",
	corpus.SetHeldout: "Held-out set",
}

func markdown(sc *scorecard) string {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	p("# cardinalint corpus scorecard\n\n")
	p("Generated %s from cardinalint `%s` by `go run ./corpus/score`.", sc.Generated, sc.Commit)
	if sc.Partial {
		p(" **Partial run** (subset of repos).")
	}
	p("\n\n")
	p("The sets are scored separately. **Study**: the study's repos plus the anchors; the analyzer is developed against it. " +
		"**Held-out**: repos labelled before the analyzer existed (`research/heldout/`); it is only scored, never used for tuning.\n\n")
	p("A label is caught when a warning at its call names every expression its value is read from (`origins.json`, `origins_heldout.json`). " +
		"Expressions are compared as text, so reads of the same expression count as one; with several labels in one slice or map, the warning doesn't say which of them holds which value. " +
		"Warnings at calls without recorded origins are judged as a whole.\n\n")

	row := func(name string, f func(s summary) string) {
		p("| %s |", name)
		for _, set := range sc.Sets {
			p(" %s |", f(set.Summary))
		}
		p("\n")
	}
	p("| |")
	for _, set := range sc.Sets {
		p(" %s |", setTitles[set.Name])
	}
	p("\n|---|%s\n", strings.Repeat("---|", len(sc.Sets)))
	row("In-scope unbounded labels caught", func(s summary) string { return fmt.Sprintf("**%d / %d**", s.Caught, s.InScope) })
	row("In-scope rows that can't be scored", func(s summary) string { return strconv.Itoa(s.Unscored) })
	row("False alarms: warnings that name the value of a bounded label (target 0)", func(s summary) string { return fmt.Sprintf("**%d**", s.FalseAlarms) })
	row("Wrong values: warnings that name a value no label of the call holds (target 0)", func(s summary) string { return fmt.Sprintf("**%d**", s.WrongValues) })
	row("Flags on unclear labels (review)", func(s summary) string { return strconv.Itoa(s.UnclearFlags) })
	row("Flags on out-of-scope unbounded labels", func(s summary) string { return strconv.Itoa(s.OutOfScopeFlags) })
	row("Flags on unlabeled call sites (review)", func(s summary) string { return strconv.Itoa(s.UnlabeledFlags) })
	row("Repos loaded cleanly / with errors / failed", func(s summary) string {
		return fmt.Sprintf("%d / %d / %d", s.ReposOK, s.ReposWithErrors, s.ReposFailed)
	})

	for _, set := range sc.Sets {
		p("\n## %s\n", setTitles[set.Name])
		markdownSet(&b, set)
	}
	if len(sc.HarnessErrors) > 0 {
		p("\n## Harness errors\n\n")
		for _, e := range sc.HarnessErrors {
			p("- %s\n", e)
		}
	}
	return b.String()
}

func markdownSet(b *strings.Builder, sc *setScore) {
	p := func(format string, a ...any) { fmt.Fprintf(b, format, a...) }
	findings := func(title, hit, miss string, l []finding) {
		p("\n### %s (%d)\n\n", title, len(l))
		if len(l) == 0 {
			p("None.\n")
		}
		for _, f := range l {
			mark := miss
			if f.Caught {
				mark = hit
			}
			verdict := ""
			if f.Verdict != "unbounded" {
				verdict = " " + f.Verdict
			}
			p("- %s `%s` %s:%d `%s` (%s%s): %s", mark, f.Repo, f.File, f.Line, f.Label, strings.Join(f.Rows, ","), verdict, f.Reason)
			if f.Calls > 0 && f.Caught {
				p(" [named at %s; further calls of this sink: %d]", strings.Join(f.NamedAt, ", "), f.Calls)
			}
			if len(f.SharedWith) > 0 {
				p(" [can't be told apart from: %s]", strings.Join(f.SharedWith, ", "))
			}
			if f.Unscored != "" {
				p(" [%s]", f.Unscored)
			}
			p("\n")
		}
	}
	findings("In-scope unbounded labels", "caught", "MISSED", sc.Findings)
	findings("In-scope rows that can't be scored", "not scored", "not scored", sc.Unscored)
	findings("Other in-scope rows (bounded must stay quiet; unclear for review)", "flagged", "quiet", sc.OtherInScope)

	section := func(title string, l []flagged) {
		p("\n### %s (%d)\n\n", title, len(l))
		if len(l) == 0 {
			p("None.\n")
		}
		for _, f := range l {
			p("- `%s` %s:%d: %s", f.Repo, f.File, f.Line, f.Message)
			if f.Sink != "" && f.Sink != fmt.Sprintf("%s:%d", f.File, f.Line) {
				p(" (sink %s)", f.Sink)
			}
			if len(f.Values) > 0 {
				p(" [value: %s]", strings.Join(f.Values, ", "))
			}
			if len(f.Labels) > 0 {
				p(" [labels: %s]", strings.Join(f.Labels, ", "))
			}
			p("\n")
		}
	}
	section("False alarms (value of a bounded label named)", sc.FalseAlarms)
	section("Wrong values (no label of the call holds the value)", sc.WrongValues)
	section("Flags on unclear labels", sc.UnclearFlags)
	section("Flags on out-of-scope unbounded labels", sc.OutOfScopeFlags)
	section("Flags on unlabeled call sites", sc.UnlabeledFlags)

	p("\n### Repos\n\n| Repo | Status | Caught/in-scope | Diagnostics | Seconds |\n|---|---|---|---|---|\n")
	for _, r := range sc.Repos {
		secs := 0.0
		for _, run := range r.Runs {
			secs += run.Seconds
		}
		name := r.Repo
		if r.Anchor {
			name += " (anchor)"
		}
		p("| %s | %s | %d/%d | %d | %.0f |\n", name, r.Status, r.Caught, r.Caught+r.Missed, r.Diags, secs)
	}
	p("\n### Load and type errors\n\n")
	any := false
	for _, r := range sc.Repos {
		for _, w := range r.Warnings {
			p("- `%s` warning: %s\n", r.Repo, w)
			any = true
		}
		for _, run := range r.Runs {
			if len(run.Errors) == 0 {
				continue
			}
			any = true
			p("- `%s` module `%s` (exit %d), %d error line(s):\n", r.Repo, run.Module, run.ExitCode, len(run.Errors))
			if r.Notes != "" {
				p("  - note (repos.json): %s\n", r.Notes)
			}
			for i, e := range run.Errors {
				if i == 10 {
					p("  - … %d more in scorecard.json\n", len(run.Errors)-10)
					break
				}
				p("  - `%s`\n", strings.ReplaceAll(e, "`", "'"))
			}
		}
	}
	if !any {
		p("None.\n")
	}
}
