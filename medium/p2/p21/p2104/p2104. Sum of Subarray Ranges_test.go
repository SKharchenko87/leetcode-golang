package p2104

import "testing"

func Test_subArrayRanges(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want int64
	}{
		{"Example 1", []int{1, 2, 3}, 4},
		{"Example 2", []int{1, 3, 3}, 4},
		{"Example 3", []int{4, -2, -3, 4, 1}, 59},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := subArrayRanges(tt.nums)
			if got != tt.want {
				t.Errorf("subArrayRanges() = %v, want %v", got, tt.want)
			}
		})
	}
}
