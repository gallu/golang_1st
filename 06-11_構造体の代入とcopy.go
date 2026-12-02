package main

import "fmt"

type Data struct {
	Id   uint
	Name string
}

type Hoge struct {
	Datum *Data
	Flg   bool
	Flg2  bool
}

func f(h *Hoge) {
	h.Datum.Id = 0
	h.Flg = false
	h.Flg2 = false
}

func NewHoge() *Hoge {
	return &Hoge{
		Datum: &Data{
			Id:   10,
			Name: "hoge",
		},
		Flg:  true,
		Flg2: true,
	}
}

func main() {
	{
		// 破壊的変更になる
		h := NewHoge()
		f(h)
		fmt.Printf("%+v\n", h)
	}
	{
		// 変わらんわな
		h := NewHoge()
		h2 := h
		f(h2)
		fmt.Printf("%+v\n", h2)
	}
	{
		// これでいけるぽ？
		h := NewHoge()
		h2 := *h
		f(&h2)
		fmt.Printf("%+v\n", h)
		fmt.Printf("%+v\n", h.Datum) // うんDeep Copyにはならんねぇそりゃそうだろ
	}
}
