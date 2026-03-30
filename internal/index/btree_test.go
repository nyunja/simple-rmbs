package index

import (
	"os"
	"simple-rdbms/internal/storage"
	"testing"
)

func TestBPlusTree(t *testing.T) {
	filename := "btree_test.db"
	defer os.Remove(filename)

	pager, _ := storage.NewPager(filename)
	bpm := storage.NewBufferPoolManager(pager, 10)
	defer bpm.Close()

	tree := NewBPlusTree(bpm, 0)
	_, err := tree.CreateRoot()
	if err != nil {
		t.Fatalf("Failed to create root: %v", err)
	}

	// Test Insertion
	keys := []uint64{10, 20, 5, 15, 30}
	for _, k := range keys {
		err := tree.Insert(k, k*100)
		if err != nil {
			t.Errorf("Insert failed for key %d: %v", k, err)
		}
	}

	// Test Search
	for _, k := range keys {
		val, err := tree.Search(k)
		if err != nil {
			t.Errorf("Search failed for key %d: %v", k, err)
		}
		if val != k*100 {
			t.Errorf("Expected value %d, got %d for key %d", k*100, val, k)
		}
	}

	// Test Range Search
	results, err := tree.RangeSearch(10, 25)
	if err != nil {
		t.Fatalf("RangeSearch failed: %v", err)
	}
	// Expected: values for 10, 15, 20
	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}
}

func TestBPlusTreeSplitting(t *testing.T) {
	filename := "btree_split_test.db"
	defer os.Remove(filename)

	pager, _ := storage.NewPager(filename)
	bpm := storage.NewBufferPoolManager(pager, 100)
	defer bpm.Close()

	tree := NewBPlusTree(bpm, 0)
	_, _ = tree.CreateRoot()

	// Insert more keys than MaxKeys (100) to trigger split
	for i := uint64(1); i <= 150; i++ {
		err := tree.Insert(i, i*10)
		if err != nil {
			t.Fatalf("Insert failed at %d: %v", i, err)
		}
	}

	// Verify all are searchable
	for i := uint64(1); i <= 150; i++ {
		val, err := tree.Search(i)
		if err != nil {
			t.Fatalf("Search failed at %d after split: %v", i, err)
		}
		if val != i*10 {
			t.Fatalf("Value mismatch at %d: expected %d, got %d", i, i*10, val)
		}
	}
}
