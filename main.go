package main

import "fmt"

func Intersection(first, second []int) {
	cartina := make(map[int]struct{})
	for _, value := range first {
		cartina[value] = struct{}{}
	}
	for _, value := range second {
		if _, ok := cartina[value]; ok {
			fmt.Println(value)
		}
	}
}
func main() {

	first := []int{1, 2, 3}
	second := []int{2, 3, 4}
	Intersection(first, second)
}
