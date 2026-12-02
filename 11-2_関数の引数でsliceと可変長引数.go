package main

import "fmt"

type Data struct {
	ID   uint64
	Name string
}

func hoge(d []Data) {
	fmt.Printf("hoge\t%p\t%p \n", d, &d[0])
}

func foo(d ...Data) {
	fmt.Printf("foo\t%p\t%p \n", d, &d[0])
}

func main() {
	awk := []Data{
		Data{
			ID:   1,
			Name: "111",
		},
		Data{
			ID:   2,
			Name: "222",
		},
	}
	//
	fmt.Printf("main\t%p\t%p \n", awk, &awk[0])

	//
	hoge(awk)           // まぁここは予想通り「mainと同じ」
	foo(awk...)         // ここまでは「mainと同じ」なんだ。多分「sliceを展開」「sliceで受け取り」だから、コンパイラが最適化してる？
	foo(awk[0], awk[1]) // これはさすがに「新しいメモリ確保してる」ねぇ
	foo(awk[0])
}
