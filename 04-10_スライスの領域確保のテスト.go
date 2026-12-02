package main

import "fmt"

func main() {
	var wk []string

	for i := 0; i < 100; i++ {
		wk = append(wk, "Hello")
		fmt.Println("cap", cap(wk))
	}
}
