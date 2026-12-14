package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/kashakbayev/assignment1/bank"
	"github.com/kashakbayev/assignment1/company"
	"github.com/kashakbayev/assignment1/library"
	"github.com/kashakbayev/assignment1/shapes"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	acc := bank.BankAccount{AccountNumber: "123456", HolderName: "Aidos Kashakbayev"}

	loop := true
	for loop {
		fmt.Println("=== Main menu ===")
		fmt.Println("1.Library 2.Shapes 3.Company 4.Bank 0.Exit")
		sc.Scan()
		choice := sc.Text()

		switch choice {
		case "1":
			library.RunMenu(lib, sc)
		case "2":
			shapes.Demo()
		case "3":
			company.Demo()
		case "4":
			bank.RunMenu(&acc, sc)
		case "0":
			loop = false
		default:
			fmt.Println("unknown option")
		}
	}
}
