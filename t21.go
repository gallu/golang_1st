package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Start")

	if true {
		fmt.Println("Inside if block")
		defer func() {
			fmt.Println("Deferred function")
		}()
		fmt.Println("Exiting if block")
	}
	time.Sleep(2 * time.Second) // 修正: time.Sleepを使用
	fmt.Println("End")
}
