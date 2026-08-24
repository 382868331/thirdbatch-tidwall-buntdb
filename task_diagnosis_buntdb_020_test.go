package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisBuntdb020SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "db.persist = path != \":memory:\"") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "db.persist = path == \":memory:\"") {
        t.Fatalf("mutated source contract is still present")
    }
}
