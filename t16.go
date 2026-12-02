package main

import "fmt"

type Hoge struct{}

func main() {
	var i *Hoge
	var j *Hoge
	var r bool
	{
		i = nil
		j = nil
		r = (i == nil) != (j == nil)
		fmt.Println(i, j, r)
	}
	{
		i = &Hoge{}
		j = &Hoge{}
		r = (i == nil) != (j == nil)
		fmt.Println(i, j, r)
	}
	{
		i = &Hoge{}
		j = nil
		r = (i == nil) != (j == nil)
		fmt.Println(i, j, r)
	}

}
