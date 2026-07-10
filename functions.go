package main

import (
	"errors"
	"fmt"
)

// Golang can return multiple values in single function
// Put the data types that you want to return beside the parameters
func division(num1 int, num2 int, err error) (int, int, error) {
	if num2 == 0 {
		err = errors.New("Cannot divide by zero")
		return 0, 0, err
	}
	result := num1 / num2
	remainder := num1 % num2
	return result, remainder, err
}

// error is also a data type
// if denominator is 0, it throws an error
// we simplify the error message/ we can handle errors
func functions() {
	fmt.Println("This is a demo go file to understand functions")

	var err error // error declare, by defaults its value is nil (similiar meaning to null)
	numerator, denominator := 11, 0

	res1, res2, err := division(numerator, denominator, err)
	if err == nil {
		fmt.Printf("The division result is %v and remainder is %v", res1, res2)
	} else {
		fmt.Println(err.Error())
	}
}

// func main() {
// 	functions()
// }
