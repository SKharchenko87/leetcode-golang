package p3964

import "testing"

func Test_minLights(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		lights []int
		want   int
	}{
		{"Example 1", []int{0, 0, 0, 0}, 2},
		{"Example 2", []int{0, 0, 0, 2, 0}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minLights(tt.lights)
			if got != tt.want {
				t.Errorf("minLights() = %v, want %v", got, tt.want)
			}
		})
	}
}
