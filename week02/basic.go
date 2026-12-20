package main

import (
	"catalogapp/catalog"
	"fmt"
)

type Member struct {
	ID   int
	Name string
	Age  int
}

func basic2() {
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
}

func basic3() {
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	names := []string{"aigerim", "daniyar", "timur"}

	for _, name := range names {
		score, ok := scores[name]

		if !ok {
			fmt.Println("no such student")
		} else if score == 0 {
			fmt.Println("score 0 (present)")
		} else {
			fmt.Println("score", score)
		}
	}
}
func basic4() {
	books := []catalog.Book{
		{ID: 1, Title: "Book 1", Year: 2022},
		{ID: 2, Title: "Book 2", Year: 2023},
		{ID: 3, Title: "Book 3", Year: 2022},
		{ID: 4, Title: "Book 4", Year: 2024},
		{ID: 5, Title: "Book 5", Year: 2022},
	}

	counts := make(map[int]int)

	for _, book := range books {
		counts[book.Year]++
	}

	fmt.Println("Books from 2022:", counts[2022])
}
