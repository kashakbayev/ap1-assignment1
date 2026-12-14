package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func RunMenu(acc *BankAccount, sc *bufio.Scanner) {
	loop := true
	for loop {
		fmt.Println("=== Bank ===")
		fmt.Println("1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back")
		sc.Scan()
		choice := sc.Text()

		switch choice {
		case "1":
			amount, err := readAmount(sc)
			if err != nil {
				fmt.Println(err)
				continue
			}
			err = acc.Deposit(amount)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			amount, err := readAmount(sc)
			if err != nil {
				fmt.Println(err)
				continue
			}
			err = acc.Withdraw(amount)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("no transactions")
			}
			for i, t := range acc.Transactions {
				if t > 0 {
					fmt.Printf("%d. deposit  %.2f\n", i+1, t)
				} else {
					fmt.Printf("%d. withdraw %.2f\n", i+1, -t)
				}
			}
		case "0":
			loop = false
		default:
			fmt.Println("unknown option")
		}
	}
}

func readAmount(sc *bufio.Scanner) (float64, error) {
	fmt.Print("Amount: ")
	sc.Scan()
	amount, err := strconv.ParseFloat(strings.TrimSpace(sc.Text()), 64)
	if err != nil {
		return 0, fmt.Errorf("amount must be a number")
	}
	return amount, nil
}
