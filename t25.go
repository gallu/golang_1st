package main

import "fmt"

func main() {
	iwk := []int{1, 2, 3}
	fmt.Printf("%v \n", iwk)

	hash_map := map[string]int{
		"aa": 1,
		"bb": 2,
	}
	fmt.Printf("%v \n", hash_map)

	fmt.Printf("%v \n", nil)

	fmt.Printf("%v \n", 0.0)
}
