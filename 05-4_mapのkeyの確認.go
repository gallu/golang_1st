package main

import "fmt"

type Key1 struct {
	Id int
}

type Key2 struct {
	Name string
}

func (k *Key1) keyFunc() {}
func (k *Key2) keyFunc() {}

type IKey interface {
	keyFunc()
}

func NewKey(t int, Id int, Name string) IKey {
	if t == 1 {
		return &Key1{
			Id: Id,
		}
	}
	// else
	return &Key2{
		Name: Name,
	}
}

func main() {
	// なるほど、インタフェースにすると「ポインタ」がkeyになるから「違うポインタ」だと「違うkey」なのか……
	{
		h := map[IKey]int{}
		key := NewKey(1, 1, "hoge")
		h[key] = 111
		key = NewKey(1, 1, "hoge")
		h[key] = 222

		fmt.Printf("%#v \n", h)
	}

	// こっちだと「実態」でみるから、(ポインタが違っても)同じ値なら「同じkey」とみなされる、っと
	{
		h := map[Key1]int{}
		key := Key1{Id: 1}
		fmt.Printf("Key  %p \n", &key)
		h[key] = 111
		key2 := Key1{Id: 1}
		h[key2] = 222
		fmt.Printf("key2 %p \n", &key2)

		fmt.Printf("%#v \n", h)
	}
}
