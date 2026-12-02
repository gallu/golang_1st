package main

import (
	"fmt"
	"sort"
)

func sss(aaa []int) {
	sort.Slice(aaa, func(i, j int) bool {
		return aaa[i] < aaa[j]
	})
}

func main() {
	{
		awk := []int{2, 4, 6, 5, 23, 7, 8, 9}
		sort.Slice(awk, func(i, j int) bool {
			return awk[i] < awk[j]
		})
		fmt.Println(awk)
	}
	{
		awk := []int{2, 4, 6, 5, 23, 7, 8, 9}
		sss(awk)
		fmt.Println(awk)
	}
}
