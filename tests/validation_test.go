package tests

import (
	"os"
	"simple-rdbms/internal/storage"
	"simple-rdbms/internal/table"
	"testing"
)

func TestValidation(t *testing.T) {
	dbFile := "validation.db"
	_ = os.Remove(dbFile)
	defer os.Remove(dbFile)

	pager, _ := storage.NewPager(dbFile)
	bpm := storage.NewBufferPoolManager(pager, 100)

	cols := []table.Column{
		{Name: "id", Type: "INT"},
		{Name: "name", Type: "TEXT"},
	}
	tbl, _ := table.NewTable("test", cols, bpm)

	// Test 1: Successful Insert
	err := tbl.Insert([]interface{}{uint64(1), "Alice"})
	if err != nil {
		t.Fatalf("Expected success, got %v", err)
	}

	// Test 2: Duplicate Key
	err = tbl.Insert([]interface{}{uint64(1), "Bob"})
	if err == nil {
		t.Fatal("Expected error for duplicate key, got nil")
	}

	// Test 3: Schema Mismatch (too few columns)
	err = tbl.Insert([]interface{}{uint64(2)})
	if err == nil {
		t.Fatal("Expected error for schema mismatch (too few cols), got nil")
	}

	// Test 4: Schema Mismatch (too many columns)
	err = tbl.Insert([]interface{}{uint64(2), "Bob", "Extra"})
	if err == nil {
		t.Fatal("Expected error for schema mismatch (too many cols), got nil")
	}

	// Test 5: Row too large (simulated with a very long string)
	longName := make([]byte, 3000)
	for i := range longName {
		longName[i] = 'A'
	}
	err = tbl.Insert([]interface{}{uint64(3), string(longName)})
	if err == nil {
		t.Fatal("Expected error for row too large, got nil")
	}
}
