package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBuntdb015SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if tx.wc.rbkeys == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && tx.wc.rbkeys == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
