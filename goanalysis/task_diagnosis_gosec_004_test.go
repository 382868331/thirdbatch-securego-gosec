package goanalysis

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGosec004SourceContract(t *testing.T) {
    source, err := os.ReadFile("analyzer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if int(pos) > file.Base()+file.Size() {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if int(pos) >= file.Base()+file.Size() {") {
        t.Fatalf("mutated source contract is still present")
    }
}
