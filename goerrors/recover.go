package goerrors

import "fmt"

func Recover() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recoverd from panic:", r)
		}
	}()
	fmt.Println("Start")
	panic("Error")
	
}
