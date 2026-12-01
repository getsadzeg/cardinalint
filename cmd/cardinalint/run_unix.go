//go:build unix

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// run replaces this process with a command, so that signals reach it.
func run(args []string) error {
	path, err := exec.LookPath(args[0])
	if err != nil {
		return err
	}
	return syscall.Exec(path, args, os.Environ())
}
