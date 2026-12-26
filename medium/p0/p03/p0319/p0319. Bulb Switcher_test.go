package p0319

import "testing"

func Test_bulbSwitch(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		n    int
		want int
	}{
		{"Example 1", 3, 1},
		{"Example 2", 0, 0},
		{"Example 3", 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bulbSwitch(tt.n)
			if got != tt.want {
				t.Errorf("bulbSwitch() = %v, want %v", got, tt.want)
			}
		})
	}
}
