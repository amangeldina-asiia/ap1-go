package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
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

func testRemove() {
	c := catalog.New()

	c.Add(catalog.Book{ID: 1, Title: "Book One"})
	c.Add(catalog.Book{ID: 2, Title: "Book Two"})
	c.Add(catalog.Book{ID: 3, Title: "Book Three"})

	fmt.Println("Before:", c.All())

	c.Remove(2)

	fmt.Println("After:", c.All())

	b, err := c.FindByID(3)

	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("Found:", b)
	}
}

func main() {
	basic2()
	basic3()
	basic4()
	i1()
	i2()
	i3()
	i4()

	testRemove()
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}
	err := c.Rename(2, "New Go Book")
	if err != nil {
		fmt.Println("rename error:", err)
	} else {
		b, _ := c.FindByID(2)
		fmt.Println("renamed:", b.Title)
	}

	fmt.Println("Search results:")
	for _, book := range c.Search("go") {
		fmt.Println(book)
	}

	err = c.Rename(99, "Missing Book")
	fmt.Println("missing rename:", err)

	fmt.Println("Before removal:", c.All())

	err = c.Remove(1)

	if err != nil {
		fmt.Println("remove error:", err)
	} else {
		fmt.Println("After removal:", c.All())
	}

	b, err := c.FindByID(2)

	if err != nil {
		fmt.Println("find error:", err)
	} else {
		fmt.Println("Third book check:", b)
	}

	fmt.Println("books in catalog:", c.Len())

	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}

	show(c, 2)
	show(c, 42)

	_, err = c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)
}
