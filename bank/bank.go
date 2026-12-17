package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	b.Balance += amount
	b.Transactions = append(b.Transactions,
		fmt.Sprintf("Deposit: %.2f", amount))

	return nil
}
func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}

	b.Balance -= amount
	b.Transactions = append(b.Transactions,
		fmt.Sprintf("Withdraw: %.2f", amount))

	return nil
}
func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
func Run() {
	account := BankAccount{
		AccountNumber: "001",
		HolderName:    "Beknur",
		Balance:       0,
	}

	for {
		fmt.Println("\n=== Bank Account ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scan(&amount)

			err := account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful")
			}

		case 2:
			var amount float64
			fmt.Print("Enter amount: ")
			fmt.Scan(&amount)

			err := account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful")
			}

		case 3:
			fmt.Printf("Balance: %.2f\n", account.GetBalance())

		case 4:
			fmt.Println("Transaction history:")
			for _, transaction := range account.Transactions {
				fmt.Println(transaction)
			}

		case 0:
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
