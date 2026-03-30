package storage

import (
	"fmt"
	"os"
)

const PageSize = 4096

// Pager manages the reading and writing of fixed-size pages to a file.
type Pager struct {
	file     *os.File
	fileSize int64
	numPages uint32
}

// NewPager opens a database file and initializes the pager.
func NewPager(filename string) (*Pager, error) {
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %w", err)
	}

	fileInfo, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("could not stat file: %w", err)
	}

	fileSize := fileInfo.Size()
	if fileSize%PageSize != 0 {
		return nil, fmt.Errorf("db file is not a multiple of PageSize")
	}

	return &Pager{
		file:     file,
		fileSize: fileSize,
		numPages: uint32(fileSize / PageSize),
	}, nil
}

// ReadPage reads a page from the file into a byte buffer.
func (p *Pager) ReadPage(pageID uint32) ([]byte, error) {
	if pageID >= p.numPages {
		return nil, fmt.Errorf("page ID %d out of bounds (max %d)", pageID, p.numPages-1)
	}

	page := make([]byte, PageSize)
	offset := int64(pageID) * PageSize
	_, err := p.file.ReadAt(page, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to read page: %w", err)
	}

	return page, nil
}

// WritePage writes a byte buffer to a specific page in the file.
func (p *Pager) WritePage(pageID uint32, data []byte) error {
	if len(data) != PageSize {
		return fmt.Errorf("data size %d does not match PageSize %d", len(data), PageSize)
	}

	offset := int64(pageID) * PageSize
	_, err := p.file.WriteAt(data, offset)
	if err != nil {
		return fmt.Errorf("failed to write page: %w", err)
	}

	// If we wrote past the current numPages, update it.
	if pageID >= p.numPages {
		p.numPages = pageID + 1
		p.fileSize = int64(p.numPages) * PageSize
	}

	return nil
}

// AllocatePage creates a new empty page in the file and returns its ID.
func (p *Pager) AllocatePage() (uint32, error) {
	pageID := p.numPages
	emptyPage := make([]byte, PageSize)
	err := p.WritePage(pageID, emptyPage)
	if err != nil {
		return 0, err
	}
	return pageID, nil
}

// NumPages returns the total number of pages in the database file.
func (p *Pager) NumPages() uint32 {
	return p.numPages
}

// Close closes the database file.
func (p *Pager) Close() error {
	return p.file.Close()
}
