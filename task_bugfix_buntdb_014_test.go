package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBuntdb014SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return ia < ib") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return ia <= ib") {
        t.Fatalf("mutated source contract is still present")
    }
}
