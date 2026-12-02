package main

import (
	"fmt"
)

type Hoge struct {
	ID int
}

func hhh(h **Hoge) {
	(*h) = nil
}

func  ccc(h *Hoge) *Hoge {
	h2 := &Hoge {
		ID: h.ID,
	}
	return h2;
}

func main() {
	hoge := &Hoge {
		ID: 1,
	}
	phoge := &hoge
	fmt.Println(hoge, phoge)
	hoge2 := ccc(hoge)
	phoge2 := &hoge2

	hhh(phoge2)
	fmt.Println(hoge, phoge)
}


