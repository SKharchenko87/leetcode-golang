package p2076

import (
	"reflect"
	"testing"
)

func Test_friendRequests(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		n            int
		restrictions [][]int
		requests     [][]int
		want         []bool
	}{
		{"Example 1", 3, [][]int{{0, 1}}, [][]int{{0, 2}, {2, 1}}, []bool{true, false}},
		{"Example 2", 3, [][]int{{0, 1}}, [][]int{{1, 2}, {0, 2}}, []bool{true, false}},
		{"Example 3", 5, [][]int{{0, 1}, {1, 2}, {2, 3}}, [][]int{{0, 4}, {1, 2}, {3, 1}, {3, 4}}, []bool{true, false, true, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := friendRequests(tt.n, tt.restrictions, tt.requests)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("friendRequests() = %v, want %v", got, tt.want)
			}
		})
	}
}
