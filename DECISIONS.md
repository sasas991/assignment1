# Design Decisions

## 1. Why does Library use a map and BankAccount use a slice?

In `library/library.go`, the `Library` struct uses `map[string]Book` because every book has a unique ID. This allows `AddBook`, `BorrowBook`, and `ReturnBook` to find a book directly by its ID. In `bank/bank.go`, `BankAccount` uses `[]Transaction` because transactions are stored as a sequence of operations. The order of transactions matters for history, so a slice is a better choice. If I swapped them, finding a book would require searching through a slice, while a map would not be as convenient for keeping transactions in their original order.

## 2. Which method needs a pointer receiver and why?

The `Deposit` and `Withdraw` methods in `bank/bank.go` need pointer receivers. They modify the account's `Balance` and append transactions to its `Transactions` slice. With a value receiver, the method would work with a copy of the `BankAccount`, so changes to the balance would not update the original account. I used pointer receivers so that the changes remain available after the methods return.

## 3. How does ListEmployees print different employee types?

In `company/company.go`, the `Company` struct stores employees in a `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` implement the `Employee` interface by providing the `GetDetails() string` method. In `ListEmployees`, the code calls `GetDetails()` for each employee without checking its concrete type. Go automatically calls the implementation belonging to the actual employee type. This is an example of polymorphism.

## 4. How would you list available books in the order they were added?

I would add a separate slice of book IDs to the `Library` struct in `library/library.go`. When `AddBook` successfully adds a new book to the map, it would also append its ID to this slice. `ListAvailableBooks` would iterate over the ID slice and retrieve each book from the map, adding only books that are not borrowed. This keeps fast lookup by ID while preserving insertion order.

## Checkpoint – week 2 practice, 20.12.2026

Aldiyar, SE-2539. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 1 card(s) (✓ 1, ~ 0, ✗ 0), asked or judged 4.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Hexagon – 3/3 tests in 2:52.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                                                                 |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | I ran go run ., tested all menu options, and exited with 0. Then I ran go vet ./... and received no warnings or errors.                                                                              |
| 2   | Library errors       | Passed | I added a book with ID B1 twice. The second attempt returned an error. I also tried to borrow book X9, which does not exist, and received an error.                                                  |
| 3   | Shapes 3-4-5         | Passed | I ran the Shapes menu and checked the 3-4-5 triangle. Its area was 6.00 and its perimeter was 12.00. The other shapes, including the hexagon, were also displayed.                                   |
| 4   | Bank edge cases      | Passed | I tried to deposit 0, and the operation was rejected. I deposited 100 and then tried to withdraw 150, which was also rejected. The transaction history contained only the successful deposit of 100. |

- The clearest name, and why: ListAvailableBooks is a clear name because it describes exactly what the method does.
- The least clear name, and why: l in the Library methods is less descriptive because it is a short receiver name. However, it is a common Go convention for a receiver.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                          | Req. | Topic             | Result | My prediction | Did what A1 asks |
| ----------------------------- | ---- | ----------------- | ------ | ------------- | ---------------- |
| The star that does not matter | L3   | Pointer receivers | ✓      | –             | –                |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                                                                                                                    | What I saw                                                                                                                                                                                                        | Result |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Zero sneaks in         | Before the change, the Deposit action rejects both zero and negative amounts. After the change, it will accept zero but still reject negative amounts. I will see this in the Bank → Deposit menu action.                                                                                                      | The program ran successfully with go run ., and go vet ./... reported no issues. A deposit of zero is now accepted, while negative deposits are still rejected.                                                   | ✓      |
| Borrowed but not saved | If I remove l.books[id] = book, the book's borrowed status will not be saved in the map. The BorrowBook action will appear to succeed, but when I list available books, the book will still be shown as available. I will see this in the Library → Borrow Book menu action.                                   | The program ran successfully, and go vet ./... reported no issues. However, borrowing a book no longer updates its status in the map. The book still appears as available when I list available books.            | ✓      |
| Deposit loses its star | Changing Deposit to a value receiver means the method will modify a copy of the BankAccount instead of the original account. The deposit will appear to succeed, but the original balance will remain unchanged. I will see this in the Bank → Deposit action, especially when checking the balance afterward. | The program ran successfully, and go vet ./... reported no issues. The Deposit method appeared to succeed, but the original account balance did not change because the method modified a copy of the BankAccount. | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                     | Result |
| ------------------------------------------------------------------------------ | ----------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                    | ✓      |
| The exact error message when you borrow a book that does not exist.            | book <ID> not found                                                           | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, and GetTransactions                            | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using %T in fmt.Printf, which prints the concrete type of the interface value | ✓      |
| Key type and value type of the map in Company.                                 | Key: uint64  Value: Employee (interface)                                      | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

During the checkpoint, I tested three intentional bugs in my code:

Changed the Deposit validation from amount <= 0 to amount < 0 and observed that zero deposits were accepted.

Removed l.books[id] = book from BorrowBook and observed that the borrowed status was not saved.

Changed the Deposit method from a pointer receiver to a value receiver and observed that the original account balance was not updated.

After testing, I restored the original validation, map update, and pointer receiver to satisfy the assignment requirements.

I also added a Hexagon type implementing the Shape interface. I added Hexagon{Side: 2} to the shapes slice and verified its area (10.39) and perimeter (12.00).
