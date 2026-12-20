package main

import (
	"catalogapp/catalog"
	"fmt"
)

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func i1() {
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))
}
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, book := range books {
		result[book.Author] = append(result[book.Author], book)
	}

	return result
}
func i2() {
	books := []catalog.Book{
		{ID: 1, Title: "Book One", Author: "Alex"},
		{ID: 2, Title: "Book Two", Author: "Alex"},
		{ID: 3, Title: "Book Three", Author: "John"},
	}

	grouped := byAuthor(books)

	for _, book := range grouped["Alex"] {
		fmt.Println(book.Title)
	}
}
func i3() {
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)

	fmt.Println(nums)
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func i4() {
	show(emptyFinder{}, 42)
}
