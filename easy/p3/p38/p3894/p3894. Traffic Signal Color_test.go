package p3894

import "testing"

func Test_trafficSignal(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		timer int
		want  string
	}{
		{"Example 1", 60, "Red"},
		{"Example 2", 5, "Invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := trafficSignal(tt.timer)
			if got != tt.want {
				t.Errorf("trafficSignal() = %v, want %v", got, tt.want)
			}
		})
	}
}
