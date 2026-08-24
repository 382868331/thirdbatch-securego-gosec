package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec018SourceContract(t *testing.T) {
    source, err := os.ReadFile("tlsconfig.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
