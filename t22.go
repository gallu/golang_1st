package main

import (
	"fmt"
	"slices"
)

var listMap map[int]int

func hoge() int {
	list := make([]int, len(listMap))
	for _, v := range listMap {
		fmt.Println("cap", cap(list))
		list = append(list, v)
	}
	fmt.Println("list is", list)
	return slices.Max(list)
}

func main() {
	// 準備
	list := []int{
		259200,
		259200,
		259200,
		259200,
		604800,
		259200,
		259200,
		259200,
		259200,
		259200,
	}
	listMap = map[int]int{}
	for k, v := range list {
		listMap[k] = v
	}

	// 確認
	i := hoge()
	fmt.Println("i is ", i)
}
