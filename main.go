package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/kashakbayev/assignment1/library"
	"github.com/kashakbayev/assignment1/shapes"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()

	loop := true
	for loop {
		fmt.Println("=== Main menu ===")
		fmt.Println("1.Library 2.Shapes 0.Exit")
		sc.Scan()
		choice := sc.Text()

		switch choice {
		case "1":
			library.RunMenu(lib, sc)
		case "2":
			shapes.Demo()
		case "0":
			loop = false
		default:
			fmt.Println("unknown option")
		}
	}
}
