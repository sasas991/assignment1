# Design Decisions

## 1. Why does Library use a map and BankAccount use a slice?

In `library/library.go`, the `Library` struct uses `map[string]Book` because every book has a unique ID. This allows `AddBook`, `BorrowBook`, and `ReturnBook` to find a book directly by its ID. In `bank/bank.go`, `BankAccount` uses `[]Transaction` because transactions are stored as a sequence of operations. The order of transactions matters for history, so a slice is a better choice. If I swapped them, finding a book would require searching through a slice, while a map would not be as convenient for keeping transactions in their original order.

## 2. Which method needs a pointer receiver and why?

The `Deposit` and `Withdraw` methods in `bank/bank.go` need pointer receivers. They modify the account's `Balance` and append transactions to its `Transactions` slice. With a value receiver, the method would work with a copy of the `BankAccount`, so changes to the balance would not update the original account. I used pointer receivers so that the changes remain available after the methods return.

## 3. How does ListEmployees print different employee types?

In `company/company.go`, the `Company` struct stores employees in a `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` implement the `Employee` interface by providing the `GetDetails() string` method. In `ListEmployees`, the code calls `GetDetails()` for each employee without checking its concrete type. Go automatically calls the implementation belonging to the actual employee type. This is an example of polymorphism.

## 4. How would you list available books in the order they were added?

I would add a separate slice of book IDs to the `Library` struct in `library/library.go`. When `AddBook` successfully adds a new book to the map, it would also append its ID to this slice. `ListAvailableBooks` would iterate over the ID slice and retrieve each book from the map, adding only books that are not borrowed. This keeps fast lookup by ID while preserving insertion order.
