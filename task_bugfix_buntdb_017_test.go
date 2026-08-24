package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBuntdb017SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if less == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && less == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
