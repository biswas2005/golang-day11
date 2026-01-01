package practiceSet

import "fmt"

func MiniATM() {
	defer fmt.Println("Transaction Ended..")
	defer func() {
		r := recover()
		if r != nil {
			fmt.Println("Recovered from Panic:", r)
		}
	}()
	Balance := 1000
	fmt.Println("<SBI ATM>")
	fmt.Println("1.Check Balance.")
	fmt.Println("2.Deposit")
	fmt.Println("3.Withdraw")

	var choice int
	fmt.Println("Enter your Choice:")
	fmt.Scan(&choice)

	switch choice {
	case 1:
		fmt.Println("Available Balance", Balance)
	case 2:
		var amount int
		fmt.Println("Enter an Amount to Deposit:")
		fmt.Scan(&amount)
		Balance += amount
		fmt.Println("Updated Balance:", Balance)
	case 3:
		var amount int
		fmt.Println("Enter an amount to Withdraw:")
		fmt.Scan(&amount)
		if amount > Balance {
			panic(fmt.Sprintf("Not enough banalce, %d available balance", Balance))
		}
		Balance -= amount
		fmt.Printf("Amount %d has been deducted", amount)
		fmt.Println("\nUpdated Balance:", Balance)
	default:
		panic("Invalid Action.")
	}

}
