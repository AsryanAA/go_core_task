package main

import (
	"fmt"
)

func IntersectIntSlices(a, b []int) (bool, []int) {
	setB := make(map[int]struct{}, len(b))

	for _, v := range b {
		setB[v] = struct{}{}
	}

	var result []int
	for _, v := range a {
		if _, found := setB[v]; found {
			result = append(result, v)
		}
	}

	return len(result) > 0, result
}

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	hasIntersection, intersected := IntersectIntSlices(a, b)

	fmt.Println("есть пересечения:", hasIntersection)
	fmt.Println("пересекающиеся значения:", intersected)
}
