package analyzers

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGosec011SourceContract(t *testing.T) {
    source, err := os.ReadFile("slice_bounds.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if lhsBinOp, ok := binop.X.(*ssa.BinOp); ok && (lhsBinOp.Op == token.ADD || lhsBinOp.Op == token.SUB) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if lhsBinOp, ok := binop.X.(*ssa.BinOp); ok && (lhsBinOp.Op == token.ADD && lhsBinOp.Op == token.SUB) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
