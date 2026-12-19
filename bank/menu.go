package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func Run() {
	account := BankAccount{
		AccountNumber: "123456",
		HolderName:    "Alex",
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nBank Menu")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			fmt.Print("Enter amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}

			if err := account.Deposit(amount); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Deposit successful")
			}

		case "2":
			fmt.Print("Enter amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}

			if err := account.Withdraw(amount); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Withdrawal successful")
			}

		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())

		case "4":
			transactions := account.GetTransactions()
			for _, transaction := range transactions {
				fmt.Printf("%s: %.2f\n", transaction.Type, transaction.Amount)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
