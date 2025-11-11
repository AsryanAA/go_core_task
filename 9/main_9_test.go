package main

import (
	"reflect"
	"testing"
)

func TestCubePipeline(t *testing.T) {
	in := make(chan uint8)
	out := CubePipeline(in)

	go func() {
		defer close(in)

		in <- 2
		in <- 3
		in <- 4
	}()

	expected := []float64{8, 27, 64}
	var got []float64

	for val := range out {
		got = append(got, val)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("expected %v, got %v", expected, got)
	}
}

func TestCubePipelineEmpty(t *testing.T) {
	in := make(chan uint8)
	out := CubePipeline(in)

	close(in)

	var got []float64
	for val := range out {
		got = append(got, val)
	}

	if len(got) != 0 {
		t.Errorf("expected empty slice, got %v", got)
	}
}
