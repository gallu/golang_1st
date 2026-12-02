package main

import "fmt"

type Hoge struct {
	ID   int
	Name string
}

func NewHoge(id int, name string) *Hoge {
	return &Hoge{
		ID:   id,
		Name: name,
	}
}

func main() {
	// 適当にスライス作る
	s := []*Hoge{}
	s = append(s, NewHoge(1, "na"))
	s = append(s, NewHoge(2, "me"))
	for k, v := range s {
		fmt.Println(k, v)
	}

	for _, v := range s {
		v.Name = v.Name + "sss"
	}

	for k, v := range s {
		fmt.Println(k, v)
	}
}
