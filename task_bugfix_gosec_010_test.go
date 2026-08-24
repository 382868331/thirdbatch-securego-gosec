package gosec

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec010SourceContract(t *testing.T) {
    source, err := os.ReadFile("analyzer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if pkg == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && pkg == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
