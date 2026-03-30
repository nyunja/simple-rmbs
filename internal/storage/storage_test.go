package storage

import (
	"os"
	"testing"
)

func TestPagerAndBufferPool(t *testing.T) {
	filename := "test.db"
	defer os.Remove(filename)

	pager, err := NewPager(filename)
	if err != nil {
		t.Fatalf("Failed to create pager: %v", err)
	}

	bpm := NewBufferPoolManager(pager, 2) // Small pool to force evictions

	// Allocate a page
	frame1, err := bpm.AllocatePage()
	if err != nil {
		t.Fatalf("Failed to allocate page: %v", err)
	}
	pageID1 := frame1.PageID
	copy(frame1.Data, []byte("Hello Page 1"))

	// Allocate another
	frame2, err := bpm.AllocatePage()
	if err != nil {
		t.Fatalf("Failed to allocate page: %v", err)
	}
	pageID2 := frame2.PageID
	copy(frame2.Data, []byte("Hello Page 2"))

	// Unpin page 1 and 2
	bpm.UnpinPage(pageID1, true)
	bpm.UnpinPage(pageID2, true)

	// Fetch page 3 (trigger eviction of page 1 or 2)
	frame3, err := bpm.AllocatePage()
	if err != nil {
		t.Fatalf("Failed to allocate page: %v", err)
	}
	bpm.UnpinPage(frame3.PageID, true)

	// Flush and close
	bpm.Close()

	// Re-open and verify
	pager2, _ := NewPager(filename)
	bpm2 := NewBufferPoolManager(pager2, 10)
	f1, _ := bpm2.FetchPage(pageID1)
	if string(f1.Data[:12]) != "Hello Page 1" {
		t.Errorf("Expected 'Hello Page 1', got '%s'", string(f1.Data[:12]))
	}
}

func TestSlottedPage(t *testing.T) {
	data := make([]byte, PageSize)
	sp := NewSlottedPage(data)

	rec1 := []byte("Variable length record 1")
	slot1, err := sp.Insert(rec1)
	if err != nil {
		t.Fatalf("Failed insert 1: %v", err)
	}

	rec2 := []byte("Record 2")
	slot2, err := sp.Insert(rec2)
	if err != nil {
		t.Fatalf("Failed insert 2: %v", err)
	}

	res1, _ := sp.Get(slot1)
	if string(res1) != string(rec1) {
		t.Errorf("Expected %s, got %s", rec1, res1)
	}

	res2, _ := sp.Get(slot2)
	if string(res2) != string(rec2) {
		t.Errorf("Expected %s, got %s", rec2, res2)
	}
}
