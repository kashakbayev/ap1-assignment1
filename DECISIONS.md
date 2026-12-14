# Decisions

## 1. Map in Library, slice in BankAccount

`Library` in `library/library.go` keeps books in `Books map[string]Book`, because every operation works with one book by its ID. `AddBook`, `BorrowBook` and `ReturnBook` find a book with `l.Books[id]` directly, and the second value of the lookup (`found`) tells if the ID exists, which is how I detect duplicates and missing books. `BankAccount` in `bank/account.go` keeps `Transactions []float64`, because the history is a list of operations in the order they happened, and `append` keeps that order. If I swapped them, `BorrowBook` would need to loop over all books to find one ID, and nothing would stop two books with the same ID. The transaction history in a map would lose its order, since Go does not keep any order in maps, and I would need to invent keys for every transaction.

## 2. A method that must have a pointer receiver

`Deposit` in `bank/account.go` must have a pointer receiver, `func (b *BankAccount) Deposit`, because it changes `b.Balance` and appends to `b.Transactions`. With a value receiver the method gets a copy of the account, changes the copy, and the copy is thrown away when the method returns, so the real account does not change. The dangerous part is that it still compiles, `go vet` does not warn about it, and `Deposit` still returns `nil`, so nothing tells you it failed. This was checked by changing `Deposit` to `func (b BankAccount)` on a copy of the package and calling `Deposit(100)`: the error was `nil`, but `GetBalance()` returned `0.00` and the history was empty. The same copy rule is why `BorrowBook` in `library/library.go` takes the book out of the map, changes `IsBorrowed` and puts it back with `l.Books[id] = b`.

## 3. How ListEmployees prints the right details

`Company` in `company/employee.go` stores `Employees map[uint64]Employee`, where `Employee` is an interface with one method, `GetDetails() string`. `FullTimeEmployee` and `PartTimeEmployee` both have a `GetDetails` method, so they implement `Employee` without saying it anywhere. Each value in the map is an interface value that remembers its real type and holds a copy of the struct. `ListEmployees` loops over the map with `range` and calls `emp.GetDetails()`, and Go runs the method of the real type that is stored inside, so a full-time employee prints the monthly salary and a part-time employee prints the hourly rate and hours. `ListEmployees` has no `if` or type switch, it does not need to know the concrete type at all.

## 4. Change request: list available books in the order they were added

A map in Go has no order, so `ListAvailableBooks` in `library/library.go` returns books in a random order. I would add a slice of IDs to the `Library` struct, for example `order []string`, and keep the `Books` map for fast lookup by ID. In `AddBook`, after the duplicate check passes, I would also append `b.ID` to `order`. `ListAvailableBooks` would then loop over `order` instead of over the map, get each book with `l.Books[id]` and keep it if `IsBorrowed` is false. `NewLibrary` would not need a change, because `append` works on a nil slice, unlike writing to a nil map, which panics.

## 5. Checkpoint

This was a self-check, done on 14.12, using the five reviewer checks.

1. `go run .` starts, the main menu works, and `go vet ./...` reports nothing.
2. Library: adding `B1` twice gives `book with ID B1 exists`, and borrowing `B7` gives `book with ID B7 does not exist`.
3. Shapes: the 3-4-5 triangle prints `area: 6.00` and `perimeter: 12.00`.
4. Bank: a deposit of `0` gives `amount must be more than 0`, a withdrawal of `80` with a balance of `50` gives `amount must not exceed balance`, and the history shows only `deposit 50.00`.
5. Clearest name: `ListAvailableBooks`, because it says exactly what it returns. Least clear name: `shape` in `shapes/demo.go`, because it holds a slice of all shapes but sounds like one shape.

All checks passed. The only finding was the name `shape`, so after the check I renamed it to `shapeList`.
