package main

import (
	"fmt"
	"unicode/utf8"
)

func dataTypes() {
	var myString string
	myString = "Hello World" // can be declared by "" or ``
	fmt.Println(myString)
	myString = `Hello
World!`
	fmt.Println(myString)

	var intNum16 int16 = 32767
	intNum16 += 1 // Overflow will happen
	fmt.Println(intNum16)
	var uintNum16 uint16 = 32767
	uintNum16 += 1 // Overflow will not happen
	fmt.Println(uintNum16)

	// int can be minuplated by the number of bits we require
	// int16 -> 16 bit long (-2^15 to 2^15 - 1)
	// same for int32 and int 64, by default int means 32 bits or 64 bits
	// float also have same meaning

	var myFloat float32 = 12345678.9 // shows in a scientific form
	fmt.Println(myFloat)             // 1.2345679e+07
	var myFloatNum float64 = 12345678.9
	fmt.Println(myFloatNum) // also shows in scientific form but 1.23456789e+07

	// Type conversion
	var convertedRes float32 = myFloat + float32(uintNum16)
	fmt.Println(convertedRes)

	fmt.Println(len("y"))                    // will give the length of string
	fmt.Println(utf8.RuneCountInString("y")) // does the same

	// rune is similiar to char. But fundamental diff is size.
	// char is 1 byte, represents ASCII only
	// rune is 4 byte, alias to int32 and represents Unicode perfectly
	// including emojis also.
	var myRune rune = 'a'
	fmt.Println(myRune) // prints are ACSII value

	// Shortcuts
	// Like JS, Golang can automatically declare variable type if not mentioned
	var autoDeclare = "variable is set to string automatically"
	fmt.Println(autoDeclare)
	// if you do not want to write var, type like this
	noVar := "no var typped"
	var1, var2 := 1, 2
	fmt.Println(noVar)
	fmt.Println(var1)
	fmt.Println(var2)

	// constant values
	const pi float32 = 3.14159
	fmt.Print("value of pi is: ")
	fmt.Print(pi)
}

// Uncomment this portion to run the code
// func main() {
// 	dataTypes()
// }
