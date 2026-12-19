package bank

import "fmt"

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:   "Deposit",
		Amount: amount,
	})

	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:   "Withdraw",
		Amount: amount,
	})

	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) GetTransactions() []Transaction {
	return a.Transactions
}
