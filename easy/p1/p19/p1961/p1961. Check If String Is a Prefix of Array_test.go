package p1961

import "testing"

func Test_isPrefixString(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s     string
		words []string
		want  bool
	}{
		{"Example 1", "iloveleetcode", []string{"i", "love", "leetcode", "apples"}, true},
		{"Example 2", "iloveleetcode", []string{"apples", "i", "love", "leetcode"}, false},
		{"TestCase 322", "a", []string{"aa", "aaaa", "banana"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isPrefixString(tt.s, tt.words)
			if got != tt.want {
				t.Errorf("isPrefixString() = %v, want %v", got, tt.want)
			}
		})
	}
}
