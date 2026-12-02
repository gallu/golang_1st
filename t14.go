package main

import "fmt"

func test(i int) bool {
	fmt.Println(i)
	if 5 <= i {
		return false
	}
	return true
}

func main() {

	fmt.Println("start")
Label:
	for i := 0; i < 10; i++ {
		if r := test(i); !r {
			break Label
		}
	}

	fmt.Println("end")

}
