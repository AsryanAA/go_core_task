package main

import "fmt"

func DifferenceStrings(slice1, slice2 []string) []string {
	exclude := make(map[string]struct{}, len(slice2))

	for _, s := range slice2 {
		exclude[s] = struct{}{}
	}

	var result []string
	for _, s := range slice1 {
		if _, found := exclude[s]; !found {
			result = append(result, s)
		}
	}

	return result
}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	diff := DifferenceStrings(slice1, slice2)

	fmt.Println("элементы из slice1, которых нет в slice2:", diff)
}
