package ast

import "fmt"

type Hoge struct {
	Id   int
	Name string
}

func NewHoge() *Hoge {
	return &Hoge{}
}

func (h Hoge) Test() {

}

func Test() {
	NewHoge()
	newHogeSt()
	fmt.Println("type Hoge struct")
}

type HogeSt struct {
	Id   int
	Name string
}

func newHogeSt() *HogeSt {
	return &HogeSt{}
}

func (h HogeSt) Test() {

}
