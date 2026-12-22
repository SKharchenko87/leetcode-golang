package p3545

import (
	"sort"
)

func minDeletion(s string, k int) int {
	chars := make([]int, 26)
	for _, ch := range s {
		chars[ch-'a']++
	}
	sort.Ints(chars)
	res := 0
	for i := 25 - k; i >= 0 && chars[i] > 0; i-- {
		res += chars[i]
	}
	return res
}
