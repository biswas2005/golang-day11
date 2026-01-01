package goerrors

import "fmt"

func DeferPractice() {
	defer fmt.Println("Start")
	defer fmt.Println("Middle")
	defer fmt.Println("End")

	fmt.Println("File Opened.")
	defer fmt.Println("File Closed")
	fmt.Println("Accessing file...")
	for i := 0; i < 3; i++ {
		defer fmt.Println(i)
	}
}
