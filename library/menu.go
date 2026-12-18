package library

import (
	"bufio"
	"fmt"
	"os"
)

func RunMenu() {
	lib := NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		choice := scanner.Text()

		switch choice {
		case "1":
			var book Book

			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			book.ID = scanner.Text()

			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			book.Title = scanner.Text()

			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			book.Author = scanner.Text()

			if err := lib.AddBook(book); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}

			if err := lib.BorrowBook(scanner.Text()); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}

			if err := lib.ReturnBook(scanner.Text()); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
