package main

import "fmt"

type Book struct {
	ID        int
	Title     string
	Year      int
	Available bool
}

func Filter(books []Book, keep func(Book) bool) []Book {
	result := make([]Book, 0)
	for _, book := range books {
		if keep(book) {
			result = append(result, book)
		}
	}
	return result
}

func Paginate(books []Book, page, size int) ([]Book, int, error) {
	if page < 1 || size < 1 {
		return nil, 0, fmt.Errorf("page and size must be positive, got page=%d size=%d", page, size)
	}

	totalPages := 1
	if len(books) > 0 {
		totalPages = (len(books)-1)/size + 1
	}
	if page > totalPages {
		return nil, totalPages, fmt.Errorf("page %d out of range 1-%d", page, totalPages)
	}

	lo := (page - 1) * size
	hi := len(books)
	if size < len(books)-lo {
		hi = lo + size
	}

	// The third index limits capacity to hi-lo, so append allocates
	// a new array instead of overwriting the next book in books.
	return books[lo:hi:hi], totalPages, nil
}

func RemoveByID(books []Book, id int) ([]Book, bool) {
	result := make([]Book, 0, len(books))
	found := false
	for _, book := range books {
		if !found && book.ID == id {
			found = true
			continue
		}
		result = append(result, book)
	}
	return result, found
}

func InsertAt(books []Book, i int, b Book) ([]Book, error) {
	if i < 0 || i > len(books) {
		return nil, fmt.Errorf("index %d out of range 0-%d", i, len(books))
	}

	result := make([]Book, 0, len(books)+1)
	result = append(result, books[:i]...)
	result = append(result, b)
	result = append(result, books[i:]...)
	return result, nil
}

func ids(books []Book) []int {
	result := make([]int, len(books))
	for i, book := range books {
		result[i] = book.ID
	}
	return result
}

func main() {
	books := []Book{
		{1, "The Gopher’s Handbook", 2026, true},
		{2, "Concurrency in Practice", 2019, false},
		{3, "Web Apps with Gin", 2024, true},
		{4, "Databases for Gophers", 2021, true},
		{5, "Testing in Go", 2018, true},
		{6, "Clean Go Code", 2023, false},
		{7, "Go Patterns", 2025, true},
	}

	available := Filter(books, func(b Book) bool {
		return b.Available && b.Year >= 2020
	})
	fmt.Println("available since 2020:", ids(available))

	var firstPage []Book
	for page := 1; page <= 4; page++ {
		items, total, err := Paginate(books, page, 3)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		if page == 1 {
			firstPage = items
		}
		fmt.Printf("page %d/%d: %v\n", page, total, ids(items))
	}

	if _, _, err := Paginate(books, 1, 0); err != nil {
		fmt.Println("error:", err)
	}

	firstPage = append(firstPage, Book{ID: 99})
	fmt.Printf("after append to page 1, books[3].ID = %d | page: %v\n", books[3].ID, ids(firstPage))

	remaining, found := RemoveByID(books, 4)
	fmt.Printf("remove 4: %v %t | original: %v\n", ids(remaining), found, ids(books))
	_, found = RemoveByID(books, 42)
	fmt.Println("remove 42 found:", found)

	updated, err := InsertAt(books, 0, Book{ID: 8})
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("insert at 0:", ids(updated))
	}

	if _, err := InsertAt(books, 9, Book{ID: 8}); err != nil {
		fmt.Println("error:", err)
	}
}
