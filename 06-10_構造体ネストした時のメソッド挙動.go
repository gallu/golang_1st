package main

import "fmt"

type Hoge struct {
	Foo
}
type Foo struct {
	Bar
	Fuga
}
type Bar struct{}
type Fuga struct{}

func (b *Foo) fTest() {
	fmt.Println("Foo test")
}

func (b *Bar) test() {
	fmt.Println("Bar test")
}
func (b *Fuga) test() {
	fmt.Println("Fuga test")
}

func main() {
	h := Hoge{}
	h.Foo.fTest() // これは当然として
	h.fTest()     // これは呼べる
	// この辺もいける
	h.Foo.Bar.test()
	h.Foo.Fuga.test()
	// これは?
	// h.test() // ambiguous selector : なるほど「なんか返す」んじゃなくてエラーにするのか。まぁ合理的
}
