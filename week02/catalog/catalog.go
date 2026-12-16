package catalog

import (
	"errors"
	"fmt"
)

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("Book ID: %d, Title: %s, Author: %s, Year: %d", b.ID, b.Title, b.Author, b.Year)
}

var (
	ErrNotFound = errors.New("book not found")

	ErrDuplicateID = errors.New("duplicate book ID")
)

type Catalog struct {
	books []Book
	byID  map[int]int
}

func New() *Catalog {
	return &Catalog{
		books: []Book{},
		byID:  make(map[int]int),
	}
}

func (c *Catalog) Add(b Book) error {
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}
	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1
	return nil
}

func (c *Catalog) FindByID(id int) (Book, error) {
	pos, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}

	return c.books[pos], nil

}

func (c *Catalog) Len() int {
	return len(c.books)
}

func (c *Catalog) All() []Book {
	books := make([]Book, len(c.books))
	copy(books, c.books)
	return books
}

type Finder interface {
	FindByID(id int) (Book, error)
}

var _ Finder = (*Catalog)(nil)
