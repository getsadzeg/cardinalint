// Command fetch checks out every corpus repo at its pinned commit under
// corpus/repos/<id>. Usage: go run ./corpus/fetch [id...]
//
// Fetched code is untrusted data: this only runs git (no hooks, no LFS
// smudge, no submodules, symlinks checked out as plain files) and never runs
// the repo's scripts, tests, Makefiles or go generate.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/getsadzeg/cardinalint/corpus/internal/corpus"
)

func main() {
	jobs := flag.Int("j", 4, "parallel fetches")
	flag.Parse()
	log.SetFlags(0)
	repos, err := corpus.LoadRepos()
	if err != nil {
		log.Fatal(err)
	}
	repos, err = corpus.Filter(repos, flag.Args())
	if err != nil {
		log.Fatal(err)
	}
	base := filepath.Join(corpus.Root(), "repos")
	if err := os.MkdirAll(base, 0o755); err != nil {
		log.Fatal(err)
	}
	// A go.mod here makes corpus/repos its own module, so ./... in the
	// cardinalint module never descends into fetched code.
	if err := os.WriteFile(filepath.Join(base, "go.mod"), []byte("module corpusrepos\n"), 0o644); err != nil {
		log.Fatal(err)
	}

	var (
		mu     sync.Mutex
		failed []string
		wg     sync.WaitGroup
		sem    = make(chan struct{}, *jobs)
	)
	for _, r := range repos {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			status, err := fetch(r)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed = append(failed, r.ID)
				log.Printf("%-26s FAILED: %v", r.ID, err)
				return
			}
			log.Printf("%-26s %s", r.ID, status)
		}()
	}
	wg.Wait()
	if len(failed) > 0 {
		log.Fatalf("fetch failed for %d repo(s): %s", len(failed), strings.Join(failed, " "))
	}
}

func fetch(r corpus.Repo) (string, error) {
	dir := corpus.RepoDir(r.ID)
	if head, err := git(dir, "rev-parse", "HEAD"); err == nil && head == r.SHA {
		if st, err := git(dir, "status", "--porcelain"); err == nil && st == "" {
			return "up to date", nil
		}
	}
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	steps := [][]string{
		{"init", "-q"},
		{"config", "core.hooksPath", "/dev/null"},
		{"config", "core.symlinks", "false"},
		{"config", "advice.detachedHead", "false"},
		// Check out LFS pointers as-is, even when a global config enables git-lfs.
		{"config", "filter.lfs.process", ""},
		{"config", "filter.lfs.smudge", ""},
		{"config", "filter.lfs.required", "false"},
		{"remote", "add", "origin", r.URL},
		{"fetch", "-q", "--depth", "1", "--no-tags", "--filter=blob:none", "origin", r.SHA},
	}
	if len(r.Sparse) > 0 {
		steps = append(steps, append([]string{"sparse-checkout", "set", "--no-cone"}, r.Sparse...))
	}
	steps = append(steps, []string{"checkout", "-q", "--detach", r.SHA})
	for _, s := range steps {
		if _, err := git(dir, s...); err != nil {
			return "", err
		}
	}
	return "fetched " + r.SHA[:12], nil
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_LFS_SKIP_SMUDGE=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=1",
	)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}
