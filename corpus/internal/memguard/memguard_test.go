package memguard

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("MEMGUARD_CHILD") == "" {
		os.Exit(m.Run())
	}
	if err := Start(); err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	var keep [][]byte
	for len(keep) < 8 {
		b := make([]byte, 32<<20)
		for i := range b {
			b[i] = 1
		}
		keep = append(keep, b)
		time.Sleep(30 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	os.Exit(0 * len(keep))
}

func child(t *testing.T, limit string) (string, int) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "MEMGUARD_CHILD=1", Env+"="+limit)
	out, _ := cmd.CombinedOutput()
	return string(out), cmd.ProcessState.ExitCode()
}

func TestStart(t *testing.T) {
	if out, code := child(t, "134217728"); code != 4 || !strings.Contains(out, "memory limit exceeded") {
		t.Errorf("over the limit: exit %d, %q", code, out)
	}
	if out, code := child(t, "4294967296"); code != 0 {
		t.Errorf("under the limit: exit %d, %q", code, out)
	}
	if out, code := child(t, "8GB"); code != 1 {
		t.Errorf("bad limit: exit %d, %q", code, out)
	}
}

// The shell exits at once, so the child's parent is gone.
func TestParentGone(t *testing.T) {
	cmd := exec.Command("sh", "-c", `"$0" & sleep 0.1`, os.Args[0])
	cmd.Env = append(os.Environ(), "MEMGUARD_CHILD=1", Env+"=4294967296")
	out, err := cmd.CombinedOutput() // waits for the child's stderr to close
	if err != nil || !strings.Contains(string(out), "is gone") {
		t.Errorf("%v, %q", err, out)
	}
}
