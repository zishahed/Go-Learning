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
	fmt.Print(array1[1:4])
}

func main() {
	arrays()
}
