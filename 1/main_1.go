package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
)

func createVariables() (int, int, int, float64, string, bool, complex64) {
	dec := 42
	oct := 052
	hex := 0x2A
	f := 3.1415
	s := "Hello"
	b := true
	c := complex(float32(2), float32(5))

	return dec, oct, hex, f, s, b, c
}

func detectTypes(vars ...interface{}) []string {
	types := make([]string, len(vars))

	for i, v := range vars {
		types[i] = reflect.TypeOf(v).String()
	}

	return types
}

func stringifyAll(vars ...interface{}) string {
	result := ""

	for _, v := range vars {
		result += fmt.Sprintf("%v", v)
	}

	return result
}

func toRuneSlice(s string) []rune {
	return []rune(s)
}

func hashRunes(runes []rune, salt string) string {
	// вставляем соль в середину
	mid := len(runes) / 2
	newRunes := append([]rune{}, runes[:mid]...)
	newRunes = append(newRunes, []rune(salt)...)
	newRunes = append(newRunes, runes[mid:]...)

	// вычисляем SHA256
	hash := sha256.Sum256([]byte(string(newRunes)))

	return hex.EncodeToString(hash[:])
}

func main() {
	// создаем переменные
	dec, oct, hexNum, f, s, b, c := createVariables()

	// определяем типы
	types := detectTypes(dec, oct, hexNum, f, s, b, c)

	fmt.Println("типы переменных:")
	for _, t := range types {
		fmt.Println(" -", t)
	}

	// преобразуем в строку
	allStr := stringifyAll(dec, oct, hexNum, f, s, b, c)
	fmt.Println("\nобъединённая строка:", allStr)

	// срез рун
	runes := toRuneSlice(allStr)
	fmt.Println("срез рун:", runes)

	// SHA256 c солью
	hash := hashRunes(runes, "go-2024")
	fmt.Println("\nSHA256:", hash)
}
