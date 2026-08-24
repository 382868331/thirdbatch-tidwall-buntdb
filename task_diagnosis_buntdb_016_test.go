package buntdb

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisBuntdb016SourceContract(t *testing.T) {
    source, err := os.ReadFile("buntdb.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if key[i] >= 'A' && key[i] <= 'Z' {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if key[i] >= 'A' || key[i] <= 'Z' {") {
        t.Fatalf("mutated source contract is still present")
    }
}
