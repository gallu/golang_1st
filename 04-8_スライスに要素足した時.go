package main

import "fmt"

// これだと追加でけない
func hoge(iarr []int, i int) {
	iarr = append(iarr, i)
	fmt.Printf("\t%p\n", iarr)
}

// 多分「ふつーはこっち」
func hoge2(iarr []int, i int) []int {
	iarr = append(iarr, i)
	fmt.Printf("\t%p\n", iarr)

	return iarr
}

// ダブルポインタ的にしたらどなる？
// うんでけた。……けど、あんまりやらないのかねぇ？
func hoge3(iarr *[]int, i int) {
	*iarr = append(*iarr, i)
	fmt.Printf("\t%p, %p\n", *iarr, iarr)
}

func main() {
	{
		iarr := []int{}
		fmt.Printf("%p %+v \n", iarr, iarr)
		hoge(iarr, 1)
		hoge(iarr, 2)
		hoge(iarr, 3)
		fmt.Printf("%p %+v \n", iarr, iarr)
	}
	{
		iarr := []int{}
		fmt.Printf("%p %+v \n", iarr, iarr)
		iarr = hoge2(iarr, 1)
		iarr = hoge2(iarr, 2)
		iarr = hoge2(iarr, 3)
		fmt.Printf("%p %+v \n", iarr, iarr)
	}
	{
		iarr := []int{}
		fmt.Printf("%p %+v \n", iarr, iarr)
		hoge3(&iarr, 1)
		hoge3(&iarr, 2)
		hoge3(&iarr, 3)
		fmt.Printf("%p %+v \n", iarr, iarr)
	}

}
