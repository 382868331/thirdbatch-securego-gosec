package gosec

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec015SourceContract(t *testing.T) {
    source, err := os.ReadFile("analyzer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if enabled, err := conf.IsGlobalEnabled(Nosec); err == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && enabled, err := conf.IsGlobalEnabled(Nosec); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
