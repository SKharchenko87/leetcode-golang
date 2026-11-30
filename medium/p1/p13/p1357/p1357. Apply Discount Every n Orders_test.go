package p1357

import (
	"reflect"
	"testing"
)

func Test_run(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		comands []string
		param   []any
		want    []any
	}{
		{"Example 1", []string{"Cashier", "getBill", "getBill", "getBill", "getBill", "getBill", "getBill", "getBill"},
			[]any{
				[]any{3, 50, []int{1, 2, 3, 4, 5, 6, 7}, []int{100, 200, 300, 400, 300, 200, 100}},
				[][]int{{1, 2}, {1, 2}},
				[][]int{{3, 7}, {10, 10}},
				[][]int{{1, 2, 3, 4, 5, 6, 7}, {1, 1, 1, 1, 1, 1, 1}},
				[][]int{{4}, {10}},
				[][]int{{7, 3}, {10, 10}},
				[][]int{{7, 5, 3, 1, 6, 4, 2}, {10, 10, 10, 9, 9, 9, 7}},
				[][]int{{2, 3, 5}, {5, 3, 2}},
			},
			[]any{nil, 500.0, 4000.0, 800.0, 4000.0, 4000.0, 7350.0, 2500.0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(tt.comands, tt.param)
			// TODO: update the condition below to compare got with tt.want.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("run() = %v, want %v", got, tt.want)
			}
		})
	}
}
