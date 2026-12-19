package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/sasas991/assignment1/bank"
	"github.com/sasas991/assignment1/company"
	"github.com/sasas991/assignment1/library"
	"github.com/sasas991/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nMain Menu")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			library.RunMenu()
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run()
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}
