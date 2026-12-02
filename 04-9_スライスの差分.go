package main

import "fmt"

func main() {
	prefix := "H_"

	a1 := []string{
		"aaa",
		"bbb",
		"ccc",
		"ddd",
	}
	a2 := []string{
		"H_aaa",
		"H_ccc",
		"H_ddd",
		"H_zzz",
	}
	// map作る
	a1map := map[string]struct{}{}
	for _, v := range a1 {
		a1map[v] = struct{}{}
	}
	a2map := map[string]struct{}{}
	for _, v := range a2 {
		a2map[v] = struct{}{}
	}
	// 比較
	for k, _ := range a1map {
		kPre := prefix + k
		// 2にあったら両方消す
		if _, ok := a2map[kPre]; ok {
			delete(a1map, k)
			delete(a2map, kPre)
		}
	}
	fmt.Println("a1map", a1map)
	fmt.Println("a2map", a2map)
}
