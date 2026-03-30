package table

import (
	"encoding/json"
	"fmt"
	"simple-rdbms/internal/index"
	"simple-rdbms/internal/storage"
)

type Column struct {
	Name string
	Type string
}

type TableMetadata struct {
	Name       string
	Columns    []Column
	RootPageID uint32
}

type Table struct {
	Metadata TableMetadata
	Btree    *index.BPlusTree
	Bpm      *storage.BufferPoolManager
}

func NewTable(name string, cols []Column, bpm *storage.BufferPoolManager) (*Table, error) {
	btree := index.NewBPlusTree(bpm, 0)
	rootID, err := btree.CreateRoot()
	if err != nil {
		return nil, err
	}

	metadata := TableMetadata{
		Name:       name,
		Columns:    cols,
		RootPageID: rootID,
	}

	return &Table{
		Metadata: metadata,
		Btree:    btree,
		Bpm:      bpm,
	}, nil
}

func (t *Table) Insert(values []interface{}) error {
	// 1. Schema Validation (Column Count)
	if len(values) != len(t.Metadata.Columns) {
		return fmt.Errorf("schema mismatch: expected %d columns, got %d", len(t.Metadata.Columns), len(values))
	}

	// For simplicity, we assume the first column is uint64 ID (Primary Key)
	id, ok := values[0].(uint64)
	if !ok {
		return fmt.Errorf("primary key must be uint64")
	}

	// 2. Row Size Guard (Preventing Page Overflow)
	rowBytes, _ := json.Marshal(values)
	if len(rowBytes) > 2048 {
		return fmt.Errorf("row size too large (%d bytes, max 2048)", len(rowBytes))
	}

	// Ideally we'd use a separate Pager to store the actual data and the B-Tree just stores pointers.
	// For this challenge, we'll store the data in the B-Tree directly if it fits.
	// (Showing the logic of B-Tree indexing).
	
	// Convert rowBytes to uint64 for the value part? No, that won't work for large data.
	// Let's assume we store the row in a SlottedPage and the B-Tree points to (PageID, SlotID).
	
	// 1. Allocate/Fetch a data page
	dataFrame, err := t.Bpm.AllocatePage() // Trivial: just one data page for now
	if err != nil {
		return err
	}
	sp := storage.NewSlottedPage(dataFrame.Data)
	slotID, err := sp.Insert(rowBytes)
	if err != nil {
		t.Bpm.UnpinPage(dataFrame.PageID, false)
		return err
	}
	
	// Value in B-Tree = PageID << 16 | SlotID
	val := uint64(dataFrame.PageID)<<16 | uint64(slotID)
	
	err = t.Btree.Insert(id, val)
	t.Bpm.UnpinPage(dataFrame.PageID, true)
	
	return err
}

func (t *Table) SelectByID(id uint64) ([]interface{}, error) {
	val, err := t.Btree.Search(id)
	if err != nil {
		return nil, err
	}
	if val == 0 {
		return nil, fmt.Errorf("id %d not found", id)
	}
	
	pageID := uint32(val >> 16)
	slotID := uint16(val & 0xFFFF)
	
	frame, err := t.Bpm.FetchPage(pageID)
	if err != nil {
		return nil, err
	}
	defer t.Bpm.UnpinPage(pageID, false)
	
	sp := storage.NewSlottedPage(frame.Data)
	rowBytes, err := sp.Get(slotID)
	if err != nil {
		return nil, err
	}
	
	var row []interface{}
	err = json.Unmarshal(rowBytes, &row)
	return row, err
}

// Join implements a simple Nested Loop Join between this table and another.
func (t *Table) Join(other *Table, onColSelf string, onColOther string) ([][]interface{}, error) {
	var result [][]interface{}

	// Find the indices for the join columns
	selfIdx := -1
	for i, col := range t.Metadata.Columns {
		if col.Name == onColSelf {
			selfIdx = i
			break
		}
	}
	otherIdx := -1
	for i, col := range other.Metadata.Columns {
		if col.Name == onColOther {
			otherIdx = i
			break
		}
	}

	if selfIdx == -1 || otherIdx == -1 {
		return nil, fmt.Errorf("join columns not found")
	}

	// Trivial implementation: For this demo, we'll scan the first 1000 IDs
	for id := uint64(1); id < 1000; id++ {
		rowSelf, err := t.SelectByID(id)
		if err != nil {
			continue
		}

		for otherID := uint64(1); otherID < 1000; otherID++ {
			rowOther, err := other.SelectByID(otherID)
			if err != nil {
				continue
			}

			// Robust comparison via string formatting (handles float64/uint64 mix)
			if fmt.Sprintf("%v", rowSelf[selfIdx]) == fmt.Sprintf("%v", rowOther[otherIdx]) {
				combined := append(rowSelf, rowOther...)
				result = append(result, combined)
			}
		}
	}

	return result, nil
}
