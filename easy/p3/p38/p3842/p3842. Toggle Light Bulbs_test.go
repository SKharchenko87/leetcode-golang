package p3842

import (
	"reflect"
	"testing"
)

func Test_toggleLightBulbsl(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		bulbs []int
		want  []int
	}{
		{"Example 1", []int{10, 30, 20, 10}, []int{20, 30}},
		{"Example 2", []int{100, 100}, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toggleLightBulbs(tt.bulbs)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("toggleLightBulbsl() = %v, want %v", got, tt.want)
			}
		})
	}
}
