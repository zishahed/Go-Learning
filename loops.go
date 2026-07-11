package main

import "fmt"

func loops() {
	// Golang has loops like every other language
	// But it covers all type of loops with single keyword that is `for`
	// there is no existance of `while` or `do...while`, we achieve them with `for`

	// Here is a code for printing 1 to 10 using `for loop`
	for i := 1; i <= 10; i++ {
		fmt.Print(i)
		fmt.Print(" ")
	}
	fmt.Println()

	// Here is a code for printing 11 to 20 using `while loop`
	i := 11
	for i <= 20 {
		fmt.Print(i)
		fmt.Print(" ")
		i += 1
	}
	fmt.Println()

	// Here is a code for printing 21 to 30 using `do...while loop`
	i = 21
	for {
		fmt.Print(i)
		fmt.Print(" ")
		if i >= 30 {
			break
		}
		i += 1
	}
	fmt.Println()

	// Here how we generally iterate over an array / slice using for loop
	var arr = [5]uint8{255, 254, 253, 252, 251}
	for index, val := range arr {
		fmt.Printf("Index: %v and Value: %v", index+1, val)
		fmt.Println()
	}

	// Here we can take inputs in a index using loop
	var arrScan = [6]uint8{}
	for index := range arr {
		fmt.Printf("Put value in index %v [0 to 255]: ", index)
		fmt.Scan(&arrScan[index])
		fmt.Println()
	}
	for index, val := range arrScan {
		fmt.Printf("Index: %v and Value: %v", index+1, val)
		fmt.Println()
	}
	// The 6th position will contain value 0 as it was not initialized with a value
}

// func main() {
// 	loops()
// }
