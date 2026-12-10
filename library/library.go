package library

import "fmt"

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, found := l.Books[b.ID]; found {
		return fmt.Errorf("book with ID %s exists", b.ID)
	}
	l.Books[b.ID] = b
	return nil
}
