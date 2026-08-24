package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisBuntdb008SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if item == nil || (item.expired() && !ignore) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if item != nil || (item.expired() && !ignore) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
