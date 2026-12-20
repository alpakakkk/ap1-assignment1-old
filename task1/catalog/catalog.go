package catalog

type Catalog struct {
	books []Book
	byID  map[int]int
}

func (c *Catalog) Add(b Book) bool {
	if c.byID == nil {
		c.byID = make(map[int]int)
	}
	if _, exists := c.byID[b.ID]; exists {
		return false
	}
	c.byID[b.ID] = len(c.books)
	c.books = append(c.books, b)
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	i, ok := c.byID[id]
	if !ok {
		return Book{}, false
	}
	return c.books[i], true
}

func (c *Catalog) List() []Book {
	return append([]Book(nil), c.books...)
}
