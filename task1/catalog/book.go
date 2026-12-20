package catalog

import "fmt"

type Book struct {
	ID    int
	Title string
}

func (b Book) Label() string {
	return fmt.Sprintf("#%d %s", b.ID, b.Title)
}
