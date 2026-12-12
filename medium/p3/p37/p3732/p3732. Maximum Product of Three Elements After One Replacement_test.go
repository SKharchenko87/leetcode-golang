package p3732

import "testing"

func Test_maxProduct(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		want int64
	}{
		{"Example 1", []int{-5, 7, 0}, 3500000},
		{"Example 2", []int{-4, -2, -1, -3}, 1200000},
		{"Example 3", []int{0, 10, 0}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxProduct(tt.nums)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("maxProduct() = %v, want %v", got, tt.want)
			}
		})
	}
}
