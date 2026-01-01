package goerrors

import (
	"errors"
	"fmt"
)

func ValidAge() {
	var age int
	fmt.Println("Enter age:")
	fmt.Scan(&age)

	ok, err := validation(age)
	if err != nil {
		fmt.Println("Validation faild:", err)
		return
	}
	fmt.Println("Valid age", ok)

}

func validation(a int) (bool, error) {

	if a < 18 {
		return false, errors.New("Minor")
	}
	return true, nil
}
