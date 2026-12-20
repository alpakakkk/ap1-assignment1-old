package catalog

type Finder interface {
	Lookup(id int) (Book, bool)
}

var _ Finder = (*Catalog)(nil)
var _ Finder = Shelf(nil)

type Shelf []Book

func (s Shelf) Lookup(id int) (Book, bool) {
	for _, b := range s {
		if b.ID == id {
			return b, true
		}
	}
	return Book{}, false
}
