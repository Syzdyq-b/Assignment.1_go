package main

import (
	"fmt"

	"github.com/syzdyq-b/assignment1/bank"
	"github.com/syzdyq-b/assignment1/company"
	"github.com/syzdyq-b/assignment1/library"
	"github.com/syzdyq-b/assignment1/shapes"
)

func main() {
	for {
		fmt.Println("\n=== Main Menu ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		var choice int
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			library.Run()
		case 2:
			shapes.Run()
		case 3:
			company.Run()
		case 4:
			bank.Run()
		case 0:
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
