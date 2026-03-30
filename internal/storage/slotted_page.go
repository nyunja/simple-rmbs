package storage

import (
	"encoding/binary"
	"fmt"
)

// SlottedPage manages the layout of variable-length records within a 4KB page.
// Layout:
// [Header: 4 bytes] (2 bytes NumSlots, 2 bytes FreeSpaceOffset)
// [Slot 0: 4 bytes] (2 bytes Offset, 2 bytes Length)
// [Slot 1: 4 bytes] ...
// ...
// [Free Space]
// ...
// [Record N]
// [Record 0]

const (
	HeaderSize = 4
	SlotSize   = 4
)

type SlottedPage struct {
	data []byte
}

func NewSlottedPage(data []byte) *SlottedPage {
	if binary.BigEndian.Uint16(data[2:4]) == 0 {
		// Initialize new page
		binary.BigEndian.PutUint16(data[0:2], 0)            // NumSlots
		binary.BigEndian.PutUint16(data[2:4], uint16(len(data))) // FreeSpaceOffset (starts at end)
	}
	return &SlottedPage{data: data}
}

func (p *SlottedPage) NumSlots() uint16 {
	return binary.BigEndian.Uint16(p.data[0:2])
}

func (p *SlottedPage) FreeSpaceOffset() uint16 {
	return binary.BigEndian.Uint16(p.data[2:4])
}

func (p *SlottedPage) Insert(record []byte) (uint16, error) {
	numSlots := p.NumSlots()
	freeOffset := p.FreeSpaceOffset()
	recLen := uint16(len(record))

	// Check if there is enough space for the new slot and the record.
	neededSpace := SlotSize + recLen
	currentFreeSpace := freeOffset - (HeaderSize + numSlots*SlotSize)

	if neededSpace > currentFreeSpace {
		return 0, fmt.Errorf("not enough space in page (needed %d, available %d)", neededSpace, currentFreeSpace)
	}

	// Calculate new free offset
	newFreeOffset := freeOffset - recLen
	copy(p.data[newFreeOffset:freeOffset], record)

	// Update slot array
	slotID := numSlots
	slotPos := HeaderSize + slotID*SlotSize
	binary.BigEndian.PutUint16(p.data[slotPos:slotPos+2], newFreeOffset)
	binary.BigEndian.PutUint16(p.data[slotPos+2:slotPos+4], recLen)

	// Update header
	binary.BigEndian.PutUint16(p.data[0:2], numSlots+1)
	binary.BigEndian.PutUint16(p.data[2:4], newFreeOffset)

	return slotID, nil
}

func (p *SlottedPage) Get(slotID uint16) ([]byte, error) {
	if slotID >= p.NumSlots() {
		return nil, fmt.Errorf("slot ID %d out of bounds", slotID)
	}

	slotPos := HeaderSize + slotID*SlotSize
	offset := binary.BigEndian.Uint16(p.data[slotPos : slotPos+2])
	length := binary.BigEndian.Uint16(p.data[slotPos+2 : slotPos+4])

	if length == 0 {
		return nil, fmt.Errorf("slot %d is empty", slotID)
	}

	record := make([]byte, length)
	copy(record, p.data[offset:offset+length])
	return record, nil
}

func (p *SlottedPage) Delete(slotID uint16) error {
	if slotID >= p.NumSlots() {
		return fmt.Errorf("slot ID %d out of bounds", slotID)
	}

	slotPos := HeaderSize + slotID*SlotSize
	// Mark slot as empty by setting length to 0.
	// For a simple challenge, we won't implement full compaction yet.
	binary.BigEndian.PutUint16(p.data[slotPos+2:slotPos+4], 0)
	return nil
}
