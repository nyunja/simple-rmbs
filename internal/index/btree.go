package index

import (
	"encoding/binary"
	"fmt"
	"simple-rdbms/internal/storage"
	"sync"
)

// BPlusTree represents a persistent B+ Tree index.
type BPlusTree struct {
	bpm    *storage.BufferPoolManager
	rootID uint32
	mu     sync.RWMutex
}

const (
	NodeLeafFlag     = 1
	NodeInternalFlag = 0
	MaxKeys          = 100 // Simplified fixed max keys
	KeySize          = 8   // Assume uint64 keys
	ValueSize        = 8   // Assume uint64 values (PageID + SlotID)
	NextLeafOffset   = 7 + MaxKeys*KeySize + MaxKeys*ValueSize
)

/*
Node Layout:
[IsLeaf: 1 byte]
[ParentID: 4 bytes]
[NumKeys: 2 bytes]
[Key 0: 8 bytes] ... [Key N: 8 bytes]
[Value 0: 8 bytes] ... [Value N: 8 bytes] (or Child Pointers)
[NextLeaf: 4 bytes] (for leaf nodes)
*/

type Node struct {
	frame *storage.Frame
}

func (n *Node) IsLeaf() bool {
	return n.frame.Data[0] == NodeLeafFlag
}

func (n *Node) SetIsLeaf(isLeaf bool) {
	if isLeaf {
		n.frame.Data[0] = NodeLeafFlag
	} else {
		n.frame.Data[0] = NodeInternalFlag
	}
}

func (n *Node) NumKeys() uint16 {
	return binary.BigEndian.Uint16(n.frame.Data[5:7])
}

func (n *Node) SetNumKeys(num uint16) {
	binary.BigEndian.PutUint16(n.frame.Data[5:7], num)
}

func (n *Node) GetKey(i uint16) uint64 {
	offset := 7 + i*KeySize
	return binary.BigEndian.Uint64(n.frame.Data[offset : offset+KeySize])
}

func (n *Node) SetKey(i uint16, key uint64) {
	offset := 7 + i*KeySize
	binary.BigEndian.PutUint64(n.frame.Data[offset:offset+KeySize], key)
}

func (n *Node) GetValue(i uint16) uint64 {
	offset := 7 + MaxKeys*KeySize + i*ValueSize
	return binary.BigEndian.Uint64(n.frame.Data[offset : offset+ValueSize])
}

func (n *Node) SetValue(i uint16, val uint64) {
	offset := 7 + MaxKeys*KeySize + i*ValueSize
	binary.BigEndian.PutUint64(n.frame.Data[offset:offset+ValueSize], val)
}

func (n *Node) NextLeaf() uint32 {
	return binary.BigEndian.Uint32(n.frame.Data[NextLeafOffset : NextLeafOffset+4])
}

func (n *Node) SetNextLeaf(pageID uint32) {
	binary.BigEndian.PutUint32(n.frame.Data[NextLeafOffset:NextLeafOffset+4], pageID)
}

func NewBPlusTree(bpm *storage.BufferPoolManager, rootID uint32) *BPlusTree {
	return &BPlusTree{bpm: bpm, rootID: rootID}
}

func (t *BPlusTree) CreateRoot() (uint32, error) {
	frame, err := t.bpm.AllocatePage()
	if err != nil {
		return 0, err
	}
	node := &Node{frame: frame}
	node.SetIsLeaf(true)
	node.SetNumKeys(0)
	t.rootID = frame.PageID
	t.bpm.UnpinPage(frame.PageID, true)
	return t.rootID, nil
}

func (t *BPlusTree) Insert(key uint64, val uint64) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Check for duplicate key
	existing, _ := t.searchInternal(key)
	if existing != 0 {
		return fmt.Errorf("duplicate key error: %d", key)
	}

	currID := t.rootID
	for {
		frame, err := t.bpm.FetchPage(currID)
		if err != nil {
			return err
		}
		node := &Node{frame: frame}
		if node.IsLeaf() {
			num := node.NumKeys()
			if num < MaxKeys {
				t.insertIntoNode(node, key, val)
				t.bpm.UnpinPage(currID, true)
				return nil
			}
			// Leaf is full, split it (simplified to root split for now)
			if currID == t.rootID {
				newRootID, err := t.splitRoot(node, key, val)
				if err != nil {
					t.bpm.UnpinPage(currID, false)
					return err
				}
				t.rootID = newRootID
				t.bpm.UnpinPage(currID, true)
				return nil
			}
			t.bpm.UnpinPage(currID, false)
			return fmt.Errorf("node is full (further height not supported in this demo)")
		}

		// Internal node: find child
		num := node.NumKeys()
		var nextID uint32
		found := false
		for i := uint16(0); i < num; i++ {
			if key < node.GetKey(i) {
				nextID = uint32(node.GetValue(i))
				found = true
				break
			}
		}
		if !found {
			nextID = uint32(node.GetValue(num))
		}
		t.bpm.UnpinPage(currID, false)
		currID = nextID
	}
}

