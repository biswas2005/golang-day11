package goerrors

import (
	"fmt"
)

func Set2() {

	defer func() {
		r := recover()
		if r != nil {
			fmt.Println("Recover from Panic:", r)
		}
	}()

	var n int
	fmt.Println("Enter a number:")
	fmt.Scan(&n)

	if n < 0 {
		panic(fmt.Sprintf("Number cannot be %d ,must be non negative number.", n))
	}
	fmt.Println("Square:", n*n)
	defer func() {
		balance := 200
		var amt int
		fmt.Println("Enter amount to withdraw:")
		fmt.Scan(&amt)
		if amt > balance {
			panic(fmt.Sprintf("Available Balance %d,cannot withdraw more", balance))
		}
		fmt.Printf("Amount %d has been withdrawn", amt)
	}()
	slice()
}

func slice() {
	defer func() {
		r := recover()
		if r != nil {
			fmt.Println("Recovered from panic", r)
		}
	}()
	list := []int{2, 3, 4}
	var index int
	fmt.Println("Enter Index:")
	fmt.Scan(&index)
	if list[index] > len(list)+1 {
		panic("Index is out of range.")
	}
	fmt.Println("Value is", list[index])
}
