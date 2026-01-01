package practiceSet

import (
	"errors"
	"fmt"
)

func Calculator() (int, error) {
	defer func() {

		r := recover()
		if r != nil {
			fmt.Println("Recovered from Panic:", r)
		}

	}()
	var val1, val2 int
	fmt.Println("Enter value 1:")
	fmt.Scan(&val1)
	var operator string
	fmt.Println("Enter operation:")
	fmt.Scan(&operator)
	fmt.Println("Enter value 2:")
	fmt.Scan(&val2)
	result := 0
	switch operator {
	case "+":
		result = val1 + val2
		fmt.Println("SUM:", result)
	case "-":
		result = val1 - val2
		fmt.Println("SUB:", result)
	case "/":
		result = val1 / val2
		if val2 == 0 {
			return 0, errors.New("Cannot divide by 0.")
		}
		fmt.Println("DIVISION:", result)
	default:
		panic("Invalid Operation.")
	}
	return result, nil
}
