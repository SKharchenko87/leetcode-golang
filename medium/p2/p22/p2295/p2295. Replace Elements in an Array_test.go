package p2295

import (
	"reflect"
	"testing"
)

func Test_arrayChange(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums       []int
		operations [][]int
		want       []int
	}{
		{"Example 1", []int{1, 2, 4, 6}, [][]int{{1, 3}, {4, 7}, {6, 1}}, []int{3, 2, 7, 1}},
		{"Example 2", []int{1, 2}, [][]int{{1, 3}, {2, 1}, {3, 2}}, []int{2, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := arrayChange(tt.nums, tt.operations)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("arrayChange() = %v, want %v", got, tt.want)
			}
		})
	}
}
