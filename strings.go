package main

import "fmt"

func strings() {
	var myString string = "résumé"
	fmt.Println(myString[0]) // we will get 114, ASCII for `r`
	fmt.Println(myString[1]) // that's not even in ASCII, so why 195?
	// Let's figure out the data type of each charecter of the string
	fmt.Printf("%v, %T", myString[1], myString[1]) // we get unit8 as the type!!
	fmt.Println()
	// Let us print every element now, including that non ASCII value `é`
	for i, v := range myString {
		fmt.Printf("Index: %v, Value: %v, Type: %T", i, v, v)
		fmt.Println()
	}
	// Now its showing int32 as Type and skipped 2nd index.
	// To understand the logic behind it, we need to understand UTF-8 encoding
	// Go source code is always UTF-8 encoding
	// Learn how UTF-8 encodes the charecter `é`.

	// Length is 8, although there are 6 charecters!
	// Because `len` function gives the number of bytes, not charecters
	fmt.Printf("The length of 'myString' is %v", len(myString))
	fmt.Println()

	// An easy way to handle strings is to cast them to an array of runes
	// rather than dealing with the underlying byte array of a string
	var myRune = []rune("résumé")
	fmt.Println(myRune[1]) // we correctly get 233, it's Unicode value
	fmt.Printf("%v, %T", myRune[1], myRune[1])
}

func main() {
	strings()
}