func (t *BPlusTree) insertIntoNode(node *Node, key uint64, val uint64) {
	num := node.NumKeys()
	node.SetKey(num, key)
	node.SetValue(num, val)
	node.SetNumKeys(num + 1)
}

func (t *BPlusTree) splitRoot(oldRoot *Node, newKey uint64, newVal uint64) (uint32, error) {
	leftFrame, _ := t.bpm.AllocatePage()
	rightFrame, _ := t.bpm.AllocatePage()
	left := &Node{frame: leftFrame}
	right := &Node{frame: rightFrame}

	left.SetIsLeaf(true)
	right.SetIsLeaf(true)

	mid := uint16(MaxKeys / 2)
	for i := uint16(0); i < mid; i++ {
		left.SetKey(i, oldRoot.GetKey(i))
		left.SetValue(i, oldRoot.GetValue(i))
	}
	left.SetNumKeys(mid)

	for i := mid; i < MaxKeys; i++ {
		right.SetKey(i-mid, oldRoot.GetKey(i))
		right.SetValue(i-mid, oldRoot.GetValue(i))
	}
	right.SetNumKeys(uint16(MaxKeys) - mid)

	if newKey < right.GetKey(0) {
		t.insertIntoNode(left, newKey, newVal)
	} else {
		t.insertIntoNode(right, newKey, newVal)
	}

	oldRoot.SetIsLeaf(false)
	oldRoot.SetKey(0, right.GetKey(0))
	oldRoot.SetValue(0, uint64(leftFrame.PageID))
	oldRoot.SetValue(1, uint64(rightFrame.PageID))
	oldRoot.SetNumKeys(1)

	// In a leaf split, we need to link the leaves
	if oldRoot.IsLeaf() {
		left.SetNextLeaf(rightFrame.PageID)
	}

	t.bpm.UnpinPage(leftFrame.PageID, true)
	t.bpm.UnpinPage(rightFrame.PageID, true)

	return oldRoot.frame.PageID, nil
}

func (t *BPlusTree) Search(key uint64) (uint64, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.searchInternal(key)
}

func (t *BPlusTree) searchInternal(key uint64) (uint64, error) {
	currID := t.rootID
	for {
		frame, err := t.bpm.FetchPage(currID)
		if err != nil {
			return 0, err
		}
		node := &Node{frame: frame}
		num := node.NumKeys()

		if node.IsLeaf() {
			defer t.bpm.UnpinPage(currID, false)
			for i := uint16(0); i < num; i++ {
				if node.GetKey(i) == key {
					return node.GetValue(i), nil
				}
			}
			return 0, nil
		}

		var nextID uint32
		found := false
		for i := uint16(0); i < num; i++ {
			if key < node.GetKey(i) {
				nextID = uint32(node.GetValue(i))
				found = true
				break
			}
		}
		if !found {
			nextID = uint32(node.GetValue(num))
		}
		t.bpm.UnpinPage(currID, false)
		currID = nextID
	}
}

func (t *BPlusTree) RangeSearch(startKey uint64, endKey uint64) ([]uint64, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	currID := t.rootID
	var results []uint64

	for {
		frame, err := t.bpm.FetchPage(currID)
		if err != nil {
			return nil, err
		}
		node := &Node{frame: frame}
		if node.IsLeaf() {
			for {
				num := node.NumKeys()
				for i := uint16(0); i < num; i++ {
					k := node.GetKey(i)
					if k >= startKey && k <= endKey {
						results = append(results, node.GetValue(i))
					}
					if k > endKey {
						t.bpm.UnpinPage(currID, false)
						return results, nil
					}
				}
				nextID := node.NextLeaf()
				t.bpm.UnpinPage(currID, false)
				if nextID == 0 {
					return results, nil
				}
				currID = nextID
				frame, _ = t.bpm.FetchPage(currID)
				node = &Node{frame: frame}
			}
		}

		num := node.NumKeys()
		var nextID uint32
		found := false
		for i := uint16(0); i < num; i++ {
			if startKey < node.GetKey(i) {
				nextID = uint32(node.GetValue(i))
				found = true
				break
			}
		}
		if !found {
			nextID = uint32(node.GetValue(num))
		}
		t.bpm.UnpinPage(currID, false)
		currID = nextID
	}
}
