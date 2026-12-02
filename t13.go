package main

import "fmt"

type Hoge struct {
	Id int
}

func f(h Hoge) {
	fmt.Printf("%+v \n", h)
}

func main() {
	{
		h := Hoge{
			Id: 10,
		}
		f(h)
		// f(nil)
	}
}
