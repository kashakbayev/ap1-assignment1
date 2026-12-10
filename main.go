package main

import (
	"bufio"
	"fmt"
	"github.com/kashakbayev/assignment1/library"
	"os"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)

	lib := library.NewLibrary()
	loop := true
	for loop {
		fmt.Println("=== Library ===")
		fmt.Println("1.Add book 2.Borrow 3.Return 4.List available 0.Back")
		sc.Scan()
		choice := sc.Text()

		switch choice {
		case "1":
			fmt.Print("ID: ")
			sc.Scan()
			id := sc.Text()
			fmt.Print("Title: ")
			sc.Scan()
			title := sc.Text()
			fmt.Print("Author: ")
			sc.Scan()
			author := sc.Text()
			err := lib.AddBook(library.Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			fmt.Print("ID: ")
			sc.Scan()
			id := sc.Text()
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			fmt.Print("ID: ")
			sc.Scan()
			id := sc.Text()
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			for _, book := range books {
				fmt.Println(book.ID, book.Title, book.Author)
			}
		case "0":
			loop = false
		default:
			fmt.Println("unknown option")
		}
	}
}
