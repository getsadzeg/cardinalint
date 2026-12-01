// Package corpus holds the types shared by the corpus fetch, expected and
// score commands.
package corpus

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Repo is one entry of corpus/repos.json.
type Repo struct {
	ID   string `json:"id"`
	Repo string `json:"repo"` // owner/name, as in research/callsites.csv
	URL  string `json:"url"`
	SHA  string `json:"sha"`
	// Anchor marks a repo added for a known bug rather than by the study's sampling.
	Anchor bool `json:"anchor,omitempty"`
	// Set is SetHeldout for the held-out validation repos; empty means the
	// study set (study repos plus anchors).
	Set string `json:"set,omitempty"`
	// Packages are package directories relative to the repo root. The scorer
	// runs the analyzer from the nearest enclosing module of each one.
	Packages []string `json:"packages"`
	// Flags are extra analyzer flags, such as -sinks.
	Flags []string `json:"flags,omitempty"`
	// Toolchain pins the Go toolchain (e.g. "go1.27.4") used to build the
	// analyzer and load this repo, for go.mod files newer than the local go.
	// Empty means the local go.
	Toolchain string `json:"toolchain,omitempty"`
	// Env overrides the scorer's default environment for this repo.
	Env map[string]string `json:"env,omitempty"`
	// Sparse, when set, limits the checkout to these non-cone sparse-checkout patterns.
	Sparse []string `json:"sparse,omitempty"`
	Notes  string   `json:"notes,omitempty"`
}

// The two scored sets. The study set (research/callsites.csv plus anchors)
// is what the analyzer is developed against; the held-out set
// (research/heldout/) is only scored, never used for tuning.
const (
	SetStudy   = "study"
	SetHeldout = "heldout"
)

// SetName returns the repo's set, SetStudy when unset.
func (r Repo) SetName() string {
	if r.Set == "" {
		return SetStudy
	}
	return r.Set
}

// Location is a file:line in a repo.
type Location struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// Origin is an expression that reads a label's value from the request. The
// scorer checks that it is in the pinned source at File:Line.
type Origin struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Expr string `json:"expr"`
}

// Row is one study row (or anchor row) attached to an expected location.
type Row struct {
	// S<n> = data row n of research/callsites.csv; A<n> = anchor;
	// H<n> / HS<n> = data row n of research/heldout/callsites.csv / callsites_supplement.csv.
	ID       string `json:"id"`
	Label    string `json:"label"`
	Origin   string `json:"origin"`
	Detail   string `json:"detail,omitempty"`
	Verdict  string `json:"verdict"` // bounded, unbounded, unclear
	InScope  bool   `json:"in_scope"`
	Reason   string `json:"reason"`
	StudyWhy string `json:"study_reason,omitempty"`
	// Origins are the reads that a warning has to name to count for this
	// row (origins.json, origins_heldout.json). A row of unknown origin has
	// none.
	Origins []Origin `json:"origins,omitempty"`
	// Unscored says why an in-scope row can't be scored, if it can't.
	Unscored string `json:"unscored,omitempty"`
	// Disputed says why a row the study labelled bounded counts as unclear.
	Disputed string `json:"disputed,omitempty"`
}

// Expected is one sink location with the rows the study recorded there.
type Expected struct {
	Repo    string `json:"repo"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	SinkAPI string `json:"sink_api"`
	// Verdict is the worst verdict among Rows (unbounded > unclear > bounded).
	Verdict string `json:"verdict"`
	// Set is SetHeldout for held-out sinks, empty for the study set.
	Set string `json:"set,omitempty"`
	// InScope is true when at least one row is in v1 scope.
	InScope bool `json:"in_scope"`
	// Match lists further locations where a diagnostic also counts for this
	// sink, e.g. the call of a configured -sinks interface method.
	Match []Location `json:"match,omitempty"`
	Rows  []Row      `json:"rows"`
}

// Root returns the corpus directory (the directory holding this package's
// ../.. sources), so commands work from any working directory.
func Root() string {
	if d := os.Getenv("CORPUS_DIR"); d != "" {
		return d
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("corpus: cannot locate source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// LoadRepos reads corpus/repos.json.
func LoadRepos() ([]Repo, error) {
	var rs []Repo
	if err := readJSON(filepath.Join(Root(), "repos.json"), &rs); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, r := range rs {
		if r.ID == "" || r.URL == "" || len(r.SHA) != 40 || len(r.Packages) == 0 {
			return nil, fmt.Errorf("repos.json: incomplete entry %q", r.ID)
		}
		if seen[r.ID] {
			return nil, fmt.Errorf("repos.json: duplicate id %q", r.ID)
		}
		seen[r.ID] = true
	}
	return rs, nil
}

// Expected files, relative to Root: the study set (with anchors) and the
// held-out set are kept apart so tuning work only needs to read the first.
const (
	ExpectedFile        = "expected.json"
	ExpectedHeldoutFile = "expected_heldout.json"
)

// LoadExpected reads corpus/expected.json and corpus/expected_heldout.json.
func LoadExpected() ([]Expected, error) {
	var all []Expected
	for _, f := range []string{ExpectedFile, ExpectedHeldoutFile} {
		var es []Expected
		if err := readJSON(filepath.Join(Root(), f), &es); err != nil {
			return nil, err
		}
		all = append(all, es...)
	}
	return all, nil
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// WriteJSON writes v as indented JSON.
func WriteJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// RepoDir is where fetch puts a repo.
func RepoDir(id string) string { return filepath.Join(Root(), "repos", id) }

// Filter keeps the repos whose id is in ids (all when ids is empty).
func Filter(rs []Repo, ids []string) ([]Repo, error) {
	if len(ids) == 0 {
		return rs, nil
	}
	byID := map[string]Repo{}
	for _, r := range rs {
		byID[r.ID] = r
	}
	var out []Repo
	for _, id := range ids {
		r, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("unknown repo id %q", id)
		}
		out = append(out, r)
	}
	return out, nil
}
