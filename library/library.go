package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book already exists")
	}

	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book not found")
	}

	if book.IsBorrowed {
		return fmt.Errorf("book is already borrowed")
	}

	book.IsBorrowed = true
	l.Books[id] = book

	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book not found")
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book is not borrowed")
	}

	book.IsBorrowed = false
	l.Books[id] = book

	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var books []Book

	for _, book := range l.Books {
		if !book.IsBorrowed {
			books = append(books, book)
		}
	}

	return books
}

func Run() {
	lib := NewLibrary()

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")

		var choice int
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var book Book

			fmt.Print("ID: ")
			fmt.Scan(&book.ID)

			fmt.Print("Title: ")
			fmt.Scan(&book.Title)

			fmt.Print("Author: ")
			fmt.Scan(&book.Author)

			err := lib.AddBook(book)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added")
			}

		case 2:
			var id string
			fmt.Print("Book ID: ")
			fmt.Scan(&id)

			err := lib.BorrowBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed")
			}

		case 3:
			var id string
			fmt.Print("Book ID: ")
			fmt.Scan(&id)

			err := lib.ReturnBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned")
			}

		case 4:
			for _, book := range lib.ListAvailableBooks() {
				fmt.Println(book.ID, book.Title, book.Author)
			}

		case 0:
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
