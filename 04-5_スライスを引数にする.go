package main

import "fmt"

type Hoge struct {
	Id int
}
type HogeList []*Hoge

func Test(list HogeList) {
	if list == nil {
		fmt.Println("list is nil")
	} else {
		for _, v := range list {
			fmt.Println("Id", v.Id)
		}
	}
}

func main() {
	{
		list := HogeList{}
		list = append(list, &Hoge{
			Id: 1,
		})
		list = append(list, &Hoge{
			Id: 2,
		})
		Test(list)
	}
	{
		Test(nil)
	}
}
