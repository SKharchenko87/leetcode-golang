package p1796

import "testing"

func Test_secondHighest(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want int
	}{
		{"Example 1", "dfa12321afd", 2},
		{"Example 2", "abc1111", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := secondHighest(tt.s)
			if got != tt.want {
				t.Errorf("secondHighest() = %v, want %v", got, tt.want)
			}
		})
	}
}
