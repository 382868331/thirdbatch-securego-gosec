package goanalysis

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec005SourceContract(t *testing.T) {
    source, err := os.ReadFile("analyzer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if ids := parseRuleIDs(include); len(ids) > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if ids := parseRuleIDs(include); len(ids) >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
