package p2104

import "slices"

/*TLE TODO*/
func subArrayRanges(nums []int) int64 {
	ans := 0
	for i := range nums {
		for j := i + 1; j < len(nums); j++ {
			mn := slices.Min(nums[i : j+1])
			mx := slices.Max(nums[i : j+1])
			ans += mx - mn
		}
	}

	return int64(ans)
}
