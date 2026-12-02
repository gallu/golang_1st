package main

import (
	"encoding/json"
	"fmt"
	"math"
)

type SimpleDecimal int64 // 下二桁まで有効にしたいので、百分率相当なので100倍して持つ(から名前がPercentage)

func newSimpleDecimal(v float64) SimpleDecimal {
	// 丸め誤差対策
	epsepsilon := 1e-6
	if v >= 0 {
		v += epsepsilon
	} else {
		v -= epsepsilon
	}
	return SimpleDecimal(v * 100)
}
func (ap *SimpleDecimal) Sub(v float64) {
	*ap -= newSimpleDecimal(v)
}
func (ap *SimpleDecimal) Add(v float64) {
	*ap += newSimpleDecimal(v)
}

func (ap SimpleDecimal) GetValue() float64 {
	return float64(ap) / 100
}

func main() {
	{
		fmt.Printf("%.32f \n", 0.3)      // 0.29999999999999998889776975374843
		fmt.Printf("%.32f \n", 10*0.3)   // 3.00000000000000000000000000000000
		fmt.Printf("%d \n", int(10*0.3)) // 3
	}
	{
		tep := (float64(121) / float64(110)) * 100
		fmt.Printf("%d, %.32f \n", int(tep), tep)
		fmt.Printf("%.32f, %.32f \n", math.Ceil(tep), math.Floor(tep))
		fmt.Printf("%d \n", 121-int(tep))
	}
	{
		taxRate := float64(10)
		taxIncludedPrice := float64(121)

		// 消費税が切り捨てなので、税抜価格は切り上げで計算する
		// 110円になってほしい
		taxExcludedPrice := math.Ceil(taxIncludedPrice / float64(100+taxRate) * 100)

		// 11円になってほしい
		tax := taxIncludedPrice - taxExcludedPrice

		fmt.Println("11円になってほしい", tax)
	}
	{
		taxRate := float64(10)
		taxIncludedPrice := float64(121)

		// 消費税が切り捨てなので、税抜価格は切り上げで計算する
		// 110円になってほしい
		// XXX 切り上げだから「誤差分のマイナス」入れてから切り上げたらよさそ？
		taxExcludedPrice := math.Ceil(taxIncludedPrice/float64(100+taxRate)*100 - 0.00001)

		// 11円になってほしい
		tax := taxIncludedPrice - taxExcludedPrice

		fmt.Println("11円になってほしい", tax)
	}
	{
		f := newSimpleDecimal(127.6)
		fmt.Println(f.GetValue())

		ff := f.GetValue() - 75
		fmt.Println(ff)
	}
	{
		f := newSimpleDecimal(127.6)
		fmt.Println(f.GetValue())

		f.Sub(75)
		fmt.Println(f.GetValue())
	}
	{
		f := newSimpleDecimal(-8.08)
		fmt.Println(f.GetValue())

		f.Add(75)
		fmt.Println(f.GetValue())
	}
	// jsonにするときに壊れる？
	{
		data := map[string]interface{}{}

		f := newSimpleDecimal(127.6)
		fmt.Println(f.GetValue())
		data["f1"] = f.GetValue()

		f.Sub(75)
		fmt.Println(f.GetValue())
		data["f2"] = f.GetValue()

		json_string, err := json.Marshal(data)
		if err != nil {
			panic(err)
		}
		fmt.Println(string(json_string))
	}
}
