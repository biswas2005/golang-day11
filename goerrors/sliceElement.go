package goerrors

import (
	"errors"
	"fmt"
)

func SliceElements() {

	slice := []int{2, 3, 4, 5}
	var a int
	fmt.Println("Enter element to search:")
	fmt.Scan(&a)
	val, err := searching(slice, a)
	if err != nil {
		fmt.Println("Error:", err)
	}
	fmt.Println("Number exist:", val)
}
func searching(slice []int, a int) (bool, error) {

	for i := 0; i < len(slice)-1; i++ {
		if slice[i] == a {
			return true, nil
		}
	}
	return false, errors.New("Slice has no such number.")
}
