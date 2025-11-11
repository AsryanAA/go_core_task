package main

import (
	"fmt"
	"math/rand"
	"time"
)

// 1. Генерация случайного слайса
func generateSlice() []int {
	rand.NewSource(time.Now().UnixNano())
	s := make([]int, 10)

	for i := 0; i < 10; i++ {
		s[i] = rand.Intn(100) // числа от 0 до 99
	}

	return s
}

// 2. Возврат только четных чисел
func sliceExample(s []int) []int {
	var result []int

	for _, v := range s {
		if v%2 == 0 {
			result = append(result, v)
		}
	}

	return result
}

// 3. Добавление элемента в конец
func addElements(s []int, value int) []int {
	return append(s, value)
}

// 4. Копия слайса
func copySlice(s []int) []int {
	newSlice := make([]int, len(s))

	copy(newSlice, s)

	return newSlice
}

// 5. Удаление элемента по индексу
func removeElement(s []int, index int) []int {
	if index < 0 || index >= len(s) {
		return s // безопасное поведение
	}

	return append(s[:index], s[index+1:]...)
}

func main() {
	// генерируем исходный слайс
	originalSlice := generateSlice()
	fmt.Println("оригинальный слайс:", originalSlice)

	// четные
	evenSlice := sliceExample(originalSlice)
	fmt.Println("четные элементы:", evenSlice)

	// добавление
	newSlice := addElements(originalSlice, 999)
	fmt.Println("после addElements:", newSlice)

	// копирование
	copied := copySlice(originalSlice)
	fmt.Println("копия:", copied)

	originalSlice[0] = -1

	fmt.Println("изменённый оригинал:", originalSlice)
	fmt.Println("копия не изменилась:", copied)

	// удаление элемента
	removed := removeElement(originalSlice, 3)
	fmt.Println("после удаления элемента по индексу 3:", removed)
}
