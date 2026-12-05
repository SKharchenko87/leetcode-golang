package p3561

import "testing"

func Test_resultingString(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want string
	}{
		{"Example 1", "abc", "c"},
		{"Example 2", "adcb", ""},
		{"Example 3", "zadb", "db"},
		{"My 1", "abedcaz", "c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resultingString(tt.s)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("resultingString() = %v, want %v", got, tt.want)
			}
		})
	}
}
