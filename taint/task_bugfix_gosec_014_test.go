package taint

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec014SourceContract(t *testing.T) {
    source, err := os.ReadFile("taint.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(srcFuncs) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(srcFuncs) != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
