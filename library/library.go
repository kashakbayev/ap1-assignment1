package library

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{make(map[string]Book)}
}
