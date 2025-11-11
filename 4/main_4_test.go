package main

import (
	"reflect"
	"testing"
)

func TestDifferenceStrings(t *testing.T) {
	tests := []struct {
		name     string
		slice1   []string
		slice2   []string
		expected []string
	}{
		{
			name:     "basic test",
			slice1:   []string{"a", "b", "c"},
			slice2:   []string{"b"},
			expected: []string{"a", "c"},
		},

		{
			name:     "no difference",
			slice1:   []string{"a", "b"},
			slice2:   []string{"a", "b"},
			expected: nil,
		},

		{
			name:     "all unique",
			slice1:   []string{"x", "y"},
			slice2:   []string{"a", "b"},
			expected: []string{"x", "y"},
		},

		{
			name:     "empty slice1",
			slice1:   []string{},
			slice2:   []string{"a"},
			expected: nil,
		},

		{
			name:     "empty slice2",
			slice1:   []string{"a", "b"},
			slice2:   []string{},
			expected: []string{"a", "b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DifferenceStrings(tt.slice1, tt.slice2)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
