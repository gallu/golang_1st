package main

import "fmt"

func main() {
	for i := 100; i < 500; i++ {
		var f float32 = float32(i) / 100
		s := fmt.Sprintln(float64(f))
		if len(s) > 5 {
			fmt.Println(f, "->", s)
		}
	}

}
