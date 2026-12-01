// Package memguard stops an analyzer process that uses too much memory or
// has lost the go vet that started it.
package memguard

import (
	"fmt"
	"os"
	"runtime/metrics"
	"strconv"
	"time"
)

// Env names the variable that holds the limit in bytes.
const Env = "CARDINALINT_MAX_MEMORY"

// Start watches the process if Env is set.
func Start() error {
	s := os.Getenv(Env)
	if s == "" {
		return nil
	}
	limit, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return fmt.Errorf("%s: %v", Env, err)
	}
	parent := os.Getppid()
	go func() {
		for range time.Tick(50 * time.Millisecond) {
			if n := used(); n > limit {
				exit(fmt.Sprintf("memory limit exceeded: %d MiB used, limit %d MiB", n>>20, limit>>20))
			}
			if os.Getppid() != parent {
				exit("the process that started the analyzer is gone")
			}
		}
	}()
	return nil
}

// used is the memory the Go runtime holds from the OS.
func used() uint64 {
	s := []metrics.Sample{
		{Name: "/memory/classes/total:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
	}
	metrics.Read(s)
	return s[0].Value.Uint64() - s[1].Value.Uint64()
}

func exit(msg string) {
	fmt.Fprintln(os.Stderr, "cardinalint:", msg)
	os.Exit(4)
}
