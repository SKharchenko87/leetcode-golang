package p1992

import (
	"reflect"
	"testing"
)

func Test_findFarmland(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		land [][]int
		want [][]int
	}{
		{"Example 1", [][]int{{1, 0, 0}, {0, 1, 1}, {0, 1, 1}}, [][]int{{0, 0, 0, 0}, {1, 1, 2, 2}}},
		{"Example 2", [][]int{{1, 1}, {1, 1}}, [][]int{{0, 0, 1, 1}}},
		{"Example 3", [][]int{{0}}, [][]int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findFarmland(tt.land)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("findFarmland() = %v, want %v", got, tt.want)
			}
		})
	}
}
