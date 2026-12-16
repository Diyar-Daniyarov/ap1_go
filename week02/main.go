package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	book, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", book)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{
		ID:     id,
		Title:  "Test Book",
		Author: "Nobody",
		Year:   2000,
	}, nil
}

func main() {
	shelf := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}

	for _, book := range books {
		if err := shelf.Add(book); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("books in catalog:", shelf.Len())
	for i, book := range shelf.All() {
		fmt.Println(i+1, book)
	}

	show(shelf, 2)
	show(shelf, 42)

	_, err := shelf.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)
}
