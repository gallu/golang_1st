package main

import "fmt"

type Hoge struct {
	ID   int
	Name string
}

func setHoge(h *Hoge) bool {
	h.ID = 123
	h.Name = "set name"

	return true
}

func main() {
	// これはいける
	{
		var h Hoge
		setHoge(&h)
		fmt.Println(h)
	}
	// これもいける
	{
		h := &Hoge{}
		setHoge(h)
		fmt.Println(h)
	}
	// これはダメ
	{
		// var h *Hoge
		// setHoge(h)
		// fmt.Println(h)
	}

}
