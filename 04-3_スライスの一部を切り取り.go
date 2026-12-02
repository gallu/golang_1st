package main

import "fmt"

func main() {
	{
		sl := []int{0, 1, 2}
		fmt.Printf("%#v \n", sl)
		// 先頭の除去(全体的に半開区間(左閉右開区間)なんだねぇ)
		sl = sl[1:]
		fmt.Printf("先頭 %#v \n\n", sl)
	}
	{
		sl := []int{0, 1, 2}
		fmt.Printf("%#v \n", sl)
		// 真ん中抜くのは面倒だねぇ
		pos := 1
		sl = append(sl[:pos], sl[pos+1:]...)
		fmt.Printf("真ん中%#v \n\n", sl)
	}
	{
		// ひねた先頭抜き
		sl := []int{0, 1, 2}
		fmt.Printf("%#v \n", sl)
		pos := 0
		sl = append(sl[:pos], sl[pos+1:]...)
		fmt.Printf("ひ先頭 %#v \n\n", sl)
	}
	{
		// ひねた末尾抜き
		sl := []int{0, 1, 2}
		fmt.Printf("%#v \n", sl)
		pos := 2
		sl = append(sl[:pos], sl[pos+1:]...)
		fmt.Printf("ひ末尾 %#v \n\n", sl)
	}
	{
		sl := []int{0}
		fmt.Printf("%#v \n", sl)
		// 要素が1個の時は?
		pos := 0
		sl = append(sl[:pos], sl[pos+1:]...)
		fmt.Printf("要素単独 %#v \n\n", sl)
	}
	{
		sl := []int{0, 1, 2}
		fmt.Printf("%#v \n", sl)
		// 末尾の除去
		sl = sl[:2]
		fmt.Printf("末尾 %#v \n\n", sl)
	}
	{
		sl := []int{0, 1, 2}
		fmt.Printf("%#v \n", sl)
		// これで先頭？
		pos := 0
		sl = append(sl[:pos], sl[pos+1:]...)
		fmt.Printf("先頭？ %#v \n\n", sl)
	}
	{
		sl := []int{0, 1, 2}
		fmt.Printf("%#v \n", sl)
		// これで末尾？
		pos := 2
		sl = append(sl[:pos], sl[pos+1:]...)
		fmt.Printf("末尾？ %#v \n\n", sl)
	}
	{
		sl := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
		sl2 := sl[0:10]
		fmt.Println("切り抜き", sl2)
	}
	{
		sl := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
		/*
			// これ、パニックになるんだ
			sl2 := sl[0:10]
			fmt.Println("切り抜き(足りない系)", sl2)
		*/
		sl2 := sl
		if len(sl) > 10 {
			fmt.Println("cut")
			sl2 = sl[0:10]
		}
		fmt.Println("切り抜き(足りない系)", sl2)
	}
}
