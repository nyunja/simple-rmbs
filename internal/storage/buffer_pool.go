package storage

import (
	"container/list"
	"fmt"
	"sync"
)

// Frame represents a single slot in the buffer pool.
type Frame struct {
	PageID   uint32
	Data     []byte
	IsDirty  bool
	PinCount uint32
}

// BufferPoolManager manages the movement of pages between memory and disk.
type BufferPoolManager struct {
	pager      *Pager
	poolSize   int
	frames     map[uint32]*list.Element
	lruList    *list.List
	mu         sync.Mutex
}

// NewBufferPoolManager creates a new manager with a fixed pool size.
func NewBufferPoolManager(pager *Pager, poolSize int) *BufferPoolManager {
	return &BufferPoolManager{
		pager:    pager,
		poolSize: poolSize,
		frames:   make(map[uint32]*list.Element),
		lruList:  list.New(),
	}
}

// FetchPage retrieves a page from the buffer pool or reads it from disk.
func (b *BufferPoolManager) FetchPage(pageID uint32) (*Frame, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Case 1: Page is already in the buffer pool.
	if element, ok := b.frames[pageID]; ok {
		frame := element.Value.(*Frame)
		frame.PinCount++
		b.lruList.MoveToFront(element)
		return frame, nil
	}

	// Case 2: Page is not in the buffer pool. Need to fetch from disk.
	// If the pool is full, evict a page.
	if len(b.frames) >= b.poolSize {
		err := b.evictPage()
		if err != nil {
			return nil, fmt.Errorf("could not evict page: %w", err)
		}
	}

	data, err := b.pager.ReadPage(pageID)
	if err != nil {
		return nil, err
	}

	frame := &Frame{
		PageID:   pageID,
		Data:     data,
		IsDirty:  false,
		PinCount: 1,
	}

	element := b.lruList.PushFront(frame)
	b.frames[pageID] = element

	return frame, nil
}

// UnpinPage decrements the pin count of a page and marks it as dirty if needed.
func (b *BufferPoolManager) UnpinPage(pageID uint32, isDirty bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	element, ok := b.frames[pageID]
	if !ok {
		return fmt.Errorf("page %d not found in buffer pool", pageID)
	}

	frame := element.Value.(*Frame)
	if frame.PinCount == 0 {
		return fmt.Errorf("page %d is already unpinned", pageID)
	}

	frame.PinCount--
	if isDirty {
		frame.IsDirty = true
	}

	return nil
}

// FlushPage writes a single page to the disk.
func (b *BufferPoolManager) FlushPage(pageID uint32) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	element, ok := b.frames[pageID]
	if !ok {
		return nil // Nothing to flush if not in pool
	}

	frame := element.Value.(*Frame)
	if frame.IsDirty {
		err := b.pager.WritePage(frame.PageID, frame.Data)
		if err != nil {
			return err
		}
		frame.IsDirty = false
	}

	return nil
}

// FlushAllPages writes all dirty pages in the pool to disk.
func (b *BufferPoolManager) FlushAllPages() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	for element := b.lruList.Front(); element != nil; element = element.Next() {
		frame := element.Value.(*Frame)
		if frame.IsDirty {
			err := b.pager.WritePage(frame.PageID, frame.Data)
			if err != nil {
				return err
			}
			frame.IsDirty = false
		}
	}
	return nil
}

// evictPage finds an unpinned page to remove from the buffer pool.
func (b *BufferPoolManager) evictPage() error {
	for element := b.lruList.Back(); element != nil; element = element.Prev() {
		frame := element.Value.(*Frame)
		if frame.PinCount == 0 {
			if frame.IsDirty {
				err := b.pager.WritePage(frame.PageID, frame.Data)
				if err != nil {
					return err
				}
			}
			delete(b.frames, frame.PageID)
			b.lruList.Remove(element)
			return nil
		}
	}
	return fmt.Errorf("no unpinned pages available for eviction")
}

// Close flushes all dirty pages and closes the pager.
func (b *BufferPoolManager) Close() error {
	err := b.FlushAllPages()
	if err != nil {
		return err
	}
	return b.pager.Close()
}

// AllocatePage asks the pager for a new page and fetches it into the pool.
func (b *BufferPoolManager) AllocatePage() (*Frame, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	pageID, err := b.pager.AllocatePage()
	if err != nil {
		return nil, err
	}

	// If the pool is full, evict a page.
	if len(b.frames) >= b.poolSize {
		err := b.evictPage()
		if err != nil {
			return nil, fmt.Errorf("could not evict page: %w", err)
		}
	}

	frame := &Frame{
		PageID:   pageID,
		Data:     make([]byte, PageSize),
		IsDirty:  false,
		PinCount: 1,
	}

	element := b.lruList.PushFront(frame)
	b.frames[pageID] = element

	return frame, nil
}
