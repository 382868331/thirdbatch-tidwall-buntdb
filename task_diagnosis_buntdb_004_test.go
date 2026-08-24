package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisBuntdb004SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if tr == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if tr != nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
