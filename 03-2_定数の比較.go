package main

import "fmt"

type ConstTypeHoge uint

const (
	HogeConst ConstTypeHoge = 1
	FooConst  ConstTypeHoge = 2
	BarConst  ConstTypeHoge = 3
)

func hoge(i ConstTypeHoge) {
	fmt.Println(i)
}

func main() {
	{
		i := uint(1)
		hoge(ConstTypeHoge(i)) // キャストはこのやり方で
	}
}
