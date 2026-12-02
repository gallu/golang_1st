package ast

import "fmt"

type Foo struct {
	Id   int
	Name string
}

func NewFoo() *Foo {
	return &Foo{}
}

func (h Foo) Test() {

}

func Test() {
	NewFoo()
	newFooSt()
	fmt.Println("type Foo struct")
}

type FooSt struct {
	Id   int
	Name string
}

func newFooSt() *FooSt {
	return &FooSt{}
}

func (h FooSt) Test() {

}
