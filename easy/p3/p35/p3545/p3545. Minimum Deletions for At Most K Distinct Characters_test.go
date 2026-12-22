package p3545

import "testing"

func Test_minDeletion(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		k    int
		want int
	}{
		{"Example 1", "abc", 2, 1},
		{"Example 2", "aabb", 2, 0},
		{"Example 3", "yyyzz", 1, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minDeletion(tt.s, tt.k)
			if got != tt.want {
				t.Errorf("minDeletion() = %v, want %v", got, tt.want)
			}
		})
	}
}
