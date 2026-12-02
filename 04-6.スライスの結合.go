package main

import "fmt"

func main() {
	{
		arr := []int{}
		arr2 := []int{1, 2, 3}

		fmt.Println(arr, len(arr))
		fmt.Println(arr2, len(arr2))

		arr3 := append(arr, arr2...)
		fmt.Println(arr3, len(arr3))
	}

	{
		var arr []int
		arr = nil
		arr2 := []int{1, 2, 3}

		fmt.Println(arr, len(arr))
		fmt.Println(arr2, len(arr2))

		arr3 := append(arr, arr2...)
		fmt.Println(arr3, len(arr3))
	}

}
