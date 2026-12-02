package main

import "fmt"

type Param struct {
	count int
}

func Hoge(p *Param) {
	p.count++
}

func Foo(p Param) {
	p.count++
}

func main() {
	{
		p := &Param{}
		fmt.Println(p)

		Hoge(p)
		Hoge(p)
		Hoge(p)
		Hoge(p)
		Hoge(p)
		fmt.Println(p)
	}
	{
		p := Param{}
		fmt.Println(p)

		Foo(p)
		Foo(p)
		Foo(p)
		Foo(p)
		Foo(p)
		fmt.Println(p)
	}
}
