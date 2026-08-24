package taint

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec006SourceContract(t *testing.T) {
    source, err := os.ReadFile("taint.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if adjustedIdx < len(callArgs) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if adjustedIdx <= len(callArgs) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
