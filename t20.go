package main

import "fmt"

type HogeI interface {
	Get() string
}
type Hoge struct{}

func (h *Hoge) Get() string {
	return "HHH"
}

type FooI interface {
	Get() string
}
type Foo struct{}

func (h *Foo) Get() string {
	return "fff"
}

//	func f[T HogeI](s T) string {
//		return s.Get()
//	}
func f(s HogeI) string {
	return s.Get()
}

func main() {
	fmt.Println(f(&Hoge{}))
	fmt.Println(f(&Foo{}))
}
