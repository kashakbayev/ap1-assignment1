# Assignment 1 - Go Basics

A console program with four small exercises: a library, shapes, a company and a bank account.

## How to run

Go 1.27 or newer is needed. From the `assignment1` folder:

```
go run .
```

The main menu opens:

```
=== Main menu ===
1.Library 2.Shapes 3.Company 4.Bank 0.Exit
```

Type a number and press Enter. `0` in a submenu goes back to the main menu, `0` in the main menu exits.

## Project structure

```
assignment1/
  main.go            main menu
  library/
    book.go          Book struct
    library.go       Library, NewLibrary, AddBook, BorrowBook, ReturnBook, ListAvailableBooks
    menu.go          library menu loop
  shapes/
    shape.go         Shape interface, Rectangle, Circle, Square, Triangle
    demo.go          prints area and perimeter of every shape
  company/
    employee.go      Employee interface, FullTimeEmployee, PartTimeEmployee, Company
    demo.go          adds employees and lists them
  bank/
    account.go       BankAccount, Deposit, Withdraw, GetBalance
    menu.go          bank menu loop
```

## Sample sessions

### 1. Library

```
1
=== Library ===
1.Add book 2.Borrow 3.Return 4.List available 0.Back
1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
=== Library ===
1.Add book 2.Borrow 3.Return 4.List available 0.Back
1
ID: B1
Title: x
Author: y
book with ID B1 exists
=== Library ===
1.Add book 2.Borrow 3.Return 4.List available 0.Back
2
ID: B7
book with ID B7 does not exist
=== Library ===
1.Add book 2.Borrow 3.Return 4.List available 0.Back
2
ID: B1
Book borrowed.
=== Library ===
1.Add book 2.Borrow 3.Return 4.List available 0.Back
3
ID: B1
Book returned.
=== Library ===
1.Add book 2.Borrow 3.Return 4.List available 0.Back
4
B1 The Go Programming Language Donovan
=== Library ===
1.Add book 2.Borrow 3.Return 4.List available 0.Back
0
```

### 2. Shapes

```
2
Rectangle  area: 14.00  perimeter: 15.00
Circle     area: 28.27  perimeter: 18.85
Square     area: 25.00  perimeter: 20.00
Triangle   area:  6.00  perimeter: 12.00
```

### 3. Company

The second employee with ID 1 is refused. Employees are stored in a map, so the order of the list can change between runs.

```
3
Error: employee with ID 1 already exists
=== Employees ===
Fulltime Employee with ID: 1;
Name: Ali;
Monthly salary: 1250.50
Parttime Employee with ID: 2;
Name: Dana;
Hour Rate: 12.75;
Worked hours: 20
Fulltime Employee with ID: 3;
Name: Timur;
Monthly salary: 980.00
```

### 4. Bank

```
4
=== Bank ===
1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back
1
Amount: 0
amount must be more than 0
=== Bank ===
1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back
1
Amount: 100
Deposit successful.
=== Bank ===
1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back
2
Amount: 500
amount must not exceed balance
=== Bank ===
1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back
2
Amount: 30.5
Withdrawal successful.
=== Bank ===
1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back
3
Balance: 69.50
=== Bank ===
1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back
4
1. deposit  100.00
2. withdraw 30.50
=== Bank ===
1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back
0
```
