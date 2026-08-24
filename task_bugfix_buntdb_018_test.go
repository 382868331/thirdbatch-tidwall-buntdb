package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBuntdb018SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "} else if tx.wc.itercount > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "} else if tx.wc.itercount >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
