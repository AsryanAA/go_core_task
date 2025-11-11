package main

import (
	"reflect"
	"testing"
)

func TestIntersectIntSlices(t *testing.T) {
	tests := []struct {
		name      string
		a, b      []int
		wantBool  bool
		wantSlice []int
	}{
		{
			name:      "basic intersection",
			a:         []int{1, 2, 3},
			b:         []int{2, 4},
			wantBool:  true,
			wantSlice: []int{2},
		},

		{
			name:      "no intersection",
			a:         []int{1, 5},
			b:         []int{2, 4},
			wantBool:  false,
			wantSlice: nil,
		},

		{
			name:      "all intersect",
			a:         []int{1, 2},
			b:         []int{2, 1},
			wantBool:  true,
			wantSlice: []int{1, 2},
		},

		{
			name:      "empty slices",
			a:         []int{},
			b:         []int{},
			wantBool:  false,
			wantSlice: nil,
		},

		{
			name:      "one empty slice",
			a:         []int{1, 2},
			b:         []int{},
			wantBool:  false,
			wantSlice: nil,
		},

		{
			name:      "duplicate in a",
			a:         []int{1, 2, 2, 3},
			b:         []int{2, 4},
			wantBool:  true,
			wantSlice: []int{2, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBool, gotSlice := IntersectIntSlices(tt.a, tt.b)

			if gotBool != tt.wantBool {
				t.Errorf("expected bool %v, got %v", tt.wantBool, gotBool)
			}

			if !reflect.DeepEqual(gotSlice, tt.wantSlice) {
				t.Errorf("expected slice %v, got %v", tt.wantSlice, gotSlice)
			}
		})
	}
}
