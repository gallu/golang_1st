package main

import "fmt"

func Hoge() (string, bool) {
	return "hoge", true
}

func main() {
	{
		var str string
		//
		fmt.Printf("%p, %v \n", &str, str)

		// これは多分、宣言された変数に入るんだよね
		str, flg := Hoge()
		fmt.Printf("%p, %v, %v \n", &str, str, flg)
	}
	fmt.Println("")
	{
		var str string
		//
		fmt.Printf("%p, %v \n", &str, str)

		// これだとどうなる？
		if str, flg := Hoge(); flg {
			// ダメだねぇ違う変数になっちゃうよ……
			fmt.Printf("%p, %v \n", &str, str)
		}

		fmt.Printf("%p, %v \n", &str, str)
	}
}
