# Design Decisions

## 1. Maps and Slices

In library.go, I use a map to store books by their unique IDs. This allows me to find books quickly without searching through every element. In bank.go, I use a slice because transactions must be stored in order. Swapping these collections would make searching for books slower and maintaining transaction order more difficult.

## 2. Pointer Receivers

The Deposit and Withdraw methods in bank.go use pointer receivers. They need to modify the original bank account balance and transaction history. A value receiver would modify a copy of the account instead. To check this, I can deposit 5000 into an account with a zero balance and verify that GetBalance returns 5000.

## 3. Employee Interface

In company.go, the Company struct stores employees in a map of type map[uint64]Employee. Both FullTimeEmployee and PartTimeEmployee implement the GetDetails method. ListEmployees calls GetDetails for each employee. This allows the program to work with different employee types without checking their concrete types.

## 4. Change Request

I would add a slice of book IDs to the Library struct. The AddBook method would append each new book ID to this slice. The ListAvailableBooks method would iterate through the slice and retrieve books from the map. This would preserve the order in which books were added.

## 5. Checkpoint

I performed a self-check of my project. I tested the main menu, library error handling, shape calculations and bank transactions. I also checked the project using go vet ./... . All exercises worked correctly, and no additional changes were necessary.