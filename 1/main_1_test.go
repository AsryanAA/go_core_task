package main

import (
	"testing"
)

func TestCreateVariables(t *testing.T) {
	dec, oct, hexNum, f, s, b, c := createVariables()

	if dec != 42 {
		t.Error("decimal value wrong")
	}

	if oct != 42 { // 052 = 42
		t.Error("octal value wrong")
	}

	if hexNum != 42 {
		t.Error("hex value wrong")
	}

	if f != 3.1415 {
		t.Error("float value wrong")
	}

	if s != "Hello" {
		t.Error("string value wrong")
	}

	if b != true {
		t.Error("bool value wrong")
	}

	if c != complex64(2+5i) {
		t.Error("complex value wrong")
	}
}

func TestStringifyAll(t *testing.T) {
	s := stringifyAll(1, 2, "A", true)

	expected := "12Atrue"

	if s != expected {
		t.Errorf("expected %s, got %s", expected, s)
	}
}

func TestToRuneSlice(t *testing.T) {
	runes := toRuneSlice("Hi")

	if len(runes) != 2 || runes[0] != 'H' || runes[1] != 'i' {
		t.Error("runes conversion error")
	}
}

func TestHashRunes(t *testing.T) {
	runes := []rune("abcd")

	hash1 := hashRunes(runes, "go-2024")
	hash2 := hashRunes(runes, "go-2024")

	if hash1 != hash2 {
		t.Error("hash must be deterministic")
	}

	hash3 := hashRunes(runes, "DIFF")

	if hash1 == hash3 {
		t.Error("hash must change when salt changes")
	}
}
