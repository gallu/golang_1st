package main

type Hoge struct {
	flg bool
}
type HogeSlice []Hoge

func (harr HogeSlice) GetCount() int {

	count := 0
	for _, h := range harr {
		if h.flg {
			count++
		}
	}
	return count
}

func main() {
	arr := HogeSlice{{true}, {false}, {true}}
	count := arr.GetCount()
	println(count)
}
