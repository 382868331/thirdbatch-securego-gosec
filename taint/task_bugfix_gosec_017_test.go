package taint

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec017SourceContract(t *testing.T) {
    source, err := os.ReadFile("taint.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if fn.Signature == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if fn.Signature != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
