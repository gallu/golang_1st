package main

import "fmt"

type Hoge struct {
	ID int
}

func Exec(awk []int) (*Hoge, []int) {
	return &Hoge{
		ID: 123,
	}, awk
}

func main() {
	// これは シャドーイング 発生するよねぇ
	{
		awk := []int{1, 2}
		if h, awk := Exec(awk); h != nil {
			awk = append(awk, 888, 999)
			fmt.Println(awk)
		}
		fmt.Println(awk)

	}

	// こっちだと、いける？
	{
		awk := []int{1, 2}
		h, awk := Exec(awk)
		if h != nil {
			awk = append(awk, 888, 999)
			fmt.Println(awk)
		}
		fmt.Println(awk)
	}
}
