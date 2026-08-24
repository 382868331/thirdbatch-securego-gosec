package gosec

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec003SourceContract(t *testing.T) {
    source, err := os.ReadFile("analyzer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if i.start <= start && i.end >= end || start <= i.start && end >= i.end {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if i.start <= start && i.end > end || start <= i.start && end >= i.end {") {
        t.Fatalf("mutated source contract is still present")
    }
}
