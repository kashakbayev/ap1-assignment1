package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []float64
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount > 0 {
		b.Balance = b.Balance + amount
		b.Transactions = append(b.Transactions, amount)
		return nil
	} else {
		return fmt.Errorf("amount must be more than 0")
	}
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount > 0 {
		if amount <= b.Balance {
			b.Balance = b.Balance - amount
			b.Transactions = append(b.Transactions, -amount)
			return nil
		}
		return fmt.Errorf("amount must not exceed balance")
	}

	return fmt.Errorf("amount must be more than 0")
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
