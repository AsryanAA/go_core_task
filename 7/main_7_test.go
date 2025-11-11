package main

import (
	"testing"
)

func generateChannel(nums []int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for _, n := range nums {
			ch <- n
		}
	}()

	return ch
}

func TestMergeChannels(t *testing.T) {
	ch1 := generateChannel([]int{1, 2, 3})
	ch2 := generateChannel([]int{4, 5})
	ch3 := generateChannel([]int{6})

	merged := MergeChannels(ch1, ch2, ch3)

	var got []int
	for v := range merged {
		got = append(got, v)
	}

	expected := map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 6: true}
	if len(got) != len(expected) {
		t.Fatalf("expected %d elements, got %d", len(expected), len(got))
	}

	for _, v := range got {
		if !expected[v] {
			t.Errorf("unexpected value %d in merged channel", v)
		}

		delete(expected, v)
	}
}

func TestMergeEmptyChannels(t *testing.T) {
	ch1 := generateChannel([]int{})
	ch2 := generateChannel([]int{})

	merged := MergeChannels(ch1, ch2)
	count := 0

	for range merged {
		count++
	}

	if count != 0 {
		t.Errorf("expected 0 elements, got %d", count)
	}
}
