package main

import "fmt"

func main() {
	awk := make(map[int]bool)
	awk[1] = true

	fmt.Println(awk[1])
	fmt.Println(awk[10])
}