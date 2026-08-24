package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixBuntdb001SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "} else if item.opts == nil || !item.opts.ex {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "} else if item.opts == nil && !item.opts.ex {") {
        t.Fatalf("mutated source contract is still present")
    }
}
