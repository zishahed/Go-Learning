package main

import "fmt"

// maps are basically pair of key and corresponding value
// map = {"key" : "value"}
func maps() {
	// two ways to declare map
	var myMap map[string]uint8 = make(map[string]uint8)
	fmt.Println(myMap) // will print map[], cause no values are put

	var myMap2 = map[string]uint8{"Ajwad": 23, "Sayed": 45}
	fmt.Println(myMap2)
	// If one knows the key he can retrive two type of values.
	// One is the value of the key and another is a bool
	// If the bool is true the key exists, otherwise it does not
	var value, exists = myMap2["Shahed"]
	if exists {
		fmt.Printf("Key exists and it's value is %v", value)
		fmt.Println()
	} else {
		fmt.Println("Invalid Key")
	}
	for name := range myMap2 {
		fmt.Printf("Name: %v\n", name)
	}
	fmt.Println()
}

// func main() {
// 	maps()
// }
