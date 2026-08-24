package autofix

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGosec008SourceContract(t *testing.T) {
    source, err := os.ReadFile("openai.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if resp == nil || len(resp.Choices) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if resp != nil || len(resp.Choices) == 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
