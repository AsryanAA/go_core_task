package main

import "testing"

func TestSliceExample(t *testing.T) {
	input := []int{1, 2, 3, 4, 5, 6}
	expected := []int{2, 4, 6}

	result := sliceExample(input)

	if len(result) != len(expected) {
		t.Fatalf("expected len %d, got %d", len(expected), len(result))
	}

	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("expected %d, got %d", expected[i], result[i])
		}
	}
}

func TestAddElements(t *testing.T) {
	input := []int{1, 2, 3}
	result := addElements(input, 10)

	if result[len(result)-1] != 10 {
		t.Error("last element should be 10")
	}

	if len(result) != 4 {
		t.Error("slice length must increase")
	}
}

func TestCopySlice(t *testing.T) {
	input := []int{1, 2, 3}
	copyS := copySlice(input)

	input[0] = 999

	if copyS[0] == 999 {
		t.Error("copySlice returned reference, not independent copy")
	}
}

func TestRemoveElement(t *testing.T) {
	input := []int{10, 20, 30, 40}
	result := removeElement(input, 1)

	if len(result) != 3 {
		t.Fatalf("expected len=3, got %d", len(result))
	}

	if result[1] != 30 {
		t.Error("wrong element removed")
	}
}

func TestRemoveElementWrongIndex(t *testing.T) {
	input := []int{10, 20, 30}

	result := removeElement(input, -1)
	if len(result) != 3 {
		t.Error("wrong behavior on negative index")
	}

	result2 := removeElement(input, 10)
	if len(result2) != 3 {
		t.Error("wrong behavior on out-of-range index")
	}
}
