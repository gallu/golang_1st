package main

import (
	"fmt"
	"math/rand"
)

func main() {
	testList := []int{1, 2, 3, 4, 5}
	fmt.Println(testList)

	// とりあえずシャッフル
	rand.Shuffle(len(testList), func(i, j int) { testList[i], testList[j] = testList[j], testList[i] })

	// 割り切れなかったら数合わせ
	size := 4
	add := len(testList) % size
	if add != 0 {
		add = size - add
	}
	fmt.Println(size, "-> add", add)
	// fmt.Println(testList[0:add])

	testList = append(testList, testList[0:add]...)

	fmt.Println(testList)

}
