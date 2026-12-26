package p3842

func toggleLightBulbs(bulbs []int) []int {
	freq := [101]bool{}
	for _, b := range bulbs {
		freq[b] = !freq[b]
	}
	res := make([]int, 0, 101)
	for i, b := range freq {
		if b {
			res = append(res, i)
		}
	}
	return res
}
