package p3884

import "testing"

func Test_firstMatchingIndex(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want int
	}{
		{"Example 1", "abcacbd", 1},
		{"Example 2", "abc", 1},
		{"Example 3", "abcdab", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := firstMatchingIndex(tt.s)
			if got != tt.want {
				t.Errorf("firstMatchingIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}
