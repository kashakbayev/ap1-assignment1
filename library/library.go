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

func (l *Library) BorrowBook(id string) error {
	b, found := l.Books[id]
	if found {
		if b.IsBorrowed {
			return fmt.Errorf("book with ID %s is already borrowed", id)
		}
	} else {
		return fmt.Errorf("book with ID %s does not exist", id)
	}
	b.IsBorrowed = true
	l.Books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, found := l.Books[id]
	if found {
		if !b.IsBorrowed {
			return fmt.Errorf("book with ID %s is not borrowed", id)
		}
	} else {
		return fmt.Errorf("book with ID %s does not exist", id)
	}
	b.IsBorrowed = false
	l.Books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	books := make([]Book, 0)
	for _, book := range l.Books {
		if !book.IsBorrowed {
			books = append(books, book)
		}
	}
	return books
}
