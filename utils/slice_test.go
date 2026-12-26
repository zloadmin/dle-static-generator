package utils

import (
	"reflect"
	"testing"
)

func TestCategoryStringToSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []int
	}{
		{
			name:     "single digit",
			input:    "1",
			expected: []int{1},
		},
		{
			name:     "two digits",
			input:    "10",
			expected: []int{10},
		},
		{
			name:     "multiple categories",
			input:    "10,11,2,3",
			expected: []int{10, 11, 2, 3},
		},
		{
			name:     "categories with spaces",
			input:    "10 , 11 ,2, 3",
			expected: []int{10, 11, 2, 3},
		},
		{
			name:     "three categories",
			input:    "1,2,3",
			expected: []int{1, 2, 3},
		},
		{
			name:     "three digit number",
			input:    "999",
			expected: []int{999},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CategoryStringToSlice(tt.input)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("CategoryStringToSlice(%q) = %v, want %v",
					tt.input, got, tt.expected)
			}
		})
	}
}
