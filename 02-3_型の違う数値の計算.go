package main

import "fmt"

func main() {
	{
		// これだと「int型」になる(から、0)
		v := 80 / 100 * 100
		fmt.Printf("1. %T, %v \n", v, v)
	}
	{
		// これだとfloat64になって意図通り
		v := float64(80) / 100 * 100
		fmt.Printf("2. %T, %v \n", v, v)
	}
	{
		// こっちは「型はfloat」になるけど値が0になるから、ダメ
		v := 80 / 100 * float64(100)
		fmt.Printf("3. %T, %v \n", v, v)
	}
	{
		// 普通にok。計算順位ぽいねぇまぁそうか
		v := 1 + float64(80)/100*100
		fmt.Printf("4. %T, %v \n", v, v)

	}
	{
		// これは普通にありぽい
		v := 80 / float64(100) * 100
		fmt.Printf("5. %T, %v \n", v, v)
	}
	{
		// 「計算して０」をキャストだから、これじゃダメ
		v := float64(80/100) * 100
		fmt.Printf("6. %T, %v \n", v, v)
	}
	{
		// 両方キャストするといける。片方キャストだとNG
		i := uint(80)
		j := uint(100)
		v := float64(i) / float64(j) * 100
		fmt.Printf("7. %T, %v \n", v, v)

	}

	// 駄目な子
	{
		// v := int64(10) * int16(3)
	}
}
