package main

import "fmt"

func main() {
	{
		s := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0}
		fmt.Printf("%p, %v, %v \n", s, len(s), cap(s))
		s = nil
		fmt.Printf("%p, %v, %v \n", s, len(s), cap(s))
		s = append(s, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0}...)
		fmt.Printf("%p, %v, %v \n", s, len(s), cap(s))
	}
	fmt.Println("")
	{
		s := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0}
		fmt.Printf("%p, %v, %v \n", s, len(s), cap(s))
		s = s[:0]
		fmt.Printf("%p, %v, %v \n", s, len(s), cap(s))
		s = append(s, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0}...)
		fmt.Printf("%p, %v, %v \n", s, len(s), cap(s))
	}
}
