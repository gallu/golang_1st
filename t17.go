package main

import "fmt"

func hoge(i, j int) int {
	return i + j
}
func foo(i, j int) int {
	return i - j
}

type Bar struct{}

func (b *Bar) hoge(i, j int) int {
	return i * j
}
func (b *Bar) foo(i, j int) int {
	return i / j
}

func main() {
	var f func(int, int) int
	{
		f = hoge
		r := f(1, 2)
		fmt.Println(r)
	}
	{
		f = foo
		r := f(1, 2)
		fmt.Println(r)
	}
	b := &Bar{}
	{
		f = b.hoge
		r := f(1, 2)
		fmt.Println(r)
	}
	{
		f = b.foo
		r := f(1, 2)
		fmt.Println(r)
	}

}
