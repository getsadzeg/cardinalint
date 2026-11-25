package plugin

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	p, err := New(map[string]any{"sinks": []any{"example.com/m.T.Observe:1"}})
	if err != nil {
		t.Fatal(err)
	}
	as, err := p.BuildAnalyzers()
	if err != nil || len(as) != 1 || as[0].Name != "cardinalint" {
		t.Fatalf("BuildAnalyzers() = %v, %v", as, err)
	}
	if got := as[0].Flags.Lookup("sinks").Value.String(); got != "example.com/m.T.Observe:1" {
		t.Errorf("sinks = %q", got)
	}
	if _, err := New(nil); err != nil {
		t.Errorf("New(nil): %v", err)
	}
	if _, err := New(map[string]any{"sinks": []any{"Observe:1"}}); err == nil || !strings.Contains(err.Error(), "sinks entry") {
		t.Errorf("invalid entry: err = %v", err)
	}
	if _, err := New(map[string]any{"sink": []any{}}); err == nil {
		t.Error("unknown setting: no error")
	}
}
