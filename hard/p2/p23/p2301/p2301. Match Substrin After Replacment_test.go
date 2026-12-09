package p2301

import "testing"

func Test_matchReplacment(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s        string
		sub      string
		mappings [][]byte
		want     bool
	}{
		{"Example 1", "fool3e7bar", "leet", [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}}, true},
		{"Example 2", "fooleetbar", "f00l", [][]byte{{'o', '0'}}, false},
		{"Example 3", "Fool33tbaR", "leetd", [][]byte{{'e', '3'}, {'t', '7'}, {'t', '8'}, {'d', 'b'}, {'p', 'b'}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := matchReplacement(tt.s, tt.sub, tt.mappings)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("matchReplacment() = %v, want %v", got, tt.want)
			}
		})
	}
}
