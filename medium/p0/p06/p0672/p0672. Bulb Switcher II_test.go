package p0672

import (
	"testing"
)

func Test_flipLights(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		n       int
		presses int
		want    int
	}{
		{"Example 1", 1, 1, 2},
		{"Example 2", 2, 1, 3},
		{"Example 3", 3, 1, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flipLights(tt.n, tt.presses)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("flipLights() = %v, want %v", got, tt.want)
			}
		})
	}
}
