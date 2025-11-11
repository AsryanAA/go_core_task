package main

import (
	"testing"
)

func TestRandomGeneratorLengthAndRange(t *testing.T) {
	n := 100
	minNum := 5
	maxNum := 15

	ch := RandomGenerator(n, minNum, maxNum)
	count := 0

	for num := range ch {
		count++
		if num < minNum || num >= maxNum {
			t.Errorf("number %d out of range [%d, %d)", num, min, max)
		}
	}

	if count != n {
		t.Errorf("expected %d numbers, got %d", n, count)
	}
}

func TestRandomGeneratorEmpty(t *testing.T) {
	ch := RandomGenerator(0, 0, 10)
	count := 0

	for range ch {
		count++
	}

	if count != 0 {
		t.Errorf("expected 0 numbers, got %d", count)
	}
}
