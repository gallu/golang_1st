package main

import "fmt"

func main() {
	// int32 になる
	{
		s := "abcdefg"
		for _, v := range s {
			fmt.Printf("%T, %v \n", v, v)
		}
	}
	{
		s := "あいうえお"
		for _, v := range s {
			fmt.Printf("%T, %v \n", v, v)
		}
	}

	// uint8 になる
	{
		s := "abcdefg"
		for _, v := range []byte(s) {
			fmt.Printf("%T, %v, %v \n", v, v, string(v))
		}
	}
	{
		s := "あいうえお"
		for _, v := range []byte(s) {
			fmt.Printf("%T, %v, %v \n", v, v, string(v))
		}
	}

	// int32 になる
	{
		s := "abcdefg"
		for _, v := range []rune(s) {
			fmt.Printf("%T, %v, %v \n", v, v, string(v))
		}
	}
	{
		s := "あいうえお"
		for _, v := range []rune(s) {
			fmt.Printf("%T, %v, %v \n", v, v, string(v))
		}
	}

}
