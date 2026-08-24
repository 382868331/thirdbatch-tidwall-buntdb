package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBuntdb006SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if prev == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && prev == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
