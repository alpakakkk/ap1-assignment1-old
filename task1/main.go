package main

import (
	"fmt"

	"github.com/alpakakkk/ap1-assignment1/task1/catalog"
)

func main() {
	var c catalog.Catalog
	c.Add(catalog.Book{ID: 42, Title: "Dune"})
	c.Add(catalog.Book{ID: 7, Title: "Solaris"})

	for _, book := range c.List() {
		fmt.Println(book.Label())
	}
}
