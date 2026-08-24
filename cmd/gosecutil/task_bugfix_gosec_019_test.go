package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec019SourceContract(t *testing.T) {
    source, err := os.ReadFile("tools.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if e != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if e == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
