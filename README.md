# Assignment 1 – Go Basics

**Author:** Aldiyar Kairollin  
**Group:** SE-2539


## Description

This project contains four exercises demonstrating basic Go programming concepts:

1. **Library Management** – manages books, including adding, borrowing, returning, and listing available books.
2. **Shapes** – demonstrates interfaces and polymorphism using Rectangle, Circle, Square, Triangle, and Hexagon.
3. **Company Management** – demonstrates interfaces and struct composition through full-time and part-time employees.
4. **Bank Account** – implements deposits, withdrawals, balance checking, and transaction history.

## Project Structure

```text
assignment1/
├── main.go
├── library/
│   ├── library.go
│   └── menu.go
├── shapes/
│   └── shapes.go
├── company/
│   └── company.go
├── bank/
│   ├── bank.go
│   └── menu.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Requirements

- Go 1.27.5 or newer

## How to Run

1. Download the project ZIP archive.
2. Extract the archive.
3. Open a terminal in the extracted `assignment1` directory.
4. Run:

```bash
go run .
```

## Main Menu

The application provides the following options:

```text
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
```

Select an option to open the corresponding exercise.

## Sample Usage

### 1. Library

```text
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back
```

### 2. Shapes

Displays the area and perimeter of different shapes.

### 3. Company

Displays employee information for full-time and part-time employees.

### 4. Bank

```text
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
```

## Concepts Demonstrated

- Structs and methods
- Interfaces and polymorphism
- Maps and slices
- Pointers
- Error handling
- Packages and modules
- Console input and output
