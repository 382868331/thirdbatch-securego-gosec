package autofix

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec007SourceContract(t *testing.T) {
    source, err := os.ReadFile("atlas.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if baseURL == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if baseURL != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
