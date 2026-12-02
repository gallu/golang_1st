package main

import (
	"fmt"
	"slices"
)

func equalUnordered(a, b []uint64) bool {
    if len(a) != len(b) {
        return false
    }

    a2 := slices.Clone(a)
    b2 := slices.Clone(b)

    slices.Sort(a2)
    slices.Sort(b2)

    return slices.Equal(a2, b2)
}

func main() {
	s1 := []uint64{1, 2, 3}
	s2 := []uint64{1, 2, 3}
	s3 := []uint64{1, 3, 2}

	fmt.Println(equalUnordered(s1, s2))
	fmt.Println(equalUnordered(s1, s3))

	fmt.Println(s3)
}
