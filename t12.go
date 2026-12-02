package main

import "fmt"

type Hoge struct{}

func (h *Hoge) Log(id int) bool {
	fmt.Printf("id %v, name %v \n", id, "hoge")
	return true
}

func (h *Hoge) Log2(id int) bool {
	fmt.Printf("id %v, add %v \n", id, "add")
	return false
}

func f(f1 func(int) bool, id int) bool {
	return f1(id)
}

func main() {
	{
		h := Hoge{}
		b := f(h.Log, 1)
		fmt.Printf("%+v \n", b)
	}
	{
		h := Hoge{}
		b := f(h.Log2, 1)
		fmt.Printf("%+v \n", b)
	}
	{
		age := 123
		b := f(func(id int) bool {
			fmt.Printf("id %v, %v, 無名関数だよ！！ \n", id, age)
			return true
		}, 1)
		fmt.Printf("%+v \n", b)
	}
}
