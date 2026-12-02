package main

import "fmt"

func main() {
	fwk := []float32{
		6.95,
		6.92,
		2.53,
		5.83,
		4.23,
		4.2,
		5.46,
		4.48,
	}

	for _, f := range fwk {
		ff := float64(f)
		fmt.Println(f, "->", ff)
	}
}
