package main

import "fmt"

// arrays are 0 indexed
func arrays() {
	// can be declared in two ways
	// using var arrayName = [len]dataType{vals}
	// if third bracket has [3] or any number then array size is defined
	// if written [...] then array size is inferred
	var array1 = [5]int32{1, 2, 3, 4, 5}
	array2 := [...]float32{3.1415, 2.2143, 4.665, 5.8793, 4.6772}
	array3 := [...]string{"Ajwad", "Rakin", "Sayed:FornTLE", "Mihir:CryptoFinalBoss", "Tahmid"}

	fmt.Println(array1)
	fmt.Println(array2)
	fmt.Println(array3)

	// you can manipulate what element to print from one array
	fmt.Println(array3[3]) // 3 + 1 = 4th element
	// you can print the memory addresses
	fmt.Print(&array2[0], &array2[1], &array2[2], &array2[3])
	fmt.Println()
	// you can print definite portions from a array
	fmt.Println(array1[1:4])

	// Slices wrap arrays to give a more general, powerful,
	// and convenient interface to sequences of data
	fmt.Printf("The length of array1 is %v and capacity is %v", len(array1), cap(array1))
	// use slice to append value 6. It checks wheather it is possible to allocate the val
	// within the given capacity
	var mySlice []int32 = array1[:] // make a slice out of array1
	mySlice = append(mySlice, 6)
	fmt.Println()
	fmt.Printf("The length of mySlice is %v and capacity is %v", len(mySlice), cap(mySlice))
	fmt.Println()
	mySlice = append(mySlice, 7, 8)
	fmt.Printf("The length of mySlice is %v and capacity is %v", len(mySlice), cap(mySlice))
	// By this point you can see capacity is upto 12 but only upto 8th position is used.
	// You cannot access 9, 10, 11 and 12th position, try:
	//fmt.Println(mySlice[9])
	// you can put values there by appending and then access them
	fmt.Println()
	// we can add two slices together into one
	var mySlice2 []int32 = []int32{4, 5, 10}
	mySlice = append(mySlice, mySlice2...)
	fmt.Println(mySlice)
}

// func main() {
// 	arrays()
// }
