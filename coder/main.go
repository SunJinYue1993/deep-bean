package main

import (
	"fmt"
)

func main() {
	ints := []int{1, 3, 4}
	fmt.Println(len(ints))
	fmt.Println(len(ints) / 2)
	fmt.Println(float64(len(ints) / 2))
	fmt.Println(ints[len(ints)/2])
}
