package goerrors

import "fmt"

func Problem() {
	safeDivide(10, 0)
	fmt.Println("Program continues...")
}
func safeDivide(a, b int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered:", r)
		}
	}()
	if b == 0 {
		panic("Not divisible by Zero")
	}
	fmt.Println("Result:", a/b)
}
