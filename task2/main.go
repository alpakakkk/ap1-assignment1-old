package main

import (
	"fmt"

	"github.com/alpakakkk/ap1-assignment1/task1/catalog"
)

func show(f catalog.Finder, id int) {
	b, ok := f.Lookup(id)
	if !ok {
		fmt.Println("Missing", id)
		return
	}
	fmt.Println(b.Label())
}

func main() {
	var c catalog.Catalog
	a := catalog.Book{ID: 42, Title: "Dune"}
	b := catalog.Book{ID: 7, Title: "Solaris"}
	dup := catalog.Book{ID: 42, Title: "Other"}

	fmt.Println(c.Add(a))
	fmt.Println(c.Add(b))
	fmt.Println(c.Add(dup))
	show(&c, 42)
	show(&c, 99)
}
